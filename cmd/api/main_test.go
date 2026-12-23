package main

import (
	"bytes"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"testing"

	"innovasis-bible-api/internal/config"
)

// pair is a key of a log line and its value, unquoted.
type pair struct{ key, value string }

// pairsOf splits a line of slog's TextHandler into its keys and values, in
// order.
func pairsOf(t *testing.T, line string) []pair {
	t.Helper()
	var out []pair
	rest := strings.TrimSuffix(line, "\n")
	for rest != "" {
		key, v, ok := strings.Cut(rest, "=")
		if !ok || key == "" || strings.ContainsAny(key, ` "`) {
			t.Fatalf("not a line of key=value pairs: %q", line)
		}
		value, n := v, len(v)
		if strings.HasPrefix(v, `"`) {
			q, err := strconv.QuotedPrefix(v)
			if err != nil {
				t.Fatalf("bad quoted value in %q: %v", line, err)
			}
			value, _ = strconv.Unquote(q)
			n = len(q)
		} else if i := strings.IndexByte(v, ' '); i >= 0 {
			value, n = v[:i], i
		}
		out = append(out, pair{key, value})
		rest = strings.TrimPrefix(v[n:], " ")
	}
	return out
}

// The startup log line carries the settings of each provider and whether the
// fallback of nvi is active (docs/topics/plan.md §14.4.6 and §16.3): after
// level and msg, exactly these keys, in this order.
func TestStartupAttrs(t *testing.T) {
	t.Parallel()
	wantKeys := []string{"level", "msg", "addr", "bibleApiBaseUrl", "bibleApiTimeout", "fallbackEnabled",
		"fallbackBaseUrl", "fallbackTimeout", "fallbackCacheTtl", "spanishBible", "spanishBibleBaseUrl",
		"spanishBibleTimeout", "favoritesFile"}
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
		env  map[string]string
		want map[string]string
	}{
		{map[string]string{}, map[string]string{"level": "INFO", "msg": "api listening", "addr": ":8080",
			"bibleApiBaseUrl": config.DefaultBibleAPIBaseURL, "fallbackEnabled": "true", "fallbackBaseUrl": "https://bolls.life",
			"fallbackCacheTtl": "24h0m0s", "spanishBible": "on",
			"spanishBibleBaseUrl": "https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev", "spanishBibleTimeout": "10s",
			"favoritesFile": config.DefaultFavoritesFile}},
		{map[string]string{"SPANISH_BIBLE_ENABLED": "false", "SPANISH_BIBLE_BASE_URL": "http://fakeprovider:8081", "SPANISH_BIBLE_TIMEOUT": "2s"},
			map[string]string{"fallbackEnabled": "true", "spanishBible": "off", "spanishBibleBaseUrl": "http://fakeprovider:8081", "spanishBibleTimeout": "2s"}},
		{map[string]string{"FALLBACK_ENABLED": "false"},
			map[string]string{"fallbackEnabled": "false", "spanishBible": "off"}},
	}
	for _, tc := range cases {
		line := lineOf(tc.env)
		var keys []string
		values := map[string]string{}
		for _, p := range pairsOf(t, line) {
			keys = append(keys, p.key)
			values[p.key] = p.value
		}
		if !slices.Equal(keys, wantKeys) {
			t.Errorf("%v: keys %v, want %v", tc.env, keys, wantKeys)
		}
		for k, v := range tc.want {
			if values[k] != v {
				t.Errorf("%v: %s=%q, want %q, in %s", tc.env, k, values[k], v, line)
			}
		}
	}
}
