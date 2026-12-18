package app

import (
	"net/http"

	"innovasis-bible-api/internal/bibleapi"
	"innovasis-bible-api/internal/bolls"
	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/provider"
	"innovasis-bible-api/internal/topics"
	"innovasis-bible-api/internal/youversion"
)

// NewTopicsService builds the topics service with the providers of cfg
// (docs/topics/plan.md §10.4.6 and §12.4.6): Bible API is the primary source
// of both versions. The fallbacks, in this order, are bolls.life for rv1960,
// when cfg.FallbackEnabled, and YouVersion for nvi, only when
// cfg.YouVersionActive (FALLBACK_ENABLED, YOUVERSION_ENABLED and a key):
// otherwise its client is not even built. cmd/api uses it, and so do the
// integration tests, so they exercise the same wiring. Favorites never reach
// these clients, and only the YouVersion client gets the key.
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
	if cfg.YouVersionActive() {
		yv := youversion.NewClient(youversion.Options{
			BaseURL: cfg.YouVersionBaseURL,
			BibleID: cfg.YouVersionBibleID,
			Key:     cfg.YouVersionAppKey,
		})
		// CacheTTL 0: the per-topic cache of D14 does not apply; the client
		// caches each response as its Cache-Control allows (D25).
		fallbacks = append(fallbacks, topics.Source{
			Name:     provider.NameYouVersion,
			Provider: yv,
			Timeout:  cfg.YouVersionTimeout,
			Supports: yv.Supports,
		})
	}
	return topics.NewService(catalog, primary, fallbacks...)
}
