package main

import (
	"bytes"
	"log/slog"
	"maps"
	"strings"
	"testing"

	"innovasis-bible-api/internal/config"
)

// The startup log line says whether YouVersion is active and why not, and
// whether API Biblia en español is; it never shows the key, nor anything
// taken from it, such as its length (D27; docs/topics/plan.md §12.4.6,
// §14.4.6 and M-T-23).
func TestStartupAttrs(t *testing.T) {
	t.Parallel()
	const canary = "canario-clave-0123456789"
	// another is a key with nothing in common with canary, not even its
	// length (24 is also in fallbackCacheTtl=24h0m0s, so the line is never
	// searched for a length).
	const another = "otra-clave-de-prueba-mucho-mas-larga"
	lineOf := func(env map[string]string) string { // without its time
		t.Helper()
		cfg, err := config.LoadFrom(func(k string) string { return env[k] })
		if err != nil {
			t.Fatal(err)
		}
		noTime := func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		}
		var buf bytes.Buffer
		slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{ReplaceAttr: noTime})).Info("api listening", startupAttrs(cfg, ":8080")...)
		return buf.String()
	}
	cases := []struct {
		env        map[string]string
		want, deny []string
	}{
		{map[string]string{"YOUVERSION_APP_KEY": canary},
			[]string{"youversion=on", "youversionBaseUrl=https://api.youversion.com", "youversionBibleId=128", "youversionTimeout=5s", "spanishBible=on"},
			[]string{"youversionOff"}},
		{map[string]string{},
			[]string{"youversion=off", `youversionOff="no key"`, "spanishBible=on",
				"spanishBibleBaseUrl=https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev", "spanishBibleTimeout=10s"}, nil},
		{map[string]string{"SPANISH_BIBLE_ENABLED": "false", "SPANISH_BIBLE_BASE_URL": "http://fakeprovider:8081", "SPANISH_BIBLE_TIMEOUT": "2s"},
			[]string{"spanishBible=off", "spanishBibleBaseUrl=http://fakeprovider:8081", "spanishBibleTimeout=2s"}, nil},
		{map[string]string{"YOUVERSION_APP_KEY": canary, "YOUVERSION_ENABLED": "false"},
			[]string{"youversion=off", "youversionOff=disabled"}, nil},
		{map[string]string{"YOUVERSION_APP_KEY": canary, "YOUVERSION_ENABLED": "false", "FALLBACK_ENABLED": "false"},
			[]string{"youversion=off", `youversionOff="fallback disabled"`, "spanishBible=off"}, nil},
	}
	for _, tc := range cases {
		line := lineOf(tc.env)
		if strings.Contains(line, canary) || strings.Contains(line, "REDACTED") {
			t.Errorf("%v: the line mentions the key: %s", tc.env, line)
		}
		if _, ok := tc.env["YOUVERSION_APP_KEY"]; ok {
			other := maps.Clone(tc.env)
			other["YOUVERSION_APP_KEY"] = another
			if got := lineOf(other); got != line {
				t.Errorf("%v: the line depends on the key: %s with it, %s with another one", tc.env, line, got)
			}
		}
		for _, w := range tc.want {
			if !strings.Contains(line, w) {
				t.Errorf("%v: no %s in %s", tc.env, w, line)
			}
		}
		for _, d := range tc.deny {
			if strings.Contains(line, d) {
				t.Errorf("%v: unexpected %s in %s", tc.env, d, line)
			}
		}
	}
}
