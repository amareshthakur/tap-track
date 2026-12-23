package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Routes sets up every route and returns them as a plain http.Handler.
// main.go only sees http.Handler, so it does not need to know about Gin.
func (a *API) Routes() (http.Handler, error) {
	router := gin.New()
	router.Use(a.recoverPanic())

	// No proxy sits in front of us yet, so trust none.
	// Then c.ClientIP() returns the real TCP peer address of the
	// caller, and a fake X-Forwarded-For header cannot change it.
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}
	// Send JSON errors for unknown paths (404) and wrong methods (405).
	// Without HandleMethodNotAllowed, Gin answers a wrong method with 404.
	router.HandleMethodNotAllowed = true
	router.NoRoute(a.notFound)
	router.NoMethod(a.methodNotAllowed)
	v1 := router.Group("/v1")
	v1.GET("/healthcheck", a.healthcheck)
	v1.POST("/departments", a.createDepartment)
	v1.GET("/departments", a.listDepartments)
	v1.GET("/departments/:id", a.showDepartment)
	v1.PATCH("/departments/:id", a.updateDepartment)
	v1.DELETE("/departments/:id", a.deleteDepartment)

	return router.Handler(), nil
}
