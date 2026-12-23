// Command api starts the TapTrack HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amareshthakur/tap-track/backend/internal/api"
	"github.com/amareshthakur/tap-track/backend/internal/config"
	"github.com/amareshthakur/tap-track/backend/internal/database"
	"github.com/amareshthakur/tap-track/backend/internal/store"
)

// version is the API version, reported in the startup log and the healthcheck.
const version = "0.1.0"

// dbConnectTimeout is how long startup waits for the database to answer.
const dbConnectTimeout = 5 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run wires the program together and starts the server. It returns an
// error instead of exiting, so deferred calls inside it always run.
func run(logger *slog.Logger) error {
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	pool, err := openDB(cfg.DB)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	// Log the pool size, never the DSN: it contains the password.
	logger.Info("database connected", "max_conns", cfg.DB.MaxConns)

	if cfg.Env != "development" {
		gin.SetMode(gin.ReleaseMode)
	}

	app := api.New(cfg, logger, store.New(pool), version)

	handler, err := app.Routes()
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	logger.Info("starting server",
		"addr", srv.Addr,
		"env", cfg.Env,
		"version", version,
		"read_header_timeout", cfg.ReadHeaderTimeout.String(),
		"read_timeout", cfg.ReadTimeout.String(),
		"write_timeout", cfg.WriteTimeout.String(),
		"idle_timeout", cfg.IdleTimeout.String(),
	)

	err = srv.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("listen on %s: %w", srv.Addr, err)
}

// openDB opens the pool and gives up after dbConnectTimeout.
// It is a separate function so that defer cancel runs as soon as
// the connection check is done, not when the server stops.
func openDB(cfg config.DBConfig) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), dbConnectTimeout)
	defer cancel()

	return database.Open(ctx, cfg)
}
