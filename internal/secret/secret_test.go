package secret

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

// canary is never a real key (docs/topics/plan.md §12.6).
const canary = "canario-clave-0123456789"

type exported struct {
	Name string
	Key  Secret
}

type unexported struct {
	Name string
	key  Secret
}

// U-SEC-1: the value never shows through fmt, slog or encoding/json, not even
// from an unexported field; Value is the only way to read it.
func TestSecretRedaction(t *testing.T) {
	t.Parallel()
	s := New(canary)
	values := map[string]any{
		"secret":            s,
		"pointer":           &s,
		"exported field":    exported{Name: "x", Key: s},
		"exported pointer":  &exported{Name: "x", Key: s},
		"unexported field":  unexported{Name: "x", key: s},
		"unexported struct": &unexported{Name: "x", key: s},
	}
	shows := map[string]bool{"secret": true, "pointer": true, "exported field": true, "exported pointer": true}
	for name, v := range values {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
			out := fmt.Sprintf(verb, v)
			if strings.Contains(out, canary) {
				t.Errorf("%s with %s shows the secret: %s", name, verb, out)
			}
			if shows[name] && !strings.Contains(out, Redacted) {
				t.Errorf("%s with %s = %s, want %s", name, verb, out, Redacted)
			}
		}
		if out := fmt.Sprint(v); strings.Contains(out, canary) {
			t.Errorf("%s with Sprint shows the secret: %s", name, out)
		}
		j, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("%s: json: %v", name, err)
		}
		if strings.Contains(string(j), canary) || (shows[name] && !strings.Contains(string(j), Redacted)) {
			t.Errorf("%s: json = %s", name, j)
		}
		for _, h := range []func(*bytes.Buffer) slog.Handler{
			func(b *bytes.Buffer) slog.Handler { return slog.NewTextHandler(b, nil) },
			func(b *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(b, nil) },
		} {
			var buf bytes.Buffer
			slog.New(h(&buf)).Info("config", "value", v, slog.Any("any", v))
			if strings.Contains(buf.String(), canary) || (shows[name] && !strings.Contains(buf.String(), Redacted)) {
				t.Errorf("%s: slog = %s", name, buf.String())
			}
		}
	}
	if txt, err := s.MarshalText(); err != nil || string(txt) != Redacted {
		t.Errorf("MarshalText = %q, %v", txt, err)
	}
	if s.String() != Redacted || s.GoString() != Redacted {
		t.Errorf("String = %q, GoString = %q", s.String(), s.GoString())
	}
}

// U-SEC-1: Value and IsZero.
func TestSecretValue(t *testing.T) {
	t.Parallel()
	if s := New(canary); s.Value() != canary || s.IsZero() {
		t.Errorf("New(canary): Value ok = %v, IsZero = %v", s.Value() == canary, s.IsZero())
	}
	var zero Secret
	for name, s := range map[string]Secret{"zero value": zero, `New("")`: New("")} {
		if !s.IsZero() || s.Value() != "" {
			t.Errorf("%s: IsZero = %v, Value = %q", name, s.IsZero(), s.Value())
		}
	}
}
