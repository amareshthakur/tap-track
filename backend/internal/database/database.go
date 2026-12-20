// Package database opens the connection pool to PostgreSQL.
package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/amareshthakur/tap-track/backend/internal/config"
)

// Open creates a connection pool and checks that the database answers.
// ctx limits how long the check may take; pass one with a timeout.
// The caller must call Close on the returned pool.
func Open(ctx context.Context, cfg config.DBConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		// Do not wrap err: pgx says its parse errors may still contain
		// the password, so we return our own message instead.
		return nil, errors.New("DB_DSN: not a valid connection string")
	}

	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// NewWithConfig does not connect. Ping takes one connection from the
	// pool, which makes the first real connection, and gives it back.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	return pool, nil
}
