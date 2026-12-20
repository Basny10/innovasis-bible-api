package config

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// U-CFG-9: SPANISH_BIBLE_* variables. The base URL may have a path, which is
// kept; every variable is validated even with FALLBACK_ENABLED=false.
func TestLoadSpanishBibleSettings(t *testing.T) {
	t.Parallel()
	enabled := map[string]bool{
		"false": false, "0": false, "FALSE": false, "f": false, "False": false,
		"true": true, "1": true, "True": true, "t": true, "TRUE": true, "": true,
	}
	for v, want := range enabled {
		cfg, err := LoadFrom(envOf(map[string]string{"SPANISH_BIBLE_ENABLED": v}))
		if err != nil || cfg.SpanishBibleEnabled != want {
			t.Errorf("SPANISH_BIBLE_ENABLED=%q: %v, %v; want %v", v, cfg.SpanishBibleEnabled, err, want)
		}
	}

	validURL := map[string]string{
		"https://example.invalid/dev/": "https://example.invalid/dev",
		"https://example.invalid/dev":  "https://example.invalid/dev",
		"http://fakeprovider:8081":     "http://fakeprovider:8081",
	}
	for v, want := range validURL {
		cfg, err := LoadFrom(envOf(map[string]string{"SPANISH_BIBLE_BASE_URL": v}))
		if err != nil || cfg.SpanishBibleBaseURL != want {
			t.Errorf("SPANISH_BIBLE_BASE_URL=%q: %q, %v; want %q", v, cfg.SpanishBibleBaseURL, err, want)
		}
	}

	cfg, err := LoadFrom(envOf(map[string]string{"SPANISH_BIBLE_TIMEOUT": "1500ms"}))
	if err != nil || cfg.SpanishBibleTimeout != 1500*time.Millisecond {
		t.Errorf("SPANISH_BIBLE_TIMEOUT=1500ms: %v, %v", cfg.SpanishBibleTimeout, err)
	}

	invalid := [][2]string{
		{"SPANISH_BIBLE_ENABLED", "si"},
		{"SPANISH_BIBLE_ENABLED", "yes"},
		{"SPANISH_BIBLE_ENABLED", "on"},
		{"SPANISH_BIBLE_BASE_URL", "ftp://x"},
		{"SPANISH_BIBLE_BASE_URL", "example.invalid"},
		{"SPANISH_BIBLE_BASE_URL", "https://"},
		{"SPANISH_BIBLE_TIMEOUT", "0"},
		{"SPANISH_BIBLE_TIMEOUT", "-1s"},
		{"SPANISH_BIBLE_TIMEOUT", "abc"},
	}
	for _, kv := range invalid {
		for _, off := range []string{"", "FALLBACK_ENABLED", "SPANISH_BIBLE_ENABLED"} {
			env := map[string]string{}
			if off != "" {
				env[off] = "false"
			}
			env[kv[0]] = kv[1]
			if _, err := LoadFrom(envOf(env)); err == nil || !strings.Contains(err.Error(), kv[0]) {
				t.Errorf("%v: err = %v; want an error naming %s", env, err, kv[0])
			}
		}
	}
}

// U-CFG-9: API Biblia en español is active only with both switches on.
func TestSpanishBibleActivation(t *testing.T) {
	t.Parallel()
	for _, fallback := range []bool{true, false} {
		for _, enabled := range []bool{true, false} {
			cfg, err := LoadFrom(envOf(map[string]string{
				"FALLBACK_ENABLED":      fmt.Sprint(fallback),
				"SPANISH_BIBLE_ENABLED": fmt.Sprint(enabled),
			}))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got, want := cfg.SpanishBibleActive(), fallback && enabled; got != want {
				t.Errorf("FALLBACK_ENABLED=%v SPANISH_BIBLE_ENABLED=%v: SpanishBibleActive = %v, want %v", fallback, enabled, got, want)
			}
		}
	}
}
