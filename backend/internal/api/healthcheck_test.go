package api_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/amareshthakur/tap-track/backend/internal/api"
	"github.com/amareshthakur/tap-track/backend/internal/config"
)

// TestMain runs once, before every test in this folder.
// It puts Gin in test mode, so Gin does not print debug lines.
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

// newTestHandler builds the real router, the same way main.go does,
// but with a config and logger made for tests.
func newTestHandler(t *testing.T) http.Handler {
	t.Helper()

	cfg := config.Config{Env: "testing"}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	h, err := api.New(cfg, logger, nil, "1.2.3").Routes()
	if err != nil {
		t.Fatalf("Routes() returned error: %v", err)
	}
	return h
}

func TestHealthcheck(t *testing.T) {
	h := newTestHandler(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/healthcheck", nil)
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json; charset=utf-8", got)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not valid JSON: %v; body = %s", err, rec.Body.String())
	}

	want := map[string]string{
		"status":      "available",
		"environment": "testing",
		"version":     "1.2.3",
	}
	for key, wantValue := range want {
		if body[key] != wantValue {
			t.Errorf("body[%q] = %q, want %q", key, body[key], wantValue)
		}
	}
	// An extra key could leak something internal, so the test fails on it.
	if len(body) != len(want) {
		t.Errorf("body has %d keys, want %d; body = %v", len(body), len(want), body)
	}
}
