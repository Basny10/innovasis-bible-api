// Package bible_test and not bible: provider imports bible.
package bible_test

import (
	"strings"
	"testing"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// U-BIB-7: the NVI credit of decision D36 (docs/topics/plan.md §14.3): the
// exact line of docs/contract.md §2.3, without a year or any other digit, and
// plain text like any attribution; rv1960 has none.
func TestVersionCredit(t *testing.T) {
	t.Parallel()
	const want = "Texto bíblico tomado de la Santa Biblia, Nueva Versión Internacional (NVI). © Biblica, Inc."
	got := bible.NVI.Credit()
	if got != want {
		t.Errorf("NVI.Credit() = %q, want %q", got, want)
	}
	if strings.ContainsAny(got, "0123456789") {
		t.Errorf("the credit has a digit: %q", got)
	}
	if clean, err := provider.PlainText(got); err != nil || clean != got {
		t.Errorf("PlainText changes the credit: %q, %v", clean, err)
	}
	if got := bible.RV1960.Credit(); got != "" {
		t.Errorf("RV1960.Credit() = %q, want none", got)
	}
}
