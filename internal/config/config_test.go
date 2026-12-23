package config

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// U-CFG-1 (updated 2026-12-09: new Bible API host and fallback defaults;
// 2026-12-10: FALLBACK_CACHE_TTL; 2026-12-18: API Biblia en español;
// 2026-12-22: only the settings of docs/contract.md §6, docs/topics/plan.md
// §16.3)
func TestLoadDefaults(t *testing.T) {
	t.Parallel()
	cfg, err := LoadFrom(envOf(nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8080 || cfg.Addr() != ":8080" {
		t.Errorf("port = %d", cfg.Port)
	}
	if cfg.BibleAPIBaseURL != "https://bibleapi.atticus64.deno.net" {
		t.Errorf("base url = %q", cfg.BibleAPIBaseURL)
	}
	if cfg.BibleAPITimeout != 5*time.Second {
		t.Errorf("timeout = %v", cfg.BibleAPITimeout)
	}
	if !cfg.FallbackEnabled || cfg.FallbackBaseURL != "https://bolls.life" || cfg.FallbackTimeout != 5*time.Second {
		t.Errorf("fallback = %v %q %v", cfg.FallbackEnabled, cfg.FallbackBaseURL, cfg.FallbackTimeout)
	}
	if cfg.FallbackCacheTTL != 24*time.Hour {
		t.Errorf("fallback cache TTL = %v", cfg.FallbackCacheTTL)
	}
	if cfg.FavoritesFile != "data/favorites.json" {
		t.Errorf("favorites file = %q", cfg.FavoritesFile)
	}
	// 2026-12-18: API Biblia en español, active without any configuration.
	if !cfg.SpanishBibleEnabled || cfg.SpanishBibleBaseURL != "https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev" ||
		cfg.SpanishBibleTimeout != 10*time.Second || !cfg.SpanishBibleActive() { // 10 s since 2026-12-20 (D45)
		t.Errorf("spanish bible = %v %q %v, active: %v", cfg.SpanishBibleEnabled, cfg.SpanishBibleBaseURL,
			cfg.SpanishBibleTimeout, cfg.SpanishBibleActive())
	}
	// Empty (or blank) values mean "unset".
	blank, err := LoadFrom(envOf(map[string]string{
		"PORT": " ", "BIBLE_API_BASE_URL": "", "BIBLE_API_TIMEOUT": " \t ",
		"FALLBACK_ENABLED": " ", "FALLBACK_BASE_URL": "", "FALLBACK_TIMEOUT": "", "FALLBACK_CACHE_TTL": " ",
		"SPANISH_BIBLE_ENABLED": " ", "SPANISH_BIBLE_BASE_URL": "", "SPANISH_BIBLE_TIMEOUT": " ", "FAVORITES_FILE": " ",
	}))
	if err != nil || blank != cfg {
		t.Errorf("blank variables: %+v, %v", blank, err)
	}
}

// U-CFG-10 (D49): LoadFrom asks getenv for exactly the 11 variables of the
// table of docs/contract.md §6 that config reads, all but GIN_MODE, which Gin
// reads. Any other variable is ignored: with an invalid value for every other
// name, the result is still that of U-CFG-1.
func TestLoadReadsOnlyTheContractVariables(t *testing.T) {
	t.Parallel()
	want := []string{"BIBLE_API_BASE_URL", "BIBLE_API_TIMEOUT", "FALLBACK_BASE_URL", "FALLBACK_CACHE_TTL",
		"FALLBACK_ENABLED", "FALLBACK_TIMEOUT", "FAVORITES_FILE", "PORT", "SPANISH_BIBLE_BASE_URL",
		"SPANISH_BIBLE_ENABLED", "SPANISH_BIBLE_TIMEOUT"}
	var asked []string
	defaults, err := LoadFrom(func(k string) string { asked = append(asked, k); return "" })
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(asked)
	if asked = slices.Compact(asked); !slices.Equal(asked, want) {
		t.Errorf("LoadFrom asks for %v, want exactly %v", asked, want)
	}

	// "inválido" is not a port, a duration, a boolean nor an absolute URL.
	got, err := LoadFrom(func(k string) string {
		if slices.Contains(want, k) {
			return ""
		}
		return "inválido"
	})
	if err != nil || got != defaults {
		t.Errorf("with every other variable invalid: %+v, %v; want %+v", got, err, defaults)
	}
}

// U-CFG-5: FALLBACK_CACHE_TTL is a Go duration of 0 or more; 0 turns the
// cache off. It is validated even with the fallback disabled.
func TestLoadFallbackCacheTTL(t *testing.T) {
	t.Parallel()
	valid := map[string]time.Duration{"0": 0, "0s": 0, "90m": 90 * time.Minute, "": 24 * time.Hour, " 1h ": time.Hour}
	for v, want := range valid {
		cfg, err := LoadFrom(envOf(map[string]string{"FALLBACK_CACHE_TTL": v}))
		if err != nil || cfg.FallbackCacheTTL != want {
			t.Errorf("FALLBACK_CACHE_TTL=%q: %v, %v; want %v", v, cfg.FallbackCacheTTL, err, want)
		}
	}
	for _, enabled := range []string{"", "false"} {
		for _, v := range []string{"-1s", "abc", "1"} {
			_, err := LoadFrom(envOf(map[string]string{"FALLBACK_CACHE_TTL": v, "FALLBACK_ENABLED": enabled}))
			if err == nil || !strings.Contains(err.Error(), "FALLBACK_CACHE_TTL") {
				t.Errorf("FALLBACK_CACHE_TTL=%q (FALLBACK_ENABLED=%q): err = %v", v, enabled, err)
			}
		}
	}
}

// U-CFG-4: fallback variables.
func TestLoadFallbackSettings(t *testing.T) {
	t.Parallel()
	enabled := map[string]bool{
		"false": false, "0": false, "FALSE": false, "f": false, "False": false,
		"true": true, "1": true, "True": true, "t": true, "TRUE": true, "": true,
	}
	for v, want := range enabled {
		cfg, err := LoadFrom(envOf(map[string]string{"FALLBACK_ENABLED": v}))
		if err != nil || cfg.FallbackEnabled != want {
			t.Errorf("FALLBACK_ENABLED=%q: %v, %v; want %v", v, cfg.FallbackEnabled, err, want)
		}
	}

	cfg, err := LoadFrom(envOf(map[string]string{
		"FALLBACK_ENABLED":  "false",
		"FALLBACK_BASE_URL": "http://fakeprovider:8081/",
		"FALLBACK_TIMEOUT":  "1500ms",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.FallbackEnabled || cfg.FallbackBaseURL != "http://fakeprovider:8081" || cfg.FallbackTimeout != 1500*time.Millisecond {
		t.Errorf("unexpected config: %+v", cfg)
	}

	invalid := map[string]map[string]string{
		"enabled si":            {"FALLBACK_ENABLED": "si"},
		"enabled yes":           {"FALLBACK_ENABLED": "yes"},
		"enabled on":            {"FALLBACK_ENABLED": "on"},
		"timeout zero":          {"FALLBACK_TIMEOUT": "0"},
		"timeout negative":      {"FALLBACK_TIMEOUT": "-1s"},
		"timeout garbage":       {"FALLBACK_TIMEOUT": "abc"},
		"base url ftp":          {"FALLBACK_BASE_URL": "ftp://x"},
		"base url no scheme":    {"FALLBACK_BASE_URL": "bolls.life"},
		"base url no host":      {"FALLBACK_BASE_URL": "https://"},
		"disabled, bad url":     {"FALLBACK_ENABLED": "false", "FALLBACK_BASE_URL": "ftp://x"},
		"disabled, bad timeout": {"FALLBACK_ENABLED": "false", "FALLBACK_TIMEOUT": "0"},
	}
	for name, env := range invalid {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := LoadFrom(envOf(env)); err == nil {
				t.Fatalf("expected error for %v", env)
			}
		})
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Parallel()
	cfg, err := LoadFrom(envOf(map[string]string{
		"PORT":               "9090",
		"BIBLE_API_BASE_URL": "http://localhost:8081",
		"BIBLE_API_TIMEOUT":  "1500ms",
		"FAVORITES_FILE":     "/data/favorites.json",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 9090 || cfg.BibleAPIBaseURL != "http://localhost:8081" ||
		cfg.BibleAPITimeout != 1500*time.Millisecond || cfg.FavoritesFile != "/data/favorites.json" {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

// U-CFG-2
func TestLoadInvalid(t *testing.T) {
	t.Parallel()
	cases := map[string]map[string]string{
		"port not numeric": {"PORT": "abc"},
		"port zero":        {"PORT": "0"},
		"port too large":   {"PORT": "70000"},
		"timeout zero":     {"BIBLE_API_TIMEOUT": "0"},
		"timeout negative": {"BIBLE_API_TIMEOUT": "-1s"},
		"timeout garbage":  {"BIBLE_API_TIMEOUT": "abc"},
		"base url ftp":     {"BIBLE_API_BASE_URL": "ftp://x"},
		"base url no host": {"BIBLE_API_BASE_URL": "http://"},
		"base url relative": {
			"BIBLE_API_BASE_URL": "localhost:8081",
		},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := LoadFrom(envOf(env)); err == nil {
				t.Fatalf("expected error for %v", env)
			}
		})
	}
}

// U-CFG-3
func TestLoadTrimsTrailingSlash(t *testing.T) {
	t.Parallel()
	cfg, err := LoadFrom(envOf(map[string]string{"BIBLE_API_BASE_URL": "http://fakeprovider:8081/"}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.BibleAPIBaseURL != "http://fakeprovider:8081" {
		t.Errorf("base url = %q", cfg.BibleAPIBaseURL)
	}
}
