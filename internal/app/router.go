// Package app wires every slice into a single Gin engine.
package app

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/topics"
)

// Deps are the collaborators the router needs. Nil members disable their routes.
type Deps struct {
	Catalog *topics.Catalog
	Topics  *topics.Service
}

// NewRouter builds the HTTP handler: middlewares, /health, /api/v1 and the
// JSON fallbacks for unknown routes (404), wrong methods (405) and panics (500).
func NewRouter(d Deps) *gin.Engine {
	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(gin.LoggerWithWriter(gin.DefaultWriter), recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	if d.Catalog != nil {
		topics.RegisterRoutes(v1, d.Catalog, d.Topics)
	}

	r.NoRoute(func(c *gin.Context) { apierr.Write(c, apierr.RouteNotFound()) })
	r.NoMethod(func(c *gin.Context) { apierr.Write(c, apierr.MethodNotAllowed()) })
	return r
}

// recovery turns a panic into the common 500 INTERNAL_ERROR envelope.
func recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(gin.DefaultErrorWriter, func(c *gin.Context, recovered any) {
		slog.Error("panic recovered", "method", c.Request.Method, "path", c.Request.URL.Path, "panic", recovered)
		apierr.Write(c, apierr.Internal())
	})
}
