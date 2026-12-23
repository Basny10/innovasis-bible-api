package provider

import (
	"errors"
	"strings"
	"testing"
)

// U-PRV-1: PlainText, rules L5–L7 shared by bolls.life and API Biblia en
// español (docs/topics/plan.md §10.5, D26 and D35).
func TestPlainText(t *testing.T) {
	t.Parallel()
	valid := map[string]string{
		"Texto A,  texto B\n":     "Texto A, texto B",
		" \tTexto\u00a0A \u2003B": "Texto A B",
		"Texto A & B":             "Texto A & B",
		"Texto A &, B":            "Texto A &, B",
		"Texto A &1 B":            "Texto A &1 B", // & before a digit is not a reference
	}
	for raw, want := range valid {
		if got, err := PlainText(raw); err != nil || got != want {
			t.Errorf("PlainText(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	invalid := map[string]error{
		"":                 ErrEmptyText,
		" \n\t ":           ErrEmptyText,
		"Texto <b>A</b>":   ErrLeftoverMarkup,
		"Texto A<br>":      ErrLeftoverMarkup,
		"Texto A >":        ErrLeftoverMarkup,
		"Texto &amp; B":    ErrLeftoverMarkup, // nothing is decoded
		"Texto &#60; B":    ErrLeftoverMarkup,
		"Texto A&B":        ErrLeftoverMarkup, // false positive the plan accepts (§11.7)
		"Texto &lt B":      ErrLeftoverMarkup,
		"Texto &#x3c B":    ErrLeftoverMarkup,
		"Texto &foo; B":    ErrLeftoverMarkup,
		"Texto A < una B ": ErrLeftoverMarkup,
	}
	for raw, want := range invalid {
		got, err := PlainText(raw)
		if !errors.Is(err, want) || got != "" {
			t.Errorf("PlainText(%q) = %q, %v; want %v", raw, got, err, want)
			continue
		}
		if strings.Contains(err.Error(), "Texto") {
			t.Errorf("PlainText(%q): the error quotes the text: %v", raw, err)
		}
	}
}
