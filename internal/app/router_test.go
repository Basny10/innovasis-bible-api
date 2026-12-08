package app

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/topics"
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

func TestListTopicsWithoutProvider(t *testing.T) {
	t.Parallel()
	catalog, err := topics.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	r := NewRouter(Deps{Catalog: catalog})
	rec := do(t, r, http.MethodGet, "/api/v1/topics", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := decode[struct {
		Topics []struct {
			ID         string           `json:"id"`
			References []map[string]any `json:"references"`
		} `json:"topics"`
	}](t, rec)
	if len(body.Topics) != 5 || body.Topics[3].ID != "holy-supper" {
		t.Fatalf("unexpected topics: %+v", body.Topics)
	}
	first := body.Topics[3].References[0]
	if first["book"] != "1 Corintios" || first["verseStart"] != float64(23) || first["verseEnd"] != float64(26) ||
		first["label"] != "1 Corintios 11:23-26" || first["chapter"] != float64(11) || len(first) != 5 {
		t.Errorf("unexpected reference: %v", first)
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
