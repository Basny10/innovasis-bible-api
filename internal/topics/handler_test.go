package topics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

func newHandlerUnderTest(t *testing.T) (*gin.Engine, *atomic.Int32, *atomic.Value) {
	t.Helper()
	var calls atomic.Int32
	var lastVersion atomic.Value
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		calls.Add(1)
		lastVersion.Store(v)
		return placeholder(v, book.Slug, ch, from, to), nil
	})
	c := mustCatalog(t)
	r := gin.New()
	RegisterRoutes(r.Group("/api/v1"), c, NewService(c, primary(p, time.Second), nil))
	return r, &calls, &lastVersion
}

func TestHandlerVersionSelection(t *testing.T) {
	t.Parallel()
	cases := []struct {
		query   string
		status  int
		version string
	}{
		{"", 200, "rv1960"},
		{"?version=rv1960", 200, "rv1960"},
		{"?version=nvi", 200, "nvi"},
		{"?version=", 400, ""},
		{"?version=NVI", 400, ""},
		{"?version=kjv", 400, ""},
		{"?version=nvi%20", 400, ""},
	}
	for _, tc := range cases {
		r, calls, last := newHandlerUnderTest(t)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/topics/clothing/verses"+tc.query, nil))
		if rec.Code != tc.status {
			t.Errorf("%q: status = %d", tc.query, rec.Code)
			continue
		}
		if tc.status != 200 {
			if calls.Load() != 0 {
				t.Errorf("%q: provider must not be called", tc.query)
			}
			var body struct {
				Error struct {
					Code    string         `json:"code"`
					Details map[string]any `json:"details"`
				} `json:"error"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			if body.Error.Code != "INVALID_VERSION" || body.Error.Details["allowed"] == nil {
				t.Errorf("%q: body %s", tc.query, rec.Body.String())
			}
			continue
		}
		if got := last.Load().(bible.Version); string(got) != tc.version {
			t.Errorf("%q: provider called with %s", tc.query, got)
		}
		var body struct {
			Topic    map[string]string `json:"topic"`
			Version  string            `json:"version"`
			Provider string            `json:"provider"`
			Verses   []map[string]any  `json:"verses"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body.Version != tc.version || body.Provider != "bible-api" || body.Topic["id"] != "clothing" || body.Topic["name"] != "Vestimenta" || len(body.Verses) != 6 {
			t.Errorf("%q: body %s", tc.query, rec.Body.String())
		}
	}
}

func TestHandlerTopicBeforeVersion(t *testing.T) {
	t.Parallel()
	r, calls, _ := newHandlerUnderTest(t)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/topics/love/verses?version=kjv", nil))
	if rec.Code != http.StatusNotFound || calls.Load() != 0 {
		t.Errorf("status = %d, calls = %d", rec.Code, calls.Load())
	}
}

// The "provider" field (contract §2.3): top level, right after "version",
// naming the provider that served every verse; never inside a verse.
func TestHandlerProviderField(t *testing.T) {
	t.Parallel()
	c := mustCatalog(t)
	failing := &refStub{answer: failWith(provider.KindInvalidPayload, 0)}
	svc := NewService(c, primary(failing, time.Second), fallbackSource(&refStub{prefix: "F"}, time.Second))
	r := gin.New()
	RegisterRoutes(r.Group("/api/v1"), c, svc)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/topics/soul/verses", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	raw := rec.Body.String()
	keys := []string{`{"topic":`, `,"version":"rv1960","provider":"bolls.life","verses":[`}
	for _, k := range keys {
		if !strings.Contains(raw, k) {
			t.Errorf("body %s lacks %s", raw, k)
		}
	}
	if strings.Count(raw, `"provider"`) != 1 {
		t.Errorf("provider must appear once, at the top level: %s", raw)
	}
}
