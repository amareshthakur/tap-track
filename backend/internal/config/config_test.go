package config_test

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/amareshthakur/tap-track/backend/internal/config"
)

// lookupForm return a LookupFunc that read values fron "env" dictionary instead of the real
// environment. A kay that is not in the map counts as unset
func lookupFrom(env map[string]string) config.LookupFunc {
	return func(key string) (string, bool) {
		v, ok := env[key]
		return v, ok
	}
}

// defaultConfig returns the Config that load gives when no variable is set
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
		{name: "every variable overridden",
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

// TestLoadKeepsErrorChain checks that wrapping with %w and errors.Join keep
// the original error reachable through errors.Is.
func TestLoadKeepsErrorChain(t *testing.T) {
	t.Parallel()

	_, err := config.Load(lookupFrom(map[string]string{"PORT": "abc"}))
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("errors.Is(err, strconv.ErrSyntax) = false, want true; err = %v", err)
	}
}
