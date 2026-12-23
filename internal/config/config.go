// Package config loads the service configuration from environment variables
// (docs/contract.md §6).
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Defaults documented in docs/contract.md §6.
const (
	DefaultPort = 8080
	// DefaultBibleAPIBaseURL is the new Bible API host since 2026-12-09
	// (before: https://bible-api.deno.dev, which no longer resolves).
	DefaultBibleAPIBaseURL = "https://bibleapi.atticus64.deno.net"
	DefaultBibleAPITimeout = 5 * time.Second
	DefaultFallbackEnabled = true
	DefaultFallbackBaseURL = "https://bolls.life"
	DefaultFallbackTimeout = 5 * time.Second
	// DefaultFallbackCacheTTL is how long a fallback success is reused
	// (decision D14 of docs/topics/plan.md §11.3.3); 0 turns the cache off.
	DefaultFallbackCacheTTL = 24 * time.Hour
	DefaultFavoritesFile    = "data/favorites.json"

	// API Biblia en español, the nvi fallback that needs no key
	// (docs/topics/plan.md §14, D32). Its base URL has a path, /dev. Its
	// timeout covers the wait for a turn too: the five topics at once, with
	// nothing stored, are 20 requests, 4 at a time (D45).
	DefaultSpanishBibleEnabled = true
	DefaultSpanishBibleBaseURL = "https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev"
	DefaultSpanishBibleTimeout = 10 * time.Second
)

// Config is the validated runtime configuration of the API process. None of
// its settings is secret.
type Config struct {
	Port             int
	BibleAPIBaseURL  string
	BibleAPITimeout  time.Duration
	FallbackEnabled  bool
	FallbackBaseURL  string
	FallbackTimeout  time.Duration
	FallbackCacheTTL time.Duration
	FavoritesFile    string

	SpanishBibleEnabled bool
	SpanishBibleBaseURL string
	SpanishBibleTimeout time.Duration
}

// Addr returns the listen address for the HTTP server.
func (c Config) Addr() string { return ":" + strconv.Itoa(c.Port) }

// SpanishBibleActive reports whether API Biblia en español serves nvi when
// Bible API fails (D32): with FALLBACK_ENABLED and SPANISH_BIBLE_ENABLED, both
// on by default. It needs no key.
func (c Config) SpanishBibleActive() bool {
	return c.FallbackEnabled && c.SpanishBibleEnabled
}

// Load reads the configuration from the process environment.
func Load() (Config, error) { return LoadFrom(os.Getenv) }

// LoadFrom reads the configuration using getenv; an empty value means "unset".
// It only asks getenv for the variables of docs/contract.md §6 that the
// service reads, all but GIN_MODE, which Gin reads: any other variable is
// ignored, without an error or a warning (D49). Every variable is validated:
// FALLBACK_BASE_URL, FALLBACK_TIMEOUT and FALLBACK_CACHE_TTL also when the
// fallback is disabled, and every SPANISH_BIBLE_* variable also when API
// Biblia en español is inactive.
func LoadFrom(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:             DefaultPort,
		BibleAPIBaseURL:  DefaultBibleAPIBaseURL,
		BibleAPITimeout:  DefaultBibleAPITimeout,
		FallbackEnabled:  DefaultFallbackEnabled,
		FallbackBaseURL:  DefaultFallbackBaseURL,
		FallbackTimeout:  DefaultFallbackTimeout,
		FallbackCacheTTL: DefaultFallbackCacheTTL,
		FavoritesFile:    DefaultFavoritesFile,

		SpanishBibleEnabled: DefaultSpanishBibleEnabled,
		SpanishBibleBaseURL: DefaultSpanishBibleBaseURL,
		SpanishBibleTimeout: DefaultSpanishBibleTimeout,
	}

	if v := strings.TrimSpace(getenv("PORT")); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, fmt.Errorf("invalid PORT %q: must be an integer between 1 and 65535", v)
		}
		cfg.Port = p
	}

	var err error
	if cfg.BibleAPIBaseURL, err = baseURL(getenv, "BIBLE_API_BASE_URL", cfg.BibleAPIBaseURL); err != nil {
		return Config{}, err
	}
	if cfg.BibleAPITimeout, err = timeout(getenv, "BIBLE_API_TIMEOUT", cfg.BibleAPITimeout); err != nil {
		return Config{}, err
	}

	if cfg.FallbackEnabled, err = boolean(getenv, "FALLBACK_ENABLED", cfg.FallbackEnabled); err != nil {
		return Config{}, err
	}
	if cfg.FallbackBaseURL, err = baseURL(getenv, "FALLBACK_BASE_URL", cfg.FallbackBaseURL); err != nil {
		return Config{}, err
	}
	if cfg.FallbackTimeout, err = timeout(getenv, "FALLBACK_TIMEOUT", cfg.FallbackTimeout); err != nil {
		return Config{}, err
	}
	if cfg.FallbackCacheTTL, err = cacheTTL(getenv, "FALLBACK_CACHE_TTL", cfg.FallbackCacheTTL); err != nil {
		return Config{}, err
	}

	// SPANISH_BIBLE_BASE_URL is validated like BIBLE_API_BASE_URL: its path,
	// /dev, is fine.
	if cfg.SpanishBibleEnabled, err = boolean(getenv, "SPANISH_BIBLE_ENABLED", cfg.SpanishBibleEnabled); err != nil {
		return Config{}, err
	}
	if cfg.SpanishBibleBaseURL, err = baseURL(getenv, "SPANISH_BIBLE_BASE_URL", cfg.SpanishBibleBaseURL); err != nil {
		return Config{}, err
	}
	if cfg.SpanishBibleTimeout, err = timeout(getenv, "SPANISH_BIBLE_TIMEOUT", cfg.SpanishBibleTimeout); err != nil {
		return Config{}, err
	}

	if v := strings.TrimSpace(getenv("FAVORITES_FILE")); v != "" {
		cfg.FavoritesFile = v
	}

	return cfg, nil
}

// baseURL reads an absolute http(s) URL with a host; a trailing "/" is trimmed.
func baseURL(getenv func(string) string, name, def string) (string, error) {
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return def, nil
	}
	v = strings.TrimRight(v, "/")
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("invalid %s %q: must be an absolute http or https URL", name, v)
	}
	return v, nil
}

// boolean reads a strconv.ParseBool value.
func boolean(getenv func(string) string, name string, def bool) (bool, error) {
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return def, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("invalid %s %q: must be true or false (also 1/0, t/f, TRUE/FALSE, True/False)", name, v)
	}
	return b, nil
}

// timeout reads a positive Go duration.
func timeout(getenv func(string) string, name string, def time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid %s %q: must be a positive Go duration such as 5s or 1500ms", name, v)
	}
	return d, nil
}

// cacheTTL reads a Go duration of 0 or more: 0 turns the cache off.
func cacheTTL(getenv func(string) string, name string, def time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("invalid %s %q: must be a Go duration of 0 or more, such as 24h or 90m (0 turns the cache off)", name, v)
	}
	return d, nil
}
