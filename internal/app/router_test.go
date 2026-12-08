package app

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealth(t *testing.T) {
	t.Parallel()
	r := NewRouter(Deps{})
	rec := do(t, r, http.MethodGet, "/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %s", got)
	}
}

func TestUnknownRoute(t *testing.T) {
	t.Parallel()
	r := NewRouter(Deps{})
	for _, p := range []string{"/", "/api/v1/nope", "/api/v2/topics"} {
		assertError(t, do(t, r, http.MethodGet, p, ""), http.StatusNotFound, "ROUTE_NOT_FOUND")
	}
}

func TestMethodNotAllowed(t *testing.T) {
	t.Parallel()
	r := NewRouter(Deps{})
	assertError(t, do(t, r, http.MethodPost, "/health", ""), http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
}

func TestPanicIsRecoveredAsJSON(t *testing.T) {
	t.Parallel()
	r := NewRouter(Deps{})
	r.GET("/boom", func(*gin.Context) { panic("kaboom") })
	rec := do(t, r, http.MethodGet, "/boom", "")
	assertError(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
}
