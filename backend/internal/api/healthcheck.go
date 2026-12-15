package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// healthcheck answers "is this process up?" (liveness).
// It reveals nothing internal.
func (a *API) healthcheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":      "available",
		"environment": a.config.Env,
		"version":     a.version,
	})
}
