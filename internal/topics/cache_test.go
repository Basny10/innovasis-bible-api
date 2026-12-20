package topics

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// Tests of the fallback cache (decision D14 of docs/topics/plan.md §11.3.3).
// The TTL is checked with a fake clock, never with time.Sleep.

// fakeClock is a settable clock for Service.now.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = t
}

// failingBatch is a primary that counts its attempts and always fails with
// invalid_payload, like Bible API without data; heal makes it answer.
type failingBatch struct {
	batchStub
	healthMu sync.Mutex
	healthy  bool
}

func newFailingBatch() *failingBatch {
	p := &failingBatch{}
	p.answer = func(refs []provider.Ref) ([][]provider.Verse, error) {
		p.healthMu.Lock()
		defer p.healthMu.Unlock()
		if !p.healthy {
			return nil, &provider.Error{Kind: provider.KindInvalidPayload}
		}
		out := make([][]provider.Verse, len(refs))
		for i, r := range refs {
			out[i] = placeholder(bible.RV1960, r.Book.Slug, r.Chapter, r.From, r.To)
		}
		return out, nil
	}
	return p
}

func (p *failingBatch) heal() {
	p.healthMu.Lock()
	defer p.healthMu.Unlock()
	p.healthy = true
}

// newCachedService wires prim and fb (rv1960 only) with a cache of ttl, on a
// fake clock.
func newCachedService(t *testing.T, prim VerseProvider, fb VerseProvider, ttl time.Duration) (*Service, *fakeClock) {
	t.Helper()
	src := fallbackSource(fb, time.Second)
	src.CacheTTL = ttl
	s := NewService(mustCatalog(t), primary(prim, time.Second), src)
	clock := &fakeClock{t: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
	s.now = clock.now
	return s, clock
}

func mustVerses(t *testing.T, s *Service, ctx context.Context, id string) Result {
	t.Helper()
	res, err := s.Verses(ctx, id, bible.RV1960)
	if err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	if res.Provider != provider.NameBolls {
		t.Fatalf("%s: provider %q", id, res.Provider)
	}
	return res
}

// U-SVC-15: a second request for the same topic is served from the cache:
// one fallback call, while the primary is still tried first every time. The
// key is the topic: another topic makes its own call.
func TestCacheHit(t *testing.T) {
	t.Parallel()
	prim, fb := newFailingBatch(), &batchStub{}
	s, _ := newCachedService(t, prim, fb, time.Hour)
	first := mustVerses(t, s, context.Background(), "soul")
	second := mustVerses(t, s, context.Background(), "soul")
	if !reflect.DeepEqual(first, second) {
		t.Errorf("the hit differs from the first answer:\n%+v\n%+v", first, second)
	}
	if b, _ := fb.counts(); b != 1 {
		t.Errorf("%d fallback calls, want 1", b)
	}
	if b, _ := prim.counts(); b != 2 {
		t.Errorf("%d primary attempts, want 2: the primary goes first on every request", b)
	}
	mustVerses(t, s, context.Background(), "baptism")
	if b, _ := fb.counts(); b != 2 {
		t.Errorf("%d fallback calls after another topic, want 2", b)
	}
}

// U-SVC-16: an entry is valid until TTL after it was stored, exclusive.
// CacheTTL 0 turns the cache off.
func TestCacheTTL(t *testing.T) {
	t.Parallel()
	fb := &batchStub{}
	s, clock := newCachedService(t, newFailingBatch(), fb, time.Hour)
	t0 := clock.now()
	steps := []struct {
		at    time.Duration
		calls int
	}{
		{0, 1},
		{time.Hour - time.Nanosecond, 1},   // still valid
		{time.Hour, 2},                     // expired: a new call, stored at t0+1h
		{2*time.Hour - time.Nanosecond, 2}, // the new entry is still valid
		{2 * time.Hour, 3},                 // and it expires in turn
	}
	for _, st := range steps {
		clock.set(t0.Add(st.at))
		mustVerses(t, s, context.Background(), "soul")
		if b, _ := fb.counts(); b != st.calls {
			t.Errorf("at t0+%v: %d fallback calls, want %d", st.at, b, st.calls)
		}
	}

	off := &batchStub{}
	s, _ = newCachedService(t, newFailingBatch(), off, 0)
	for i := 0; i < 3; i++ {
		mustVerses(t, s, context.Background(), "soul")
	}
	if b, _ := off.counts(); b != 3 {
		t.Errorf("CacheTTL 0: %d fallback calls for 3 requests, want 3", b)
	}
}

// U-SVC-17: errors are not stored; a healthy primary wins over an entry; nvi
// and a client that went away never read the cache.
func TestCacheWhatIsNotStoredNorServed(t *testing.T) {
	t.Parallel()
	limited := &batchStub{answer: func([]provider.Ref) ([][]provider.Verse, error) {
		return nil, &provider.Error{Provider: provider.NameBolls, Kind: provider.KindUpstreamStatus, UpstreamStatus: 429}
	}}
	s, _ := newCachedService(t, newFailingBatch(), limited, time.Hour)
	for i := 1; i <= 2; i++ {
		_, err := s.Verses(context.Background(), "soul", bible.RV1960)
		e := asAPIErr(t, err)
		want := map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "bolls.life", "reason": "upstream_status", "upstreamStatus": 429}}
		if e.Status != 502 || !reflect.DeepEqual(e.Details, want) {
			t.Errorf("request %d: %d %v", i, e.Status, e.Details)
		}
		if b, _ := limited.counts(); b != i {
			t.Errorf("request %d: %d fallback calls, want %d: a 429 is not stored", i, b, i)
		}
	}

	prim := newFailingBatch()
	s, _ = newCachedService(t, prim, &batchStub{}, time.Hour)
	mustVerses(t, s, context.Background(), "soul") // stored
	prim.heal()
	res, err := s.Verses(context.Background(), "soul", bible.RV1960)
	if err != nil || res.Provider != provider.NameBibleAPI {
		t.Errorf("with the primary healthy again: provider %q, %v", res.Provider, err)
	}

	s, clock := newCachedService(t, newFailingBatch(), &batchStub{}, time.Hour)
	canned := []VerseDTO{{Book: "Génesis", Chapter: 2, Verse: 7, Text: "[cache] marcador", Version: bible.NVI}}
	s.cache.put(cacheKey{fallback: provider.NameBolls, topicID: "soul", version: bible.NVI}, canned, clock.now().Add(time.Hour))
	_, err = s.Verses(context.Background(), "soul", bible.NVI)
	if e := asAPIErr(t, err); e.Status != 502 || !reflect.DeepEqual(e.Details["fallback"], map[string]any{"provider": "bolls.life", "reason": "unsupported_version"}) {
		t.Errorf("nvi: %d %v", e.Status, e.Details)
	}
	s.cache.put(cacheKey{fallback: provider.NameBolls, topicID: "soul", version: bible.RV1960}, canned, clock.now().Add(time.Hour))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = s.Verses(ctx, "soul", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 502 || e.Details["fallback"] != nil {
		t.Errorf("cancelled request: %d %v", e.Status, e.Details)
	}
}

// U-SVC-18: the cache hands out copies, and it is safe for concurrent use:
// 20 goroutines x 5 topics (run with -race).
func TestCacheCopiesAndConcurrency(t *testing.T) {
	t.Parallel()
	s, _ := newCachedService(t, newFailingBatch(), &batchStub{}, time.Hour)
	first := mustVerses(t, s, context.Background(), "soul")
	want := first.Verses[0].Text
	first.Verses[0].Text = "cambiado por el llamador"
	second := mustVerses(t, s, context.Background(), "soul")
	if second.Verses[0].Text != want {
		t.Errorf("a change to the first answer reached the cache: %q", second.Verses[0].Text)
	}
	second.Verses[0].Text = "cambiado otra vez"
	if third := mustVerses(t, s, context.Background(), "soul"); third.Verses[0].Text != want {
		t.Errorf("a change to a hit reached the cache: %q", third.Verses[0].Text)
	}

	s, _ = newCachedService(t, newFailingBatch(), &batchStub{}, time.Hour)
	ids := []string{"soul", "election", "baptism", "holy-supper", "clothing"}
	totals := map[string]int{}
	for _, id := range ids {
		topic, ok := mustCatalog(t).Get(id)
		if !ok {
			t.Fatalf("unknown topic %s", id)
		}
		for _, r := range topic.References {
			totals[id] += r.To - r.From + 1
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, 20*len(ids))
	for g := 0; g < 20; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, id := range ids {
				res, err := s.Verses(context.Background(), id, bible.RV1960)
				switch {
				case err != nil:
					errs <- fmt.Errorf("%s: %v", id, err)
				case res.Provider != provider.NameBolls || len(res.Verses) != totals[id]:
					errs <- fmt.Errorf("%s: provider %q, %d verses, want %d", id, res.Provider, len(res.Verses), totals[id])
				case res.Verses[0].Text != fmt.Sprintf("[rv1960] %s %d:%d", res.Topic.References[0].Book.Slug, res.Verses[0].Chapter, res.Verses[0].Verse):
					errs <- fmt.Errorf("%s: first verse %+v", id, res.Verses[0])
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
