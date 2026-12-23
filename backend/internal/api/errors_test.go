package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/amareshthakur/tap-track/backend/internal/config"
)

// newTestAPI returns an API for tests.
// Its logs go to the logs writer, so a test can read them.
func newTestAPI(t *testing.T, logs io.Writer) *API {
	t.Helper()
	gin.SetMode(gin.TestMode)
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	return New(config.Config{Env: "development"}, logger, nil, "test")
}

// serve sends one request to h and returns the recorded response.
func serve(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, nil)
	h.ServeHTTP(rec, req)
	return rec
}

// decodeError reads an error response.
// It fails the test if the body is not JSON in our error shape.
func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorDetail {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	var body errorBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code == "" || body.Error.Message == "" {
		t.Fatalf("error body has empty code or message: %+v", body)
	}
	return body.Error
}

func TestErrorResponses(t *testing.T) {
	a := newTestAPI(t, io.Discard)
	h, err := a.Routes()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantCode   string
		wantAllow  string
	}{
		{"unknown path", http.MethodGet, "/v1/nope", http.StatusNotFound, "not_found", ""},
		{"unknown path without version", http.MethodGet, "/healthcheck", http.StatusNotFound, "not_found", ""},
		{"wrong method on healthcheck", http.MethodPost, "/v1/healthcheck", http.StatusMethodNotAllowed, "method_not_allowed", "GET"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, h, tt.method, tt.path)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Errorf("Allow = %q, want %q", got, tt.wantAllow)
			}
			if got := decodeError(t, rec); got.Code != tt.wantCode {
				t.Errorf("code = %q, want %q", got.Code, tt.wantCode)
			}
		})
	}
}

func TestServerErrorHidesDetails(t *testing.T) {
	var logs strings.Builder
	a := newTestAPI(t, &logs)

	secret := errors.New(`pq: password authentication failed for user "taptrack"`)
	router := gin.New()
	router.GET("/boom", func(c *gin.Context) { a.serverError(c, secret) })

	rec := serve(t, router, http.MethodGet, "/boom")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "password") {
		t.Errorf("response leaks the internal error: %s", rec.Body.String())
	}
	if got := decodeError(t, rec); got.Code != "internal_error" {
		t.Errorf("code = %q, want internal_error", got.Code)
	}
	if !strings.Contains(logs.String(), "password authentication failed") {
		t.Errorf("real error was not logged; logs: %s", logs.String())
	}
}

func TestRecoverPanic(t *testing.T) {
	var logs strings.Builder
	a := newTestAPI(t, &logs)

	router := gin.New()
	router.Use(a.recoverPanic())
	router.GET("/panic", func(_ *gin.Context) { panic("something went very wrong") })

	rec := serve(t, router, http.MethodGet, "/panic")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if got := rec.Header().Get("Connection"); got != "close" {
		t.Errorf("Connection = %q, want close", got)
	}
	if strings.Contains(rec.Body.String(), "very wrong") {
		t.Errorf("response leaks the panic value: %s", rec.Body.String())
	}
	if got := decodeError(t, rec); got.Code != "internal_error" {
		t.Errorf("code = %q, want internal_error", got.Code)
	}
	if !strings.Contains(logs.String(), "panic recovered") || !strings.Contains(logs.String(), "very wrong") {
		t.Errorf("panic was not logged; logs: %s", logs.String())
	}
}
