package bolls

import (
	"errors"
	"strings"
	"testing"
)

// syntheticNotice reproduces the shape of the notice that bolls.life serves
// instead of every NVI verse (docs/topics/plan.md §10.2, finding 6), with
// placeholder text only.
const syntheticNotice = "Aviso, párrafo 1.<br><br>Aviso, párrafo 2.<br><br>• Viñeta con <a href=\"https://example.invalid/\">enlace</a><br>• Viñeta"

// U-BOL-3: the examples of docs/topics/plan.md §10.5 (placeholder text).
func TestCleanText(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"Texto A,  texto B;  texto C.":                              "Texto A, texto B; texto C.", // P1: two spaces
		"Texto A,<br> texto B;<br>texto C?":                         "Texto A, texto B; texto C?", // P2: <br> with and without a space after
		"Texto A<BR/>texto B</br> texto C":                          "Texto A texto B texto C",
		"Texto <i>A</i>  B":                                         "Texto A B",
		"Texto A &amp; B&nbsp; C\n":                                 "Texto A & B C",
		"Texto A<BR>texto B":                                        "Texto A texto B",
		"Texto A<br />texto B":                                      "Texto A texto B",
		"Texto <I>A</I> B":                                          "Texto A B",
		"¿Texto A?  ¡Texto B!":                                      "¿Texto A? ¡Texto B!", // signs are kept
		"[RV1960] Juan 15:16 —  texto de prueba,<br>respaldo bolls": "[RV1960] Juan 15:16 — texto de prueba, respaldo bolls",
		" \tTexto\u00a0A \u2003 B ":                                 "Texto A B",
	}
	for raw, want := range cases {
		got, err := cleanText(raw)
		if err != nil || got != want {
			t.Errorf("cleanText(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
}

// U-BOL-4 (rule L3) and the empty case (rule L6).
func TestCleanTextRejects(t *testing.T) {
	t.Parallel()
	tags := map[string]string{
		syntheticNotice:                    "a",
		"Texto A<sup>1</sup> texto B":      "sup",
		"Texto <S>123</S> B":               "S",
		"Texto <span class=\"x\">A</span>": "span",
		"<p>Texto A":                       "p",
		"Texto A</p>":                      "p",
		"Texto A<br  />B":                  "br", // only the four documented forms are line breaks
		"Texto A <b>B</b>":                 "b",
		"Texto A < una frase > B":          "?", // never logs what is between the brackets
		"Texto A<>B":                       "?",
	}
	for raw, want := range tags {
		_, err := cleanText(raw)
		var te *tagError
		if !errors.As(err, &te) || te.Tag != want {
			t.Errorf("cleanText(%q): err = %v, want tag %q", raw, err, want)
		}
	}
	for _, raw := range []string{"", "   ", " <br> <i></i> ", "&nbsp;", "\n\t"} {
		if _, err := cleanText(raw); !errors.Is(err, errEmptyText) {
			t.Errorf("cleanText(%q): err = %v, want empty text", raw, err)
		}
	}
}

// U-BOL-11 (rule L7, T-08 and T-11): nothing shaped like markup survives the
// cleaning, whatever produced it, and no error message quotes the text.
func TestCleanTextLeftoverMarkup(t *testing.T) {
	t.Parallel()
	invalid := []string{
		"Texto A<br",                   // unclosed tag
		"<br",                          // only an unclosed tag
		"Texto A<",                     // stray <
		"Texto A >",                    // stray >
		"Texto A < B",                  // < in the middle of the text
		"Texto A > B",                  // > in the middle of the text
		"Texto A &lt;script&gt; B",     // L4 decodes it into a tag
		"Texto &lt;i&gt;A&lt;/i&gt;",   // used to give "Texto <i>A</i>"
		"Texto A &#60;br&#62; B",       // numeric entities
		"Texto A &lt B",                // legacy entity without ";", decoded by L4
		"Texto A &amp;lt;br&amp;gt; B", // doubly encoded: one decoding leaves &lt;
		"Texto A &foo; B",              // unknown entity, left as is by L4
		"Texto A &amp;lt B",            // T-11: doubly encoded without ";" leaves &lt
		"Texto A &amp;#60 B",           // T-11: leaves &#60
		"Texto A &amp;#x3c B",          // T-11: leaves &#x3c
		"Texto A &amp;gt B",            // T-11: leaves &gt
		"Texto A &foo B",               // T-11: unknown, without ";"
		"Texto A&B",                    // T-11: & before a letter, a false positive the plan accepts (§11.7)
	}
	for _, raw := range invalid {
		got, err := cleanText(raw)
		if !errors.Is(err, errLeftoverMarkup) {
			t.Errorf("cleanText(%q) = %q, %v; want the leftover markup error", raw, got, err)
			continue
		}
		if strings.Contains(err.Error(), "Texto") {
			t.Errorf("cleanText(%q): the error quotes the text: %v", raw, err)
		}
	}
	valid := map[string]string{
		"Texto A & B":     "Texto A & B",
		"Texto A &amp; B": "Texto A & B",
		"Texto A &, B":    "Texto A &, B", // T-11: & before a sign is not a reference
	}
	for raw, want := range valid {
		if got, err := cleanText(raw); err != nil || got != want {
			t.Errorf("cleanText(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
}
