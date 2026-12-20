package spanishbible

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// U-SB-9: a 429 with a valid Retry-After stops the requests for that long; the
// cache keeps serving.
func TestRetryAfter(t *testing.T) {
	t.Parallel()
	var limit atomic.Value // the Retry-After of a 429; "-", a 429 without it; "", no 429
	limit.Store("")
	srv := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		v := limit.Load().(string)
		if v == "" {
			echoHandler("Cache-Control", "public, max-age=3600")(w, r)
			return
		}
		if v != "-" {
			w.Header().Set("Retry-After", v)
		}
		writeJSON(w, http.StatusTooManyRequests, `{"detail":"`+witness+`"}`)
	})
	clock := newFakeClock()
	c := newClient(t, srv.URL)
	c.now = clock.now

	cached, err := get(t, c, juan)
	if err != nil {
		t.Fatal(err)
	}
	limit.Store("30")
	_, err = get(t, c, cor)
	if perr := checkErr(t, "429", err, provider.KindUpstreamStatus, 429); perr.RetryAfter != 30*time.Second {
		t.Errorf("RetryAfter = %v, want 30s", perr.RetryAfter)
	}
	limit.Store("")
	for _, step := range []struct{ advance, left time.Duration }{
		{0, 30 * time.Second}, {10 * time.Second, 20 * time.Second}, {20*time.Second - 1, 1},
	} {
		clock.advance(step.advance)
		for _, r := range []ref{cor, lucas} {
			_, err := get(t, c, r)
			if perr := checkErr(t, "paused", err, provider.KindUpstreamStatus, 429); perr.RetryAfter != step.left || !errors.Is(err, errPaused) {
				t.Errorf("paused: %v, RetryAfter %v; want %v", err, perr.RetryAfter, step.left)
			}
		}
		if got, err := get(t, c, juan); err != nil || !slices.Equal(got, cached) {
			t.Errorf("the cache must serve during the pause: %v, %v", got, err)
		}
	}
	if n := srv.count(); n != 2 {
		t.Errorf("%d requests, want only the 2 before the pause", n)
	}
	clock.advance(1)
	if _, err := get(t, c, cor); err != nil || srv.count() != 3 {
		t.Errorf("after 30 s: %v, %d requests; want the third to go out", err, srv.count())
	}

	// Without the header, or with one that is not valid, there is no pause.
	for _, v := range []string{"-", "0", "1.5", "Wed, 21 Oct 2026 07:28:00 GMT"} {
		c := newClient(t, srv.URL)
		c.now = clock.now
		before := srv.count()
		limit.Store(v)
		_, err := get(t, c, cor)
		if perr := checkErr(t, "429, Retry-After "+v, err, provider.KindUpstreamStatus, 429); perr.RetryAfter != 0 {
			t.Errorf("Retry-After %q: RetryAfter = %v, want 0", v, perr.RetryAfter)
		}
		limit.Store("")
		if _, err := get(t, c, cor); err != nil || srv.count() != before+2 {
			t.Errorf("Retry-After %q: the next call must go out: %v, %d requests", v, err, srv.count()-before)
		}
	}

	// Only a 429 opens a pause (D38, T-17): a 503 with Retry-After is an
	// upstream_status without retryAfter, and the next call goes out.
	var unavailable atomic.Bool
	other := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if unavailable.Load() {
			w.Header().Set("Retry-After", "30")
			writeJSON(w, http.StatusServiceUnavailable, `{"detail":"`+witness+`"}`)
			return
		}
		echoHandler()(w, r)
	})
	c503 := newClient(t, other.URL)
	c503.now = clock.now
	unavailable.Store(true)
	_, err = get(t, c503, cor)
	if perr := checkErr(t, "503 with Retry-After", err, provider.KindUpstreamStatus, http.StatusServiceUnavailable); perr.RetryAfter != 0 {
		t.Errorf("503 with Retry-After: RetryAfter = %v, want 0", perr.RetryAfter)
	}
	unavailable.Store(false)
	if _, err := get(t, c503, cor); err != nil || other.count() != 2 {
		t.Errorf("after a 503 with Retry-After: %v, %d requests; want the next call to go out", err, other.count())
	}
}

// refusedURL refuses every connection: nothing listens on port 1 (R5).
const refusedURL = "http://127.0.0.1:1"

// U-SB-10: network errors (R5) and deadlines (R2), also while a call waits for
// its turn.
func TestNetworkAndTimeout(t *testing.T) {
	t.Parallel()
	john := book(t, "juan")
	passage := func(ctx context.Context, c *Client) error { // with a watchdog (R3)
		t.Helper()
		errs := make(chan error, 1)
		go func() {
			_, err := c.Passage(ctx, bible.NVI, john, 15, 16, 16)
			errs <- err
		}()
		return receive(t, "an answer", errs)
	}
	// hangUp closes the connection after writing start.
	hangUp := func(start string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			if conn, buf, err := http.NewResponseController(w).Hijack(); err == nil {
				_, _ = buf.WriteString(start)
				_ = buf.Flush()
				_ = conn.Close()
			}
		}
	}
	const half = "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: 5000\r\n\r\n[{\"id\":\"Texto"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for name, url := range map[string]string{
		"no answer": newServer(t, hangUp("")).URL, "half an answer": newServer(t, hangUp(half)).URL, "refused": refusedURL,
	} {
		checkErr(t, name, passage(ctx, newClient(t, url)), provider.KindNetwork, 0)
	}

	// blocked writes start and then blocks until it is cancelled (10 s at most).
	blocked := func(start string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if start != "" {
				_, _ = io.WriteString(w, start)
				_ = http.NewResponseController(w).Flush()
			}
			select {
			case <-r.Context().Done():
			case <-time.After(10 * time.Second):
			}
		}
	}
	idle := newServer(t, echoHandler())
	full := newClient(t, idle.URL)
	for range maxInFlight {
		full.turns <- struct{}{}
	}
	for name, c := range map[string]*Client{
		"blocked":            newClient(t, newServer(t, blocked("")).URL),
		"blocked body":       newClient(t, newServer(t, blocked(`[{"id":"Texto`)).URL),
		"waiting for a turn": full,
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		start := time.Now()
		err := passage(ctx, c)
		cancel()
		checkErr(t, name, err, provider.KindTimeout, 0)
		if el := time.Since(start); el > 2*time.Second {
			t.Errorf("%s: took %v", name, el)
		}
	}

	// A cancelled call is a network failure, not a timeout.
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	checkErr(t, "cancelled while it waits for a turn", passage(cancelled, full), provider.KindNetwork, 0)
	for range maxInFlight {
		<-full.turns
	}
	checkErr(t, "cancelled", passage(cancelled, full), provider.KindNetwork, 0)
	if n := idle.count(); n != 0 {
		t.Errorf("%d requests without a turn or after the cancellation, want 0", n)
	}
}

// U-SB-11: a valid 200 is kept for as long as its Cache-Control allows.
func TestResponseCache(t *testing.T) {
	t.Parallel()
	srv := newServer(t, echoHandler("Cache-Control", "public, max-age=14400", "Age", "400"))
	clock := newFakeClock()
	c := newClient(t, srv.URL)
	c.now = clock.now
	for i, step := range []struct {
		advance  time.Duration
		ref      ref
		requests int
	}{
		{0, juan, 1},
		{0, juan, 1},
		{0, cor, 2}, // another reference is another entry
		{0, ref{"juan", 15, 16, 17}, 3},
		{14000*time.Second - 1, juan, 3},
		{1, juan, 4}, // the 14 400 s less the 400 s of Age have passed
		{0, juan, 4},
	} {
		clock.advance(step.advance)
		got, err := get(t, c, step.ref)
		if n := srv.count(); err != nil || n != step.requests {
			t.Fatalf("step %d: %v, %d requests; want %d", i, err, n, step.requests)
		}
		if step.ref != juan {
			continue
		}
		if !slices.Equal(got, []provider.Verse{{Number: 16, Text: "Texto 15:16"}}) {
			t.Errorf("step %d: %v", i, got)
		}
		got[0].Text = "cambiado" // must change neither the entry nor the next hit
	}

	// John 15:16 goes out as 15:15-16 (D43): the bodies carry verse 15 too, so
	// that the invalid one fails for its ids and not for a missing verse.
	good := john16(item("spa-NVI:John", 15, 16, "16Texto"))
	other := answer(item("spa-RVR1960:John", 15, 15, "15Texto previo"), item("spa-RVR1960:John", 15, 16, "16Texto"))
	for name, tc := range map[string]struct {
		status       int
		body         string
		cacheControl string
		ok           bool
	}{
		"no Cache-Control": {200, good, "", true},
		"no-store":         {200, good, "no-store", true},
		"a 203":            {203, good, "max-age=60", true},
		"a 500":            {500, "{}", "max-age=60", false},
		"an invalid 200":   {200, other, "max-age=60", false},
	} {
		srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
			if tc.cacheControl != "" {
				w.Header().Set("Cache-Control", tc.cacheControl)
			}
			writeJSON(w, tc.status, tc.body)
		})
		c := newClient(t, srv.URL)
		for i := 1; i <= 2; i++ {
			if _, err := get(t, c, juan); (err == nil) != tc.ok || srv.count() != i {
				t.Errorf("%s, call %d: %v, %d requests; it must not be stored", name, i, err, srv.count())
			}
		}
	}
}

// signalCtx closes waiting the first time that Done is called. The client first
// calls it to wait for its turn, after it has looked at the cache, so a test
// knows that a call has got that far without using the clock (R1).
type signalCtx struct {
	context.Context
	once    sync.Once
	waiting chan struct{}
}

func newSignalCtx(ctx context.Context) *signalCtx {
	return &signalCtx{Context: ctx, waiting: make(chan struct{})}
}

func (c *signalCtx) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

// receive waits for a value of ch, with a watchdog (R3).
func receive[T any](t *testing.T, what string, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: nothing after 5 s", what)
		panic("unreachable")
	}
}

// heldServer holds every request until release is closed, and tells about each
// one that arrives. Its answers carry headers.
func heldServer(t *testing.T, headers ...string) (srv *server, arrived chan struct{}, release chan struct{}) {
	t.Helper()
	arrived, release = make(chan struct{}, 16), make(chan struct{})
	return newServer(t, func(w http.ResponseWriter, r *http.Request) {
		arrived <- struct{}{}
		select {
		case <-release:
		case <-r.Context().Done():
		}
		echoHandler(headers...)(w, r)
	}), arrived, release
}

// U-SB-12: at most four requests in flight, and every call gets its turn.
func TestTurns(t *testing.T) {
	t.Parallel()
	const calls = 8
	srv, arrived, release := heldServer(t)
	c, john := newClient(t, srv.URL), book(t, "juan")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	errs := make(chan error, calls)
	ctxs := make([]*signalCtx, calls)
	for i := range calls {
		ctxs[i] = newSignalCtx(ctx)
		go func() {
			got, err := c.Passage(ctxs[i], bible.NVI, john, 15, i+1, i+1)
			if want := fmt.Sprintf("Texto 15:%d", i+1); err == nil && (len(got) != 1 || got[0].Text != want) {
				err = fmt.Errorf("verse %d: %v", i+1, got)
			}
			errs <- err
		}()
	}
	for i := range calls {
		receive(t, "a call at its turn", ctxs[i].waiting)
	}
	for range maxInFlight {
		receive(t, "a request", arrived)
	}
	select { // a chance for a fifth request, which the right code never sends
	case <-arrived:
		t.Error("a fifth request arrived with four in flight")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	for range calls {
		if err := receive(t, "a result", errs); err != nil {
			t.Error(err)
		}
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if srv.maxInFlight != 4 || len(srv.reqs) != calls {
		t.Errorf("at most %d requests in flight and %d in all; want 4 and %d", srv.maxInFlight, len(srv.reqs), calls)
	}
}

// U-SB-12: a call that was waiting for its turn finds what another one has just
// stored, and sends nothing.
func TestTurnsCheckCacheAgain(t *testing.T) {
	t.Parallel()
	srv, arrived, release := heldServer(t, "Cache-Control", "max-age=60")
	c, john := newClient(t, srv.URL), book(t, "juan")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for range maxInFlight - 1 {
		c.turns <- struct{}{}
	}
	errs := make(chan error, 2)
	call := func(ctx context.Context) {
		got, err := c.Passage(ctx, bible.NVI, john, 15, 16, 16)
		if err == nil && !slices.Equal(got, []provider.Verse{{Number: 16, Text: "Texto 15:16"}}) {
			err = fmt.Errorf("got %v", got)
		}
		errs <- err
	}
	go call(ctx)
	receive(t, "the request of the first call", arrived) // it has the last turn
	second := newSignalCtx(ctx)
	go call(second)
	receive(t, "the second call at its turn", second.waiting)
	close(release)
	for range 2 {
		if err := receive(t, "a result", errs); err != nil {
			t.Error(err)
		}
	}
	if n := srv.count(); n != 1 {
		t.Errorf("%d requests, want only the one of the first call", n)
	}
	for range maxInFlight - 1 {
		<-c.turns
	}
}

// U-SB-12 (act.): a stored reference is served before any turn is taken: with
// the four turns busy, it neither waits nor sends anything (T-17).
func TestCacheBeforeTurns(t *testing.T) {
	t.Parallel()
	srv := newServer(t, echoHandler("Cache-Control", "max-age=60"))
	c, john := newClient(t, srv.URL), book(t, "juan")
	stored, err := get(t, c, juan)
	if err != nil {
		t.Fatal(err)
	}
	for range maxInFlight {
		c.turns <- struct{}{}
	}
	defer func() {
		for range maxInFlight {
			<-c.turns
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	call := newSignalCtx(ctx)
	type result struct {
		verses []provider.Verse
		err    error
	}
	done := make(chan result, 1)
	go func() {
		got, err := c.Passage(call, bible.NVI, john, 15, 16, 16)
		done <- result{got, err}
	}()
	select {
	case r := <-done:
		if r.err != nil || !slices.Equal(r.verses, stored) {
			t.Errorf("got %v, %v; want %v", r.verses, r.err, stored)
		}
	case <-call.waiting: // it went for a turn: the cache comes after it
		cancel()
		receive(t, "the call, once cancelled", done)
		t.Fatal("a stored reference waited for a turn")
	case <-time.After(5 * time.Second): // R3
		t.Fatal("nothing after 5 s")
	}
	if n := srv.count(); n != 1 {
		t.Errorf("%d requests, want only the first one", n)
	}
}

// U-SB-13: only nvi is served, and nothing is sent for what cannot be asked.
// checkErr checks the errors of U-SB-3…U-SB-10.
func TestVersions(t *testing.T) {
	t.Parallel()
	srv := newServer(t, echoHandler())
	c := newClient(t, srv.URL)
	if !c.Supports(bible.NVI) || c.Supports(bible.RV1960) {
		t.Errorf("Supports: nvi %v, rv1960 %v; want only nvi", c.Supports(bible.NVI), c.Supports(bible.RV1960))
	}
	ctx, john := context.Background(), book(t, "juan")
	if got, err := c.Passage(ctx, bible.RV1960, john, 15, 16, 16); !errors.Is(err, ErrUnsupportedVersion) || got != nil {
		t.Errorf("rv1960: %v, %v; want ErrUnsupportedVersion", got, err)
	}
	noCode := john
	noCode.OSIS = ""
	for _, tc := range []struct {
		book              bible.Book
		chapter, from, to int
	}{
		{john, 15, 0, 1}, {john, 15, -2, -1}, {john, 15, 17, 16}, {john, 0, 1, 1}, {noCode, 15, 16, 16}, {bible.Book{}, 15, 16, 16},
	} {
		if got, err := c.Passage(ctx, bible.NVI, tc.book, tc.chapter, tc.from, tc.to); !errors.Is(err, errRange) || got != nil {
			t.Errorf("%q %d:%d-%d: %v, %v; want errRange", tc.book.OSIS, tc.chapter, tc.from, tc.to, got, err)
		}
	}
	if n := srv.count(); n != 0 {
		t.Errorf("%d requests, want 0", n)
	}
}
