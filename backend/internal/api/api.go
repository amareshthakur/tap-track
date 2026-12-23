// Package api is the HTTP layer of TapTrack: routes, handlers and the
// dependencies they share. It knows nothing about how the process starts.
package api

import (
	"log/slog"

	"github.com/amareshthakur/tap-track/backend/internal/config"
	"github.com/amareshthakur/tap-track/backend/internal/store"
)

// API holds the dependencies that handlers need.
// Create it with New; the fields are private on purpose.
type API struct {
	config  config.Config
	logger  *slog.Logger
	version string
	store   *store.Store
}

// New returns an API with its dependencies set.
func New(cfg config.Config, logger *slog.Logger, st *store.Store, version string) *API {
	return &API{
		config:  cfg,
		logger:  logger,
		version: version,
		store:   st,
	}
}
