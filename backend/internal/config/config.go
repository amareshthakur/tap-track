// Package config loads the server's settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Config holds every setting the server reads at startup.
type Config struct {
	Port              int
	Env               string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	DB                DBConfig
}

// DBConfig holds the database settings.
// Never log DSN: it contains the database password.
type DBConfig struct {
	DSN             string
	MaxConns        int32
	MaxConnIdleTime time.Duration
}

// LookupFunc reports the value of an environment variable and whether it is set.
// os.LookupEnv has this signature; tests can pass a fake.
type LookupFunc func(key string) (string, bool)

// Load reads, parses and validates every setting. An unset variable gets its
// default; a set but invalid one is an error. All errors are returned together.
func Load(lookup LookupFunc) (Config, error) {
	var (
		cfg  Config
		err  error
		errs []error
	)

	cfg.Port, err = envInt(lookup, "PORT", 8080)
	errs = append(errs, err)
	if err == nil && (cfg.Port < 1 || cfg.Port > 65535) {
		errs = append(errs, fmt.Errorf("PORT: must be between 1 and 65535, got %d", cfg.Port))
	}

	cfg.Env, err = envOneOf(lookup, "APP_ENV", "development",
		[]string{"development", "staging", "production"})
	errs = append(errs, err)

	cfg.ReadHeaderTimeout, err = envDuration(lookup, "HTTP_READ_HEADER_TIMEOUT", 5*time.Second)
	errs = append(errs, err)

	cfg.ReadTimeout, err = envDuration(lookup, "HTTP_READ_TIMEOUT", 10*time.Second)
	errs = append(errs, err)

	cfg.WriteTimeout, err = envDuration(lookup, "HTTP_WRITE_TIMEOUT", 15*time.Second)
	errs = append(errs, err)

	cfg.IdleTimeout, err = envDuration(lookup, "HTTP_IDLE_TIMEOUT", 60*time.Second)
	errs = append(errs, err)

	cfg.DB.DSN, err = envRequired(lookup, "DB_DSN")
	errs = append(errs, err)

	maxConns, err := envInt(lookup, "DB_MAX_CONNS", 10)
	errs = append(errs, err)
	if err == nil {
		if maxConns < 1 || maxConns > 100 {
			errs = append(errs, fmt.Errorf("DB_MAX_CONNS: must be between 1 and 100, got %d", maxConns))
		} else {
			cfg.DB.MaxConns = int32(maxConns)
		}
	}

	cfg.DB.MaxConnIdleTime, err = envDuration(lookup, "DB_MAX_CONN_IDLE_TIME", 15*time.Minute)
	errs = append(errs, err)

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// envInt returns def when key is unset, and an error when key is set but not an integer.
func envInt(lookup LookupFunc, key string, def int) (int, error) {
	raw, ok := lookup(key)
	if !ok {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return n, nil
}

// envDuration returns def when key is unset. A set value must parse with
// time.ParseDuration (so it needs a unit, like "5s") and be greater than zero.
func envDuration(lookup LookupFunc, key string, def time.Duration) (time.Duration, error) {
	raw, ok := lookup(key)
	if !ok {
		return def, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s: must be greater than 0, got %s", key, d)
	}
	return d, nil
}

// envOneOf returns def when key is unset. A set value must be one of allowed.
func envOneOf(lookup LookupFunc, key, def string, allowed []string) (string, error) {
	raw, ok := lookup(key)
	if !ok {
		return def, nil
	}
	for _, a := range allowed {
		if raw == a {
			return raw, nil
		}
	}
	return "", fmt.Errorf("%s: must be one of %v, got %q", key, allowed, raw)
}

// envRequired returns the value of key. Unset or empty is an error.
// The error never contains the value, because a required setting
// like DB_DSN can hold a password.
func envRequired(lookup LookupFunc, key string) (string, error) {
	raw, ok := lookup(key)
	if !ok || raw == "" {
		return "", fmt.Errorf("%s: must be set", key)
	}
	return raw, nil
}
