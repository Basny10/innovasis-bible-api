package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"innovasis-bible-api/internal/config"
)

// The startup log line says whether YouVersion is active and why not, and
// whether API Biblia en español is; it never shows the key
// (docs/topics/plan.md §12.4.6, §14.4.6 and M-T-23).
func TestStartupAttrs(t *testing.T) {
	t.Parallel()
	const canary = "canario-clave-0123456789"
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
		cfg, err := config.LoadFrom(func(k string) string { return tc.env[k] })
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		slog.New(slog.NewTextHandler(&buf, nil)).Info("api listening", startupAttrs(cfg, ":8080")...)
		line := buf.String()
		if strings.Contains(line, canary) || strings.Contains(line, "REDACTED") {
			t.Errorf("%v: the line mentions the key: %s", tc.env, line)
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
