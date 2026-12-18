package youversion

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// headersHandler answers like passageHandler, with extra response headers.
func headersHandler(h map[string]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for k, v := range h {
			w.Header().Set(k, v)
		}
		passageHandler(w, r)
	}
}

// U-YV-8: the response cache follows Cache-Control (C1–C7), with a fake
// clock.
func TestResponseCache(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		headers map[string]string
		life    time.Duration // 0: not reused
	}{
		{"max-age=60", map[string]string{"Cache-Control": "max-age=60"}, 60 * time.Second},
		{"public, max-age=60", map[string]string{"Cache-Control": "public, max-age=60"}, 60 * time.Second},
		{"Max-Age=60", map[string]string{"Cache-Control": "Max-Age=60"}, 60 * time.Second},
		{"Age: 50", map[string]string{"Cache-Control": "max-age=60", "Age": "50"}, 10 * time.Second},
		{"s-maxage=10", map[string]string{"Cache-Control": "max-age=60, s-maxage=10"}, 10 * time.Second},
		{"Vary: Accept-Language", map[string]string{"Cache-Control": "max-age=60", "Vary": "Accept-Language"}, 60 * time.Second},
		{"no header", nil, 0},
		{"s-maxage alone", map[string]string{"Cache-Control": "s-maxage=60"}, 0},
		{"private", map[string]string{"Cache-Control": "private, max-age=60"}, 0},
		{"no-store", map[string]string{"Cache-Control": "no-store"}, 0},
		{"no-cache", map[string]string{"Cache-Control": "no-cache, max-age=60"}, 0},
		{"max-age=0", map[string]string{"Cache-Control": "max-age=0"}, 0},
		{"max-age=abc", map[string]string{"Cache-Control": "max-age=abc"}, 0},
		{`max-age="60"`, map[string]string{"Cache-Control": `max-age="60"`}, 0},
		{"max-age=-1", map[string]string{"Cache-Control": "max-age=-1"}, 0},
		{"two max-age", map[string]string{"Cache-Control": "max-age=60, max-age=30"}, 0},
		{"Age >= max-age", map[string]string{"Cache-Control": "max-age=60", "Age": "60"}, 0},
		{"Vary: *", map[string]string{"Cache-Control": "max-age=60", "Vary": "*"}, 0},
	}
	for _, tc := range cases {
		s := newServer(t, headersHandler(tc.headers))
		clk := newFakeClock()
		c := newClient(s.URL)
		c.now = clk.now
		attribution := func(want int) {
			t.Helper()
			if got, err := c.Attribution(context.Background(), bible.NVI); err != nil || got != "[NVI] Atribución A" {
				t.Fatalf("%s: Attribution = %q, %v", tc.name, got, err)
			}
			if n := s.count(); n != want {
				t.Errorf("%s: requests = %d, want %d", tc.name, n, want)
			}
		}
		attribution(1)
		if tc.life == 0 {
			attribution(2)
			continue
		}
		attribution(1)
		clk.advance(tc.life - time.Millisecond)
		attribution(1)
		clk.advance(time.Millisecond)
		attribution(2) // expired: deleted and asked again
		attribution(2) // and stored again
	}
}

// U-YV-8: errors and invalid answers are never stored, even with max-age;
// the metadata and each passage are distinct entries (C1, C2).
func TestResponseCacheEntries(t *testing.T) {
	t.Parallel()
	for name, h := range map[string]http.HandlerFunc{
		"500": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Cache-Control", "max-age=60")
			writeJSON(w, http.StatusInternalServerError, `{"message":"x"}`)
		},
		"429 without Retry-After": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Cache-Control", "max-age=60")
			w.WriteHeader(http.StatusTooManyRequests)
		},
		"invalid 200": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Cache-Control", "max-age=60")
			writeJSON(w, http.StatusOK, `{"id":129,"copyright":"[NVI] Atribución A"}`)
		},
	} {
		s := newServer(t, h)
		c := newClient(s.URL)
		c.now = newFakeClock().now
		for i := range 2 {
			if _, err := c.Attribution(context.Background(), bible.NVI); err == nil {
				t.Errorf("%s, call %d: want an error", name, i)
			}
		}
		if n := s.count(); n != 2 {
			t.Errorf("%s: requests = %d, want 2 (never stored)", name, n)
		}
	}

	s := newServer(t, headersHandler(map[string]string{"Cache-Control": "public, max-age=60"}))
	c := newClient(s.URL)
	c.now = newFakeClock().now
	juan := book(t, "juan")
	steps := []struct {
		call func() error
		want int
	}{
		{func() error { _, err := c.Attribution(context.Background(), bible.NVI); return err }, 1},
		{func() error { _, err := c.Passage(context.Background(), bible.NVI, juan, 15, 16, 16); return err }, 2},
		{func() error { _, err := c.Attribution(context.Background(), bible.NVI); return err }, 2},
		{func() error { _, err := c.Passage(context.Background(), bible.NVI, juan, 15, 16, 16); return err }, 2},
		{func() error { _, err := c.Passage(context.Background(), bible.NVI, juan, 15, 16, 17); return err }, 3},
		{func() error { _, err := c.Passage(context.Background(), bible.NVI, juan, 15, 16, 17); return err }, 3},
	}
	for i, st := range steps {
		if err := st.call(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if n := s.count(); n != st.want {
			t.Errorf("step %d: requests = %d, want %d", i, n, st.want)
		}
	}
	verses, err := c.Passage(context.Background(), bible.NVI, juan, 15, 16, 17)
	if err != nil || len(verses) != 2 || verses[0].Text != "Texto JHN.15.16, de prueba" || verses[1].Text != "Texto JHN.15.17, de prueba" {
		t.Errorf("cached passage: %+v, %v", verses, err)
	}
}

// U-YV-6 (cache): a fresh cache entry is served during a pause, without any
// request; what is not cached fails at once with the time left.
func TestRetryAfterServesCache(t *testing.T) {
	t.Parallel()
	s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/passages/") {
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Cache-Control", "max-age=60")
		passageHandler(w, r)
	})
	clk := newFakeClock()
	c := newClient(s.URL)
	c.now = clk.now
	if _, err := c.Attribution(context.Background(), bible.NVI); err != nil {
		t.Fatal(err)
	}
	_, err := c.Passage(context.Background(), bible.NVI, book(t, "juan"), 15, 16, 16)
	checkErr(t, "429", err, provider.KindUpstreamStatus, 429)
	clk.advance(5 * time.Second)
	if got, err := c.Attribution(context.Background(), bible.NVI); err != nil || got != "[NVI] Atribución A" {
		t.Errorf("cached Attribution during the pause = %q, %v", got, err)
	}
	_, err = c.Passage(context.Background(), bible.NVI, book(t, "juan"), 15, 16, 16)
	if perr := checkErr(t, "paused", err, provider.KindUpstreamStatus, 429); perr != nil && perr.RetryAfter != 25*time.Second {
		t.Errorf("RetryAfter = %v, want 25s", perr.RetryAfter)
	}
	if n := s.count(); n != 2 {
		t.Errorf("requests = %d, want 2", n)
	}
}
