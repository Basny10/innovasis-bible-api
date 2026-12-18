// Package secret holds Secret, a string that never shows its value when it is
// printed, logged or encoded (docs/topics/plan.md D27). It keeps the
// operator's YouVersion App Key: the only way to read the value is Value().
package secret

import (
	"fmt"
	"log/slog"
)

// Redacted is what a Secret prints, logs and encodes instead of its value.
const Redacted = "[REDACTED]"

// Secret is a string that redacts itself. The value sits behind a pointer, so
// even fmt's reflection on a struct that keeps a Secret in an unexported field
// (which cannot call the methods below) only reaches an address, never the
// text. The zero value is the empty secret.
type Secret struct{ v *string }

// New wraps v. New("") is the zero value.
func New(v string) Secret {
	if v == "" {
		return Secret{}
	}
	return Secret{v: &v}
}

// Value returns the secret itself. It is the only way to read it.
func (s Secret) Value() string {
	if s.v == nil {
		return ""
	}
	return *s.v
}

// IsZero reports whether the secret is empty.
func (s Secret) IsZero() bool { return s.v == nil }

// Format prints Redacted with every fmt verb and flag.
func (s Secret) Format(f fmt.State, _ rune) { _, _ = f.Write([]byte(Redacted)) }

// String returns Redacted.
func (s Secret) String() string { return Redacted }

// GoString returns Redacted.
func (s Secret) GoString() string { return Redacted }

// LogValue makes slog log Redacted.
func (s Secret) LogValue() slog.Value { return slog.StringValue(Redacted) }

// MarshalJSON encodes Redacted as a JSON string.
func (s Secret) MarshalJSON() ([]byte, error) { return []byte(`"` + Redacted + `"`), nil }

// MarshalText returns Redacted.
func (s Secret) MarshalText() ([]byte, error) { return []byte(Redacted), nil }
