package topics

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"golang.org/x/sync/errgroup"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// VerseProvider fetches a passage; *bibleapi.Client, *bolls.Client,
// *youversion.Client and *spanishbible.Client implement it. Failures should be
// *provider.Error so that they are classified (anything else counts as a
// network failure).
type VerseProvider interface {
	Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error)
}

// BatchProvider is a provider that serves every reference of a topic in one
// request (*bolls.Client, decision D13 of docs/topics/plan.md §11.3.3):
// result i holds the verses of refs[i].
type BatchProvider interface {
	Passages(ctx context.Context, v bible.Version, refs []provider.Ref) ([][]provider.Verse, error)
}

// Attributor is a provider that gives the attribution of its own text
// (*youversion.Client, decision D22 of docs/topics/plan.md §12.3). An attempt
// with it asks for the attribution first, within the same deadline, and asks
// for no verse if that fails. The nvi of any other provider carries a fixed
// credit (bible.Version.Credit, D36).
type Attributor interface {
	Attribution(ctx context.Context, v bible.Version) (string, error)
}

// Source is one verse provider with its own time budget.
type Source struct {
	// Name is reported in the "provider" field: one of the Name constants of
	// package provider.
	Name string
	// Provider serves the verses. If it is also a BatchProvider, an attempt
	// makes a single call with every reference of the topic; if it is an
	// Attributor, its attribution comes first.
	Provider VerseProvider
	// Timeout (> 0) is the budget of one attempt: every reference of a topic.
	Timeout time.Duration
	// Supports reports whether the source serves a version; nil means every version.
	Supports func(bible.Version) bool
	// CacheTTL (>= 0) is how long a success is reused (decision D14 of
	// docs/topics/plan.md §11.3.3). It only counts for a fallback; 0 means no
	// cache. The cache keeps verses only, so an Attributor must have 0. Only
	// bolls.life uses it: YouVersion and API Biblia en español have caches of
	// their own, per response (D25 and D37).
	CacheTTL time.Duration
}

// reasonUnsupportedVersion is details.fallback.reason when no fallback is
// tried because none serves the requested version.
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
// Attribution is the one of an Attributor (YouVersion) or, with any other
// provider, the credit of the version: never empty for nvi, always for rv1960
// (D36).
type Result struct {
	Topic       Topic
	Provider    string
	Attribution string
	Verses      []VerseDTO
}

// Service resolves the verses of a topic from the primary source (Bible API)
// and, when that attempt fails, from the fallbacks of the version (bolls.life
// for rv1960; YouVersion, if it is active, and API Biblia en español for nvi),
// following docs/contract.md §2.3 and docs/topics/plan.md §10.4.3, §11.3.4,
// §12.4.3 and §14.4.3.
type Service struct {
	catalog   *Catalog
	primary   Source
	fallbacks []Source
	cache     *resultCache
	// now is the clock of the cache; the tests of the package replace it.
	now func() time.Time
}

// NewService builds the service. fallbacks are in order of preference: those of
// a version are all the ones whose Supports accepts it (D33). Without
// fallbacks the service keeps the strict behaviour of the challenge.
func NewService(catalog *Catalog, primary Source, fallbacks ...Source) *Service {
	return &Service{catalog: catalog, primary: primary, fallbacks: slices.Clone(fallbacks), cache: newResultCache(), now: time.Now}
}

// fallbacksFor returns the fallbacks that serve v, in order of preference.
func (s *Service) fallbacksFor(v bible.Version) []Source {
	var out []Source
	for _, fb := range s.fallbacks {
		if fb.Supports == nil || fb.Supports(v) {
			out = append(out, fb)
		}
	}
	return out
}

// newResult is the answer with the verses of one provider. Without an
// attribution of the provider's own, it carries the credit of the version:
// the credit belongs to the text, whoever serves it (D36).
func newResult(topic Topic, v bible.Version, name, attribution string, verses []VerseDTO) Result {
	if attribution == "" {
		attribution = v.Credit()
	}
	return Result{Topic: topic, Provider: name, Attribution: attribution, Verses: verses}
}

// Verses returns every verse of the topic from a single provider.
//
// The primary source is always tried first. If that attempt fails for any
// provider reason, the fallbacks that serve the version are tried in order,
// until one of them answers (D33). Each one fetches the whole topic again,
// with its own deadline, and what a failed attempt returned is discarded, so a
// response never mixes providers. No fallback is tried when there is none,
// when none serves the version (then details.fallback names the first one,
// with reason unsupported_version) or when the client is gone, which also
// stops the search between two fallbacks. If all of them fail, the error is
// the primary's (status, code and details) plus details.fallback, which
// describes the last fallback tried; the log has a line for each one.
//
// When a fallback's CacheTTL is positive, a success of it for the same topic
// and version less than CacheTTL old is served again instead of a new attempt
// (decision D14). It is only consulted when the turn of that fallback comes,
// so the primary still answers first on every request.
func (s *Service) Verses(ctx context.Context, topicID string, v bible.Version) (Result, error) {
	topic, ok := s.catalog.Get(topicID)
	if !ok {
		return Result{}, apierr.TopicNotFound(topicID)
	}

	verses, attribution, primaryFail := s.attempt(ctx, s.primary, topic, v)
	if primaryFail == nil {
		return newResult(topic, v, s.primary.Name, attribution, verses), nil
	}
	primaryErr := primaryFail.apiError(s.primary.Timeout)
	log := slog.With("topic", topicID, "version", v, "provider", s.primary.Name,
		"kind", primaryFail.kind, "ref", primaryFail.ref)

	fallbacks := s.fallbacksFor(v)
	switch {
	case len(s.fallbacks) == 0:
		log.Warn("provider error", "error", primaryFail.err)
		return Result{}, primaryErr
	case ctx.Err() != nil:
		log.Warn("provider error, request cancelled: no fallback", "error", primaryFail.err)
		return Result{}, primaryErr
	case len(fallbacks) == 0:
		first := s.fallbacks[0].Name
		log.Warn("provider error, fallback does not serve this version", "fallback", first, "error", primaryFail.err)
		return Result{}, primaryErr.WithFallback(map[string]any{"provider": first, "reason": reasonUnsupportedVersion})
	}

	var details map[string]any // of the last fallback tried
	for _, fb := range fallbacks {
		key := cacheKey{fallback: fb.Name, topicID: topic.ID, version: v}
		if fb.CacheTTL > 0 {
			if cached, ok := s.cache.get(key, s.now()); ok {
				log.Warn("provider fallback used", "fallback", fb.Name, "cache", "hit", "error", primaryFail.err)
				return newResult(topic, v, fb.Name, "", cached), nil
			}
		}

		verses, attribution, fallbackFail := s.attempt(ctx, fb, topic, v)
		if fallbackFail == nil {
			cache := "off"
			if fb.CacheTTL > 0 {
				s.cache.put(key, verses, s.now().Add(fb.CacheTTL))
				cache = "miss"
			}
			log.Warn("provider fallback used", "fallback", fb.Name, "cache", cache, "error", primaryFail.err)
			return newResult(topic, v, fb.Name, attribution, verses), nil
		}
		log.Warn("provider fallback failed", "fallback", fb.Name,
			"fallbackKind", fallbackFail.kind, "fallbackRef", fallbackFail.ref,
			"error", primaryFail.err, "fallbackError", fallbackFail.err)
		details = fallbackFail.fallbackDetails(fb.Name, fb.Timeout)
		if ctx.Err() != nil {
			break // the client is gone: the next fallback is not asked
		}
	}
	return Result{}, primaryErr.WithFallback(details)
}

// attempt fetches every reference of the topic from src within src.Timeout
// counted from now: the deadline derives from the request context, never from
// an earlier attempt, which may have expired already. An Attributor gives its
// attribution first, within the same deadline; if that fails, no verse is
// asked for. Then a BatchProvider gets a single call with every reference, in
// catalog order; any other provider, one call per reference, in parallel. All
// or nothing: on any failure nothing is returned.
func (s *Service) attempt(ctx context.Context, src Source, topic Topic, v bible.Version) ([]VerseDTO, string, *failure) {
	ctx, cancel := context.WithTimeout(ctx, src.Timeout)
	defer cancel()

	attribution := ""
	if a, ok := src.Provider.(Attributor); ok {
		var err error
		if attribution, err = a.Attribution(ctx, v); err != nil {
			return nil, "", classify(ctx, err)
		}
	}

	var results [][]provider.Verse
	var err error
	if bp, ok := src.Provider.(BatchProvider); ok {
		results, err = batch(ctx, bp, src.Name, topic, v)
	} else {
		results, err = perReference(ctx, src.Provider, topic, v)
	}
	if err != nil {
		return nil, "", classify(ctx, err)
	}

	out := make([]VerseDTO, 0)
	for i, ref := range topic.References {
		for _, vv := range results[i] {
			out = append(out, VerseDTO{Book: ref.Book.Name, Chapter: ref.Chapter, Verse: vv.Number, Text: vv.Text, Version: v})
		}
	}
	return out, attribution, nil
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
	// retryAfter is the provider's Retry-After (YouVersion and API Biblia en
	// español, D24 and D38); only kept for upstream_status.
	retryAfter time.Duration
	ref        string
	err        error
}

// classify maps the error of an attempt whose context is attemptCtx. If the
// attempt's deadline has expired, timeout wins over the first error (E11
// precedence). Anything that is not a *provider.Error counts as network.
func classify(attemptCtx context.Context, err error) *failure {
	f := &failure{kind: provider.KindNetwork, err: err}
	var perr *provider.Error
	if errors.As(err, &perr) {
		f.kind, f.upstreamStatus, f.retryAfter, f.ref = perr.Kind, perr.UpstreamStatus, perr.RetryAfter, perr.Ref
	}
	if errors.Is(attemptCtx.Err(), context.DeadlineExceeded) {
		f.kind = provider.KindTimeout
	}
	if f.kind != provider.KindUpstreamStatus {
		f.upstreamStatus, f.retryAfter = 0, 0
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

// fallbackDetails is details.fallback for a failed fallback attempt. A
// Retry-After becomes "retryAfter": the seconds left, rounded up.
func (f *failure) fallbackDetails(name string, timeout time.Duration) map[string]any {
	d := map[string]any{"provider": name, "reason": string(f.kind)}
	switch f.kind {
	case provider.KindUpstreamStatus:
		if f.upstreamStatus > 0 {
			d["upstreamStatus"] = f.upstreamStatus
		}
		if f.retryAfter > 0 {
			d["retryAfter"] = int((f.retryAfter + time.Second - 1) / time.Second)
		}
	case provider.KindTimeout:
		d["timeout"] = timeout.String()
	}
	return d
}
