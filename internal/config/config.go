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
	DefaultPort            = 8080
	DefaultBibleAPIBaseURL = "https://bible-api.deno.dev"
	DefaultBibleAPITimeout = 5 * time.Second
	DefaultFavoritesFile   = "data/favorites.json"
)

// Config is the validated runtime configuration of the API process.
type Config struct {
	Port            int
	BibleAPIBaseURL string
	BibleAPITimeout time.Duration
	FavoritesFile   string
}

// Addr returns the listen address for the HTTP server.
func (c Config) Addr() string { return ":" + strconv.Itoa(c.Port) }

// Load reads the configuration from the process environment.
func Load() (Config, error) { return LoadFrom(os.Getenv) }

// LoadFrom reads the configuration using getenv; an empty value means "unset".
func LoadFrom(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:            DefaultPort,
		BibleAPIBaseURL: DefaultBibleAPIBaseURL,
		BibleAPITimeout: DefaultBibleAPITimeout,
		FavoritesFile:   DefaultFavoritesFile,
	}

	if v := strings.TrimSpace(getenv("PORT")); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, fmt.Errorf("invalid PORT %q: must be an integer between 1 and 65535", v)
		}
		cfg.Port = p
	}

	if v := strings.TrimSpace(getenv("BIBLE_API_BASE_URL")); v != "" {
		v = strings.TrimRight(v, "/")
		u, err := url.Parse(v)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return Config{}, fmt.Errorf("invalid BIBLE_API_BASE_URL %q: must be an absolute http or https URL", v)
		}
		cfg.BibleAPIBaseURL = v
	}

	if v := strings.TrimSpace(getenv("BIBLE_API_TIMEOUT")); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("invalid BIBLE_API_TIMEOUT %q: must be a positive Go duration such as 5s or 1500ms", v)
		}
		cfg.BibleAPITimeout = d
	}

	if v := strings.TrimSpace(getenv("FAVORITES_FILE")); v != "" {
		cfg.FavoritesFile = v
	}

	return cfg, nil
}
