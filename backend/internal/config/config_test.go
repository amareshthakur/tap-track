package config_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/amareshthakur/tap-track/backend/internal/config"
)

// lookupFrom returns a LookupFunc that reads values from the env map instead of
// the real environment. A key that is not in the map counts as unset.
func lookupFrom(env map[string]string) config.LookupFunc {
	return func(key string) (string, bool) {
		v, ok := env[key]
		return v, ok
	}
}

// testDSN is a fake connection string with no password (gosec warns about
// passwords in code, even fake ones). Tests never connect with it.
const testDSN = "postgres://tester@localhost:5432/test"

// withDSN returns a copy of env with DB_DSN set, because DB_DSN is required.
func withDSN(env map[string]string) map[string]string {
	out := map[string]string{"DB_DSN": testDSN}
	for k, v := range env {
		out[k] = v
	}
	return out
}

// defaultConfig returns the Config that Load gives when only DB_DSN is set.
func defaultConfig() config.Config {
	return config.Config{
		Port:              8080,
		Env:               "development",
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		DB: config.DBConfig{
			DSN:             testDSN,
			MaxConns:        10,
			MaxConnIdleTime: 15 * time.Minute,
		},
	}
}

func TestLoadValid(t *testing.T) {
	t.Parallel()
	maxPort := defaultConfig()
	maxPort.Port = 65535

	tests := []struct {
		name string
		env  map[string]string
		want config.Config
	}{
		{
			name: "only DB_DSN set uses every default",
			env:  map[string]string{},
			want: defaultConfig(),
		},
		{
			name: "every variable overridden",
			env: map[string]string{
				"PORT":                     "9000",
				"APP_ENV":                  "production",
				"HTTP_READ_HEADER_TIMEOUT": "2s",
				"HTTP_READ_TIMEOUT":        "3s",
				"HTTP_WRITE_TIMEOUT":       "4s",
				"HTTP_IDLE_TIMEOUT":        "2m",
				"DB_DSN":                   "postgres://app@db:5432/prod",
				"DB_MAX_CONNS":             "25",
				"DB_MAX_CONN_IDLE_TIME":    "5m",
			},
			want: config.Config{
				Port:              9000,
				Env:               "production",
				ReadHeaderTimeout: 2 * time.Second,
				ReadTimeout:       3 * time.Second,
				WriteTimeout:      4 * time.Second,
				IdleTimeout:       2 * time.Minute,
				DB: config.DBConfig{
					DSN:             "postgres://app@db:5432/prod",
					MaxConns:        25,
					MaxConnIdleTime: 5 * time.Minute,
				},
			},
		},
		{
			name: "highest valid port",
			env:  map[string]string{"PORT": "65535"},
			want: maxPort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := config.Load(lookupFrom(withDSN(tt.env)))
			if err != nil {
				t.Fatalf("Load() returned error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		env  map[string]string
		// wantInErr lists text that must appear in the error message,
		// usually the names of the variables that failed.
		wantInErr []string
	}{
		{
			name:      "port is not a number",
			env:       map[string]string{"PORT": "abc"},
			wantInErr: []string{"PORT"},
		},
		{
			name:      "port set but empty",
			env:       map[string]string{"PORT": ""},
			wantInErr: []string{"PORT"},
		},
		{
			name:      "port zero",
			env:       map[string]string{"PORT": "0"},
			wantInErr: []string{"PORT", "between 1 and 65535"},
		},
		{
			name:      "port too high",
			env:       map[string]string{"PORT": "65536"},
			wantInErr: []string{"PORT", "between 1 and 65535"},
		},
		{
			name:      "unknown environment",
			env:       map[string]string{"APP_ENV": "prod"},
			wantInErr: []string{"APP_ENV", `"prod"`},
		},
		{
			name:      "duration without unit",
			env:       map[string]string{"HTTP_READ_TIMEOUT": "10"},
			wantInErr: []string{"HTTP_READ_TIMEOUT", "missing unit"},
		},
		{
			name:      "duration zero",
			env:       map[string]string{"HTTP_IDLE_TIMEOUT": "0s"},
			wantInErr: []string{"HTTP_IDLE_TIMEOUT", "greater than 0"},
		},
		{
			name:      "negative duration",
			env:       map[string]string{"HTTP_WRITE_TIMEOUT": "-5s"},
			wantInErr: []string{"HTTP_WRITE_TIMEOUT", "greater than 0"},
		},
		{
			name:      "database DSN empty",
			env:       map[string]string{"DB_DSN": ""},
			wantInErr: []string{"DB_DSN", "must be set"},
		},
		{
			name:      "max conns zero",
			env:       map[string]string{"DB_MAX_CONNS": "0"},
			wantInErr: []string{"DB_MAX_CONNS", "between 1 and 100"},
		},
		{
			name:      "max conns too high",
			env:       map[string]string{"DB_MAX_CONNS": "101"},
			wantInErr: []string{"DB_MAX_CONNS", "between 1 and 100"},
		},
		{
			name:      "idle time without unit",
			env:       map[string]string{"DB_MAX_CONN_IDLE_TIME": "15"},
			wantInErr: []string{"DB_MAX_CONN_IDLE_TIME", "missing unit"},
		},
		{
			name: "several bad variables are all reported",
			env: map[string]string{
				"PORT":              "abc",
				"APP_ENV":           "prod",
				"HTTP_READ_TIMEOUT": "10",
			},
			wantInErr: []string{"PORT", "APP_ENV", "HTTP_READ_TIMEOUT"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := config.Load(lookupFrom(withDSN(tt.env)))
			if err == nil {
				t.Fatalf("Load() returned no error, want one mentioning %v", tt.wantInErr)
			}
			for _, want := range tt.wantInErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
			if strings.Contains(err.Error(), testDSN) {
				t.Errorf("error %q contains the DSN, it must never show it", err)
			}
			if got != (config.Config{}) {
				t.Errorf("Load() returned %+v together with an error, want the zero Config", got)
			}
		})
	}
}

// TestLoadRequiresDSN checks that an unset DB_DSN is an error. It cannot be a
// row in TestLoadInvalid, because that test adds DB_DSN to every row.
func TestLoadRequiresDSN(t *testing.T) {
	t.Parallel()

	_, err := config.Load(lookupFrom(map[string]string{}))
	if err == nil || !strings.Contains(err.Error(), "DB_DSN: must be set") {
		t.Errorf("Load() error = %v, want one containing %q", err, "DB_DSN: must be set")
	}
}

// TestLoadKeepsErrorChain checks that wrapping with %w and errors.Join keep
// the original error reachable through errors.Is.
func TestLoadKeepsErrorChain(t *testing.T) {
	t.Parallel()

	_, err := config.Load(lookupFrom(withDSN(map[string]string{"PORT": "abc"})))
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("errors.Is(err, strconv.ErrSyntax) = false, want true; err = %v", err)
	}
}
