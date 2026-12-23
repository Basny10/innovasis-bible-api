package app

import (
	"net/http"

	"innovasis-bible-api/internal/bibleapi"
	"innovasis-bible-api/internal/bolls"
	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/provider"
	"innovasis-bible-api/internal/spanishbible"
	"innovasis-bible-api/internal/topics"
)

// NewTopicsService builds the topics service with the providers of cfg
// (docs/topics/plan.md §10.4.6, §14.4.6 and §16): Bible API is the primary
// source of both versions. The fallbacks are bolls.life for rv1960, when
// cfg.FallbackEnabled, and API Biblia en español for nvi, when
// cfg.SpanishBibleActive (FALLBACK_ENABLED and SPANISH_BIBLE_ENABLED). None of
// them needs a key. The client of an inactive one is not even built. cmd/api
// uses it, and so do the integration tests, so they exercise the same wiring.
// Favorites never reach these clients.
func NewTopicsService(catalog *topics.Catalog, cfg config.Config) *topics.Service {
	primary := topics.Source{
		Name:     provider.NameBibleAPI,
		Provider: bibleapi.NewClient(cfg.BibleAPIBaseURL, &http.Client{}),
		Timeout:  cfg.BibleAPITimeout,
	}
	var fallbacks []topics.Source
	if cfg.FallbackEnabled {
		fb := bolls.NewClient(cfg.FallbackBaseURL, nil)
		fallbacks = append(fallbacks, topics.Source{
			Name:     provider.NameBolls,
			Provider: fb,
			Timeout:  cfg.FallbackTimeout,
			Supports: fb.Supports,
			CacheTTL: cfg.FallbackCacheTTL,
		})
	}
	if cfg.SpanishBibleActive() {
		// CacheTTL 0: the per-topic cache of D14 does not apply; the client
		// caches each response as its Cache-Control allows (D37).
		sb := spanishbible.NewClient(cfg.SpanishBibleBaseURL)
		fallbacks = append(fallbacks, topics.Source{
			Name:     provider.NameSpanishBible,
			Provider: sb,
			Timeout:  cfg.SpanishBibleTimeout,
			Supports: sb.Supports,
		})
	}
	return topics.NewService(catalog, primary, fallbacks...)
}
