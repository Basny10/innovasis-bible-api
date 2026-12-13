package app

import (
	"net/http"

	"innovasis-bible-api/internal/bibleapi"
	"innovasis-bible-api/internal/bolls"
	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/provider"
	"innovasis-bible-api/internal/topics"
)

// NewTopicsService builds the topics service with the providers of cfg
// (docs/topics/plan.md §10.4.6): Bible API is the primary source and, when
// cfg.FallbackEnabled, bolls.life is the fallback, which only serves rv1960.
// cmd/api uses it, and so do the integration tests, so they exercise the same
// wiring. Favorites never reach these clients.
func NewTopicsService(catalog *topics.Catalog, cfg config.Config) *topics.Service {
	primary := topics.Source{
		Name:     provider.NameBibleAPI,
		Provider: bibleapi.NewClient(cfg.BibleAPIBaseURL, &http.Client{}),
		Timeout:  cfg.BibleAPITimeout,
	}
	var fallback *topics.Source
	if cfg.FallbackEnabled {
		fb := bolls.NewClient(cfg.FallbackBaseURL, nil)
		fallback = &topics.Source{
			Name:     provider.NameBolls,
			Provider: fb,
			Timeout:  cfg.FallbackTimeout,
			Supports: fb.Supports,
			CacheTTL: cfg.FallbackCacheTTL,
		}
	}
	return topics.NewService(catalog, primary, fallback)
}
