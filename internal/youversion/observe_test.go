package youversion

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"

	"innovasis-bible-api/internal/bible"
)

// The observe hook of the live tests (LT-5): it learns of every response
// that arrives, with its status and headers, and the body only for a 2xx. A
// cached answer and a pause send no request, so it learns nothing of them.
func TestObserveHook(t *testing.T) {
	t.Parallel()
	var failing atomic.Bool
	srv := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if failing.Load() {
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(witness))
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Header().Set("Age", "5")
		w.Header().Set("Vary", "Accept")
		passageHandler(w, r)
	})
	c := newClient(srv.URL)
	var mu sync.Mutex
	var got []observed
	c.observe = func(o observed) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, o)
	}

	ctx := context.Background()
	if _, err := c.Attribution(ctx, bible.NVI); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Attribution(ctx, bible.NVI); err != nil { // cached: no request
		t.Fatal(err)
	}
	failing.Store(true)
	_, err := c.Passage(ctx, bible.NVI, book(t, "juan"), 15, 16, 16)
	checkErr(t, "429", err, "upstream_status", http.StatusTooManyRequests)
	_, err = c.Passage(ctx, bible.NVI, book(t, "juan"), 15, 16, 16) // paused: no request
	checkErr(t, "paused", err, "upstream_status", http.StatusTooManyRequests)

	if len(got) != 2 || srv.count() != 2 {
		t.Fatalf("observed %d responses for %d requests, want 2 and 2", len(got), srv.count())
	}
	meta, verse := got[0], got[1]
	if meta.path != "/v1/bibles/128" || meta.status != http.StatusOK || string(meta.body) != okBible || meta.latency <= 0 {
		t.Errorf("metadata: %+v", meta)
	}
	if meta.header.Get("Cache-Control") != "public, max-age=60" || meta.header.Get("Age") != "5" || meta.header.Get("Vary") != "Accept" {
		t.Errorf("metadata headers: %v", meta.header)
	}
	if verse.path != "/v1/bibles/128/passages/JHN.15.16?format=text" || verse.status != http.StatusTooManyRequests ||
		verse.body != nil || verse.header.Get("Retry-After") != "30" {
		t.Errorf("429: %+v", verse)
	}
}
