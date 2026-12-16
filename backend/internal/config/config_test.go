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

// defaultConfig returns the Config that Load gives when no variable is set.
func defaultConfig() config.Config {
	return config.Config{
		Port:              8080,
		Env:               "development",
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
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
			name: "nothing set uses every default",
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
			},
			want: config.Config{
				Port:              9000,
				Env:               "production",
				ReadHeaderTimeout: 2 * time.Second,
				ReadTimeout:       3 * time.Second,
				WriteTimeout:      4 * time.Second,
				IdleTimeout:       2 * time.Minute,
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

			got, err := config.Load(lookupFrom(tt.env))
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

			got, err := config.Load(lookupFrom(tt.env))
			if err == nil {
				t.Fatalf("Load() returned no error, want one mentioning %v", tt.wantInErr)
			}
			for _, want := range tt.wantInErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
			if got != (config.Config{}) {
				t.Errorf("Load() returned %+v together with an error, want the zero Config", got)
			}
		})
	}
}

// TestLoadKeepsErrorChain checks that wrapping with %w and errors.Join keep
// the original error reachable through errors.Is.
func TestLoadKeepsErrorChain(t *testing.T) {
	t.Parallel()

	_, err := config.Load(lookupFrom(map[string]string{"PORT": "abc"}))
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("errors.Is(err, strconv.ErrSyntax) = false, want true; err = %v", err)
	}
}
