package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// canary is never a real key (docs/topics/plan.md §12.6).
const canary = "canario-clave-0123456789"

// U-CFG-6: YouVersion variables. Every one of them is validated even with
// FALLBACK_ENABLED=false, when YouVersion can never be active.
func TestLoadYouVersionSettings(t *testing.T) {
	t.Parallel()
	enabled := map[string]bool{
		"false": false, "0": false, "FALSE": false, "f": false, "False": false,
		"true": true, "1": true, "True": true, "t": true, "TRUE": true, "": true,
	}
	for v, want := range enabled {
		cfg, err := LoadFrom(envOf(map[string]string{"YOUVERSION_ENABLED": v}))
		if err != nil || cfg.YouVersionEnabled != want {
			t.Errorf("YOUVERSION_ENABLED=%q: %v, %v; want %v", v, cfg.YouVersionEnabled, err, want)
		}
	}

	validURL := map[string]string{
		"https://api.youversion.com/": "https://api.youversion.com",
		"http://localhost:8081":       "http://localhost:8081",
		"http://127.0.0.1:1234":       "http://127.0.0.1:1234",
		"http://[::1]:8081":           "http://[::1]:8081",
		"http://fakeprovider:8081":    "http://fakeprovider:8081",
		"http://fake_provider-2:8081": "http://fake_provider-2:8081",
	}
	for v, want := range validURL {
		cfg, err := LoadFrom(envOf(map[string]string{"YOUVERSION_BASE_URL": v}))
		if err != nil || cfg.YouVersionBaseURL != want {
			t.Errorf("YOUVERSION_BASE_URL=%q: %q, %v; want %q", v, cfg.YouVersionBaseURL, err, want)
		}
	}

	validID := map[string]int{"128": 128, "2664": 2664, "1637": 1637, " 128 ": 128}
	for v, want := range validID {
		cfg, err := LoadFrom(envOf(map[string]string{"YOUVERSION_BIBLE_ID": v}))
		if err != nil || cfg.YouVersionBibleID != want {
			t.Errorf("YOUVERSION_BIBLE_ID=%q: %d, %v; want %d", v, cfg.YouVersionBibleID, err, want)
		}
	}

	cfg, err := LoadFrom(envOf(map[string]string{"YOUVERSION_TIMEOUT": "1500ms", "YOUVERSION_APP_KEY": "  " + canary + "  "}))
	if err != nil || cfg.YouVersionTimeout != 1500*time.Millisecond {
		t.Errorf("YOUVERSION_TIMEOUT=1500ms: %v, %v", cfg.YouVersionTimeout, err)
	}
	if cfg.YouVersionAppKey.Value() != canary {
		t.Error("YOUVERSION_APP_KEY: both ends must be trimmed")
	}

	invalid := map[string][2]string{
		"enabled si":          {"YOUVERSION_ENABLED", "si"},
		"enabled yes":         {"YOUVERSION_ENABLED", "yes"},
		"enabled on":          {"YOUVERSION_ENABLED", "on"},
		"url http dotted":     {"YOUVERSION_BASE_URL", "http://api.youversion.com"},
		"url http example":    {"YOUVERSION_BASE_URL", "http://example.com"},
		"url http public ip":  {"YOUVERSION_BASE_URL", "http://10.0.0.1:8081"},
		"url http public ip6": {"YOUVERSION_BASE_URL", "http://[2001:db8::1]:8081"},
		"url http zone fe80":  {"YOUVERSION_BASE_URL", "http://[fe80::1%25eth0]:8081"},
		"url http zone 2001":  {"YOUVERSION_BASE_URL", "http://[2001:db8::1%25x]"},
		"url http zone ::1":   {"YOUVERSION_BASE_URL", "http://[::1%25lo]:8081"},
		"url http U+3002":     {"YOUVERSION_BASE_URL", "http://example\u3002com"},
		"url http %E3%80%82":  {"YOUVERSION_BASE_URL", "http://example%E3%80%82com"},
		"url http decimal":    {"YOUVERSION_BASE_URL", "http://134744072"},
		"url http hex":        {"YOUVERSION_BASE_URL", "http://0x08080808"},
		"url path":            {"YOUVERSION_BASE_URL", "https://api.youversion.com/v1"},
		"url query":           {"YOUVERSION_BASE_URL", "https://api.youversion.com?x=1"},
		"url fragment":        {"YOUVERSION_BASE_URL", "https://api.youversion.com#x"},
		"url credentials":     {"YOUVERSION_BASE_URL", "https://u:p@api.youversion.com"},
		"url ftp":             {"YOUVERSION_BASE_URL", "ftp://x"},
		"url no scheme":       {"YOUVERSION_BASE_URL", "api.youversion.com"},
		"url no host":         {"YOUVERSION_BASE_URL", "https://"},
		"id 129":              {"YOUVERSION_BIBLE_ID", "129"},
		"id 0":                {"YOUVERSION_BIBLE_ID", "0"},
		"id -1":               {"YOUVERSION_BIBLE_ID", "-1"},
		"id abc":              {"YOUVERSION_BIBLE_ID", "abc"},
		"id 12.8":             {"YOUVERSION_BIBLE_ID", "12.8"},
		"timeout 0":           {"YOUVERSION_TIMEOUT", "0"},
		"timeout -1s":         {"YOUVERSION_TIMEOUT", "-1s"},
		"timeout abc":         {"YOUVERSION_TIMEOUT", "abc"},
		"key inner space":     {"YOUVERSION_APP_KEY", "canario-clave 0123456789"},
		"key tab":             {"YOUVERSION_APP_KEY", "canario-clave\t0123456789"},
		"key double quote":    {"YOUVERSION_APP_KEY", `"canario-clave-0123456789"`},
		"key single quote":    {"YOUVERSION_APP_KEY", "'canario-clave-0123456789'"},
		"key non-ascii":       {"YOUVERSION_APP_KEY", "canario-clave-0123456789é"},
	}
	for name, kv := range invalid {
		for _, fallback := range []string{"", "false"} {
			_, err := LoadFrom(envOf(map[string]string{kv[0]: kv[1], "FALLBACK_ENABLED": fallback}))
			if err == nil || !strings.Contains(err.Error(), kv[0]) {
				t.Errorf("%s (FALLBACK_ENABLED=%q): err = %v; want an error naming %s", name, fallback, err, kv[0])
				continue
			}
			if kv[0] == "YOUVERSION_APP_KEY" && (strings.Contains(err.Error(), "canario") || strings.Contains(err.Error(), "0123456789")) {
				t.Errorf("%s: the error shows the key: %v", name, err)
			}
			if kv[0] == "YOUVERSION_BASE_URL" && strings.Contains(err.Error(), "u:p") {
				t.Errorf("%s: the error shows the credentials: %v", name, err)
			}
		}
	}
}

// U-CFG-7: YouVersion is active only with FALLBACK_ENABLED, YOUVERSION_ENABLED
// and a key; otherwise the reason, with "fallback disabled" before "disabled"
// and "disabled" before "no key".
func TestYouVersionActivation(t *testing.T) {
	t.Parallel()
	for _, fallback := range []bool{true, false} {
		for _, enabled := range []bool{true, false} {
			for _, key := range []string{canary, ""} {
				env := map[string]string{
					"FALLBACK_ENABLED":   fmt.Sprint(fallback),
					"YOUVERSION_ENABLED": fmt.Sprint(enabled),
					"YOUVERSION_APP_KEY": key,
				}
				cfg, err := LoadFrom(envOf(env))
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				want := ""
				switch {
				case !fallback:
					want = "fallback disabled"
				case !enabled:
					want = "disabled"
				case key == "":
					want = "no key"
				}
				name := fmt.Sprintf("fallback=%v enabled=%v key=%v", fallback, enabled, key != "")
				if got := cfg.YouVersionOffReason(); got != want {
					t.Errorf("%s: YouVersionOffReason = %q, want %q", name, got, want)
				}
				if got := cfg.YouVersionActive(); got != (want == "") {
					t.Errorf("%s: YouVersionActive = %v", name, got)
				}
			}
		}
	}
}

// U-CFG-8: printing, encoding or logging a Config never shows the key.
func TestConfigHidesKey(t *testing.T) {
	t.Parallel()
	cfg, err := LoadFrom(envOf(map[string]string{"YOUVERSION_APP_KEY": canary}))
	if err != nil || cfg.YouVersionAppKey.Value() != canary {
		t.Fatalf("unexpected: %v", err)
	}
	var outs []string
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		outs = append(outs, fmt.Sprintf(verb, cfg), fmt.Sprintf(verb, &cfg))
	}
	j, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	outs = append(outs, string(j))
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("config", "cfg", cfg)
	outs = append(outs, buf.String())
	for i, out := range outs {
		if strings.Contains(out, canary) {
			t.Errorf("output %d shows the key: %s", i, out)
		}
		if !strings.Contains(out, "[REDACTED]") {
			t.Errorf("output %d has no [REDACTED]: %s", i, out)
		}
	}
}
