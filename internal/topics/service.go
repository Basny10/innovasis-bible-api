package topics

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/sync/errgroup"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// VerseProvider fetches a passage; *bibleapi.Client and *bolls.Client
// implement it. Failures should be *provider.Error so that they are
// classified (anything else counts as a network failure).
type VerseProvider interface {
	Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error)
}

// BatchProvider is a provider that serves every reference of a topic in one
// request (*bolls.Client, decision D13 of docs/topics/plan.md §11.3.3):
// result i holds the verses of refs[i].
type BatchProvider interface {
	Passages(ctx context.Context, v bible.Version, refs []provider.Ref) ([][]provider.Verse, error)
}

// Source is one verse provider with its own time budget.
type Source struct {
	// Name is reported in the "provider" field: provider.NameBibleAPI or provider.NameBolls.
	Name string
	// Provider serves the verses. If it is also a BatchProvider, an attempt
	// makes a single call with every reference of the topic.
	Provider VerseProvider
	// Timeout (> 0) is the budget of one attempt: every reference of a topic.
	Timeout time.Duration
	// Supports reports whether the source serves a version; nil means every version.
	Supports func(bible.Version) bool
	// CacheTTL (>= 0) is how long a success is reused (decision D14 of
	// docs/topics/plan.md §11.3.3). It only counts for the fallback source;
	// 0 means no cache.
	CacheTTL time.Duration
}

// reasonUnsupportedVersion is details.fallback.reason when the fallback is not
// tried because it does not serve the requested version (nvi).
const reasonUnsupportedVersion = "unsupported_version"

// VerseDTO is one verse in GET /topics/{id}/verses. It has the same shape as
// the body of a "verse" favorite (minus "type").
type VerseDTO struct {
	Book    string        `json:"book"`
	Chapter int           `json:"chapter"`
	Verse   int           `json:"verse"`
	Text    string        `json:"text"`
	Version bible.Version `json:"version"`
}

// Result is a successful lookup. Every verse comes from Provider.
type Result struct {
	Topic    Topic
	Provider string
	Verses   []VerseDTO
}

// Service resolves the verses of a topic from the primary source (Bible API)
// and, when that attempt fails, from the fallback (bolls.life), following
// docs/contract.md §2.3 and docs/topics/plan.md §10.4.3 and §11.3.4.
type Service struct {
	catalog  *Catalog
	primary  Source
	fallback *Source
	cache    *resultCache
	// now is the clock of the cache; the tests of the package replace it.
	now func() time.Time
}

// NewService builds the service; a nil fallback disables it.
func NewService(catalog *Catalog, primary Source, fallback *Source) *Service {
	return &Service{catalog: catalog, primary: primary, fallback: fallback, cache: newResultCache(), now: time.Now}
}

// Verses returns every verse of the topic from a single provider.
//
// The primary source is always tried first. If that attempt fails for any
// provider reason, the fallback fetches the whole topic again, with its own
// deadline, unless it is disabled, the client is gone, or it does not serve
// the version. Whatever the primary returned is discarded, so a response never
// mixes providers. If both fail, the error is the primary's (status, code and
// details) plus details.fallback.
//
// When the fallback applies and its CacheTTL is positive, a success of the
// fallback for the same topic and version less than CacheTTL old is served
// again instead of a new attempt (decision D14). It is only consulted after
// the primary failed, so the primary still answers first on every request.
func (s *Service) Verses(ctx context.Context, topicID string, v bible.Version) (Result, error) {
	topic, ok := s.catalog.Get(topicID)
	if !ok {
		return Result{}, apierr.TopicNotFound(topicID)
	}

	verses, primaryFail := s.attempt(ctx, s.primary, topic, v)
	if primaryFail == nil {
		return Result{Topic: topic, Provider: s.primary.Name, Verses: verses}, nil
	}
	primaryErr := primaryFail.apiError(s.primary.Timeout)
	log := slog.With("topic", topicID, "version", v, "provider", s.primary.Name,
		"kind", primaryFail.kind, "ref", primaryFail.ref)

	switch {
	case s.fallback == nil:
		log.Warn("provider error", "error", primaryFail.err)
		return Result{}, primaryErr
	case ctx.Err() != nil:
		log.Warn("provider error, request cancelled: no fallback", "error", primaryFail.err)
		return Result{}, primaryErr
	case s.fallback.Supports != nil && !s.fallback.Supports(v):
		log.Warn("provider error, fallback does not serve this version", "fallback", s.fallback.Name, "error", primaryFail.err)
		return Result{}, primaryErr.WithFallback(map[string]any{"provider": s.fallback.Name, "reason": reasonUnsupportedVersion})
	}

	key, ttl := cacheKey{topicID: topic.ID, version: v}, s.fallback.CacheTTL
	if ttl > 0 {
		if cached, ok := s.cache.get(key, s.now()); ok {
			log.Warn("provider fallback used", "fallback", s.fallback.Name, "cache", "hit", "error", primaryFail.err)
			return Result{Topic: topic, Provider: s.fallback.Name, Verses: cached}, nil
		}
	}

	verses, fallbackFail := s.attempt(ctx, *s.fallback, topic, v)
	if fallbackFail == nil {
		cache := "off"
		if ttl > 0 {
			s.cache.put(key, verses, s.now().Add(ttl))
			cache = "miss"
		}
		log.Warn("provider fallback used", "fallback", s.fallback.Name, "cache", cache, "error", primaryFail.err)
		return Result{Topic: topic, Provider: s.fallback.Name, Verses: verses}, nil
	}
	log.Warn("provider fallback failed", "fallback", s.fallback.Name,
		"fallbackKind", fallbackFail.kind, "fallbackRef", fallbackFail.ref,
		"error", primaryFail.err, "fallbackError", fallbackFail.err)
	return Result{}, primaryErr.WithFallback(fallbackFail.fallbackDetails(s.fallback.Name, s.fallback.Timeout))
}

// attempt fetches every reference of the topic from src within src.Timeout
// counted from now: the deadline derives from the request context, never from
// an earlier attempt, which may have expired already. A BatchProvider gets a
// single call with every reference, in catalog order; any other provider, one
// call per reference, in parallel. All or nothing: on any failure nothing is
// returned.
func (s *Service) attempt(ctx context.Context, src Source, topic Topic, v bible.Version) ([]VerseDTO, *failure) {
	ctx, cancel := context.WithTimeout(ctx, src.Timeout)
	defer cancel()

	var results [][]provider.Verse
	var err error
	if bp, ok := src.Provider.(BatchProvider); ok {
		results, err = batch(ctx, bp, src.Name, topic, v)
	} else {
		results, err = perReference(ctx, src.Provider, topic, v)
	}
	if err != nil {
		return nil, classify(ctx, err)
	}

	out := make([]VerseDTO, 0)
	for i, ref := range topic.References {
		for _, vv := range results[i] {
			out = append(out, VerseDTO{Book: ref.Book.Name, Chapter: ref.Chapter, Verse: vv.Number, Text: vv.Text, Version: v})
		}
	}
	return out, nil
}

// batch asks bp for every reference of the topic in one call; a result
// without one entry per reference is an invalid payload.
func batch(ctx context.Context, bp BatchProvider, name string, topic Topic, v bible.Version) ([][]provider.Verse, error) {
	refs := make([]provider.Ref, len(topic.References))
	for i, r := range topic.References {
		refs[i] = provider.Ref(r)
	}
	results, err := bp.Passages(ctx, v, refs)
	if err != nil {
		return nil, err
	}
	if len(results) != len(refs) {
		return nil, &provider.Error{Provider: name, Kind: provider.KindInvalidPayload, Ref: topic.ID,
			Err: fmt.Errorf("got %d results for %d references", len(results), len(refs))}
	}
	return results, nil
}

// perReference asks p for each reference of the topic, in parallel; the
// first failure cancels the other calls.
func perReference(ctx context.Context, p VerseProvider, topic Topic, v bible.Version) ([][]provider.Verse, error) {
	results := make([][]provider.Verse, len(topic.References))
	g, gctx := errgroup.WithContext(ctx)
	for i, ref := range topic.References {
		g.Go(func() error {
			verses, err := p.Passage(gctx, v, ref.Book, ref.Chapter, ref.From, ref.To)
			if err != nil {
				return err
			}
			results[i] = verses
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}

// failure is a failed attempt, classified as in E8–E11 of docs/contract.md §5.
type failure struct {
	kind           provider.Kind
	upstreamStatus int
	ref            string
	err            error
}

// classify maps the error of an attempt whose context is attemptCtx. If the
// attempt's deadline has expired, timeout wins over the first error (E11
// precedence). Anything that is not a *provider.Error counts as network.
func classify(attemptCtx context.Context, err error) *failure {
	f := &failure{kind: provider.KindNetwork, err: err}
	var perr *provider.Error
	if errors.As(err, &perr) {
		f.kind, f.upstreamStatus, f.ref = perr.Kind, perr.UpstreamStatus, perr.Ref
	}
	if errors.Is(attemptCtx.Err(), context.DeadlineExceeded) {
		f.kind = provider.KindTimeout
	}
	if f.kind != provider.KindUpstreamStatus {
		f.upstreamStatus = 0
	}
	return f
}

// apiError is the response for a failed primary attempt (E8–E11).
func (f *failure) apiError(timeout time.Duration) *apierr.Error {
	if f.kind == provider.KindTimeout {
		return apierr.ProviderTimeout(timeout.String())
	}
	return apierr.ProviderError(string(f.kind), f.upstreamStatus)
}

// fallbackDetails is details.fallback for a failed fallback attempt.
func (f *failure) fallbackDetails(name string, timeout time.Duration) map[string]any {
	d := map[string]any{"provider": name, "reason": string(f.kind)}
	switch f.kind {
	case provider.KindUpstreamStatus:
		if f.upstreamStatus > 0 {
			d["upstreamStatus"] = f.upstreamStatus
		}
	case provider.KindTimeout:
		d["timeout"] = timeout.String()
	}
	return d
}
