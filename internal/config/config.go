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
	DefaultFavoritesFile   = "data/favorites.json"
)

// Config is the validated runtime configuration of the API process.
type Config struct {
	Port            int
	BibleAPIBaseURL string
	BibleAPITimeout time.Duration
	FallbackEnabled bool
	FallbackBaseURL string
	FallbackTimeout time.Duration
	FavoritesFile   string
}

// Addr returns the listen address for the HTTP server.
func (c Config) Addr() string { return ":" + strconv.Itoa(c.Port) }

// Load reads the configuration from the process environment.
func Load() (Config, error) { return LoadFrom(os.Getenv) }

// LoadFrom reads the configuration using getenv; an empty value means "unset".
// Every variable is validated, including FALLBACK_BASE_URL and
// FALLBACK_TIMEOUT when the fallback is disabled.
func LoadFrom(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:            DefaultPort,
		BibleAPIBaseURL: DefaultBibleAPIBaseURL,
		BibleAPITimeout: DefaultBibleAPITimeout,
		FallbackEnabled: DefaultFallbackEnabled,
		FallbackBaseURL: DefaultFallbackBaseURL,
		FallbackTimeout: DefaultFallbackTimeout,
		FavoritesFile:   DefaultFavoritesFile,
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

	if v := strings.TrimSpace(getenv("FALLBACK_ENABLED")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("invalid FALLBACK_ENABLED %q: must be true or false (also 1/0, t/f, TRUE/FALSE, True/False)", v)
		}
		cfg.FallbackEnabled = b
	}
	if cfg.FallbackBaseURL, err = baseURL(getenv, "FALLBACK_BASE_URL", cfg.FallbackBaseURL); err != nil {
		return Config{}, err
	}
	if cfg.FallbackTimeout, err = timeout(getenv, "FALLBACK_TIMEOUT", cfg.FallbackTimeout); err != nil {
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
