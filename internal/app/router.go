// Package app wires every slice into a single Gin engine.
package app

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/favorites"
	"innovasis-bible-api/internal/topics"
)

// Deps are the collaborators the router needs. Nil members disable their routes.
// Favorites requires Catalog (topic names, and which verses can be saved).
type Deps struct {
	Catalog   *topics.Catalog
	Topics    *topics.Service
	Favorites *favorites.Repository
}

// The topic catalog is the favorites CatalogLookup (F-02). The assertion lives
// here, in the composition root, because topics must not import favorites and
// favorites must not import topics.
var _ favorites.CatalogLookup = (*topics.Catalog)(nil)

// NewRouter builds the HTTP handler: middlewares, /health, /api/v1 and the
// JSON fallbacks for unknown routes (404), wrong methods (405) and panics (500).
func NewRouter(d Deps) *gin.Engine {
	r := gin.New()
	// No redirects (T-02, contract §1): a trailing slash or a different case
	// is an unknown route and gets 404 ROUTE_NOT_FOUND as JSON, never a
	// 301/307 with an HTML body. RedirectFixedPath is already false by
	// default; it is set explicitly to document the intent.
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false
	r.HandleMethodNotAllowed = true
	r.Use(gin.LoggerWithWriter(gin.DefaultWriter), recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	if d.Catalog != nil {
		topics.RegisterRoutes(v1, d.Catalog, d.Topics)
		if d.Favorites != nil {
			favorites.RegisterRoutes(v1, d.Favorites, d.Catalog)
		}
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
