package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Routes builds the Gin engine with every route and returns it as a plain
// http.Handler, so callers do not depend on Gin.
func (a *API) Routes() (http.Handler, error) {
	router := gin.New()
	router.Use(gin.Recovery())

	// No proxy sits in front of us yet, so trust none.
	// c.ClientIP() then returns the real TCP peer address.
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}

	v1 := router.Group("/v1")
	v1.GET("/healthcheck", a.healthcheck)

	return router.Handler(), nil
}
