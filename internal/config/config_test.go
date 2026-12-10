package config

import (
	"testing"
	"time"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// U-CFG-1 (updated 2026-12-09: new Bible API host and fallback defaults)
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
	if cfg.FavoritesFile != "data/favorites.json" {
		t.Errorf("favorites file = %q", cfg.FavoritesFile)
	}
	// Empty (or blank) values mean "unset".
	blank, err := LoadFrom(envOf(map[string]string{
		"BIBLE_API_BASE_URL": "", "FALLBACK_ENABLED": " ", "FALLBACK_BASE_URL": "", "FALLBACK_TIMEOUT": "",
	}))
	if err != nil || blank != cfg {
		t.Errorf("blank variables: %+v, %v", blank, err)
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
