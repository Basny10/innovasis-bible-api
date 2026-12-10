package bibleapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/bibleapi"
)

// TestT01PartialRange is the reproducer from docs/topics/review.md (T-01),
// black-box through the exported API: 1 Corintios 11:23-26 is requested
// (4 verses) and the provider only returns 23-25.
func TestT01PartialRange(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"verse":"a","number":23},{"verse":"b","number":24},{"verse":"c","number":25}]`))
	}))
	defer srv.Close()
	book, ok := bible.BookBySlug("1-corintios")
	if !ok {
		t.Fatal("1-corintios missing from the registry")
	}
	vs, err := bibleapi.NewClient(srv.URL, srv.Client()).
		Passage(context.Background(), bible.NVI, book, 11, 23, 26)
	if err == nil {
		t.Fatalf("se pidieron 4 versículos y llegaron %d sin error", len(vs))
	}
	var e *bibleapi.Error
	if !errors.As(err, &e) || e.Kind != bibleapi.KindInvalidPayload {
		t.Fatalf("want invalid_payload, got %v", err)
	}
}
