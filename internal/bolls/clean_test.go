package bolls

import (
	"errors"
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
		"Texto &lt;i&gt;A&lt;/i&gt;":                                "Texto <i>A</i>",      // L4 runs after L2–L3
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
