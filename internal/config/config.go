// Package config loads the service configuration from environment variables
// (docs/contract.md §6).
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"innovasis-bible-api/internal/secret"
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

	// YouVersion Platform, an optional nvi fallback (docs/topics/plan.md §12,
	// D18, D20 and D28). It is only active with the operator's
	// YOUVERSION_APP_KEY.
	DefaultYouVersionEnabled = true
	DefaultYouVersionBaseURL = "https://api.youversion.com"
	DefaultYouVersionBibleID = 128
	DefaultYouVersionTimeout = 5 * time.Second

	// API Biblia en español, the nvi fallback that needs no key
	// (docs/topics/plan.md §14, D32). Its base URL has a path, /dev. Its
	// timeout covers the wait for a turn too: the five topics at once, with
	// nothing stored, are 20 requests, 4 at a time (D45).
	DefaultSpanishBibleEnabled = true
	DefaultSpanishBibleBaseURL = "https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev"
	DefaultSpanishBibleTimeout = 10 * time.Second
)

// YouVersionBibleIDs are the NVI editions of Biblica that YOUVERSION_BIBLE_ID
// accepts (D18): 128 (NVI 2025), 2664 (NVI 2015) and 1637 (NVI, peninsular
// Spanish). Any other id would serve another translation as nvi.
var YouVersionBibleIDs = []int{128, 2664, 1637}

// errAppKey is the only error YOUVERSION_APP_KEY produces. It names the
// variable but never shows its value (D27).
var errAppKey = errors.New("invalid YOUVERSION_APP_KEY: must be visible ASCII characters without spaces or quotes (value not shown)")

// Config is the validated runtime configuration of the API process. The
// YouVersion App Key is a secret.Secret in an exported field, so printing,
// logging or encoding a Config shows "[REDACTED]" instead of the key.
type Config struct {
	Port              int
	BibleAPIBaseURL   string
	BibleAPITimeout   time.Duration
	FallbackEnabled   bool
	FallbackBaseURL   string
	FallbackTimeout   time.Duration
	FallbackCacheTTL  time.Duration
	YouVersionEnabled bool
	YouVersionAppKey  secret.Secret
	YouVersionBaseURL string
	YouVersionBibleID int
	YouVersionTimeout time.Duration
	FavoritesFile     string

	SpanishBibleEnabled bool
	SpanishBibleBaseURL string
	SpanishBibleTimeout time.Duration
}

// Addr returns the listen address for the HTTP server.
func (c Config) Addr() string { return ":" + strconv.Itoa(c.Port) }

// YouVersionActive reports whether YouVersion serves nvi when Bible API fails
// (D20): only with FALLBACK_ENABLED, YOUVERSION_ENABLED and a key.
func (c Config) YouVersionActive() bool {
	return c.FallbackEnabled && c.YouVersionEnabled && !c.YouVersionAppKey.IsZero()
}

// YouVersionOffReason says why YouVersion is inactive, for the startup log:
// "fallback disabled", then "disabled", then "no key", in that order of
// priority; "" when it is active.
func (c Config) YouVersionOffReason() string {
	switch {
	case !c.FallbackEnabled:
		return "fallback disabled"
	case !c.YouVersionEnabled:
		return "disabled"
	case c.YouVersionAppKey.IsZero():
		return "no key"
	}
	return ""
}

// SpanishBibleActive reports whether API Biblia en español serves nvi when
// Bible API, and YouVersion if it is active, fail (D32): with FALLBACK_ENABLED
// and SPANISH_BIBLE_ENABLED, both on by default. It needs no key.
func (c Config) SpanishBibleActive() bool {
	return c.FallbackEnabled && c.SpanishBibleEnabled
}

// Load reads the configuration from the process environment.
func Load() (Config, error) { return LoadFrom(os.Getenv) }

// LoadFrom reads the configuration using getenv; an empty value means "unset".
// Every variable is validated: FALLBACK_BASE_URL, FALLBACK_TIMEOUT and
// FALLBACK_CACHE_TTL also when the fallback is disabled, and every
// YOUVERSION_* and SPANISH_BIBLE_* variable also when its provider is
// inactive.
func LoadFrom(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:              DefaultPort,
		BibleAPIBaseURL:   DefaultBibleAPIBaseURL,
		BibleAPITimeout:   DefaultBibleAPITimeout,
		FallbackEnabled:   DefaultFallbackEnabled,
		FallbackBaseURL:   DefaultFallbackBaseURL,
		FallbackTimeout:   DefaultFallbackTimeout,
		FallbackCacheTTL:  DefaultFallbackCacheTTL,
		YouVersionEnabled: DefaultYouVersionEnabled,
		YouVersionBaseURL: DefaultYouVersionBaseURL,
		YouVersionBibleID: DefaultYouVersionBibleID,
		YouVersionTimeout: DefaultYouVersionTimeout,
		FavoritesFile:     DefaultFavoritesFile,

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

	if cfg.YouVersionAppKey, err = appKey(getenv); err != nil {
		return Config{}, err
	}
	if cfg.YouVersionEnabled, err = boolean(getenv, "YOUVERSION_ENABLED", cfg.YouVersionEnabled); err != nil {
		return Config{}, err
	}
	if cfg.YouVersionBaseURL, err = youVersionBaseURL(getenv, cfg.YouVersionBaseURL); err != nil {
		return Config{}, err
	}
	if cfg.YouVersionBibleID, err = bibleID(getenv, cfg.YouVersionBibleID); err != nil {
		return Config{}, err
	}
	if cfg.YouVersionTimeout, err = timeout(getenv, "YOUVERSION_TIMEOUT", cfg.YouVersionTimeout); err != nil {
		return Config{}, err
	}

	// SPANISH_BIBLE_BASE_URL is validated like BIBLE_API_BASE_URL: a path is
	// fine, and no key travels to it, so it does not need the stricter rule of
	// YOUVERSION_BASE_URL.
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

// youVersionBaseURL reads YOUVERSION_BASE_URL (contract §6): an origin
// without a path (a trailing "/" is trimmed), a query, a fragment or
// credentials. It must be https, so that the key does not travel unencrypted,
// except towards the hosts that localHost accepts. A value with "@", "?" or
// "#" could carry a credential, so its error does not show it.
func youVersionBaseURL(getenv func(string) string, def string) (string, error) {
	const name = "YOUVERSION_BASE_URL"
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return def, nil
	}
	if strings.ContainsAny(v, "@?#") {
		return "", fmt.Errorf("invalid %s: must not contain credentials, a query or a fragment (value not shown)", name)
	}
	v = strings.TrimRight(v, "/")
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Hostname() == "" {
		return "", fmt.Errorf("invalid %s %q: must be an absolute https URL such as %s", name, v, DefaultYouVersionBaseURL)
	}
	if u.Path != "" || u.RawPath != "" || u.Opaque != "" {
		return "", fmt.Errorf("invalid %s %q: must not have a path; the client adds /v1", name, v)
	}
	if u.Scheme == "http" && !localHost(u.Hostname()) {
		return "", fmt.Errorf("invalid %s %q: must use https; http is only allowed towards a loopback IP without a zone (127.0.0.0/8 or ::1) or a dotless name that starts with a letter and has only ASCII letters, digits, - and _, such as localhost or fakeprovider", name, v)
	}
	return v, nil
}

// plainName is a dotless name of ASCII letters, digits, "-" and "_" that
// starts with a letter (T-14, docs/topics/plan.md §13.3). A non-ASCII dot such
// as U+3002 is out because Go turns it into "." when it connects, and a
// leading digit because some systems read a number such as 134744072 as an IP
// (8.8.8.8).
var plainName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// localHost reports whether http is allowed towards host, which comes decoded
// and without port or brackets: a loopback IP (127.0.0.0/8 or ::1) without a
// zone, or a plainName, such as localhost or a Compose service. An IP with a
// zone is neither: net.ParseIP does not accept it, and plainName has no ":"
// or "%". A plain name can also be another machine of the network
// (http://nas:8081), which looks the same as a Compose service.
func localHost(host string) bool {
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return plainName.MatchString(host)
}

// appKey reads YOUVERSION_APP_KEY: both ends are trimmed and the rest must be
// visible ASCII without quotes. Empty means no key. The error never shows the
// value.
func appKey(getenv func(string) string) (secret.Secret, error) {
	v := strings.TrimSpace(getenv("YOUVERSION_APP_KEY"))
	for i := 0; i < len(v); i++ {
		if c := v[i]; c < '!' || c > '~' || c == '"' || c == '\'' {
			return secret.Secret{}, errAppKey
		}
	}
	return secret.New(v), nil
}

// bibleID reads YOUVERSION_BIBLE_ID, one of YouVersionBibleIDs (D18).
func bibleID(getenv func(string) string, def int) (int, error) {
	v := strings.TrimSpace(getenv("YOUVERSION_BIBLE_ID"))
	if v == "" {
		return def, nil
	}
	id, err := strconv.Atoi(v)
	if err != nil || !slices.Contains(YouVersionBibleIDs, id) {
		return 0, fmt.Errorf("invalid YOUVERSION_BIBLE_ID %q: must be 128, 2664 or 1637, the NVI editions of Biblica", v)
	}
	return id, nil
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
