package bible

import (
	"strings"
	"testing"
)

// U-BIB-1
func TestRegistry(t *testing.T) {
	t.Parallel()
	all := Books()
	if len(all) != 66 {
		t.Fatalf("expected 66 books, got %d", len(all))
	}
	slugs, names := map[string]bool{}, map[string]bool{}
	for _, b := range all {
		if b.Chapters <= 0 {
			t.Errorf("%s has %d chapters", b.Slug, b.Chapters)
		}
		if slugs[b.Slug] || names[b.Name] {
			t.Errorf("duplicate slug or name: %+v", b)
		}
		slugs[b.Slug], names[b.Name] = true, true
	}
	if b, ok := BookBySlug("1-corintios"); !ok || b.Name != "1 Corintios" || b.Chapters != 16 {
		t.Errorf("1-corintios = %+v, %v", b, ok)
	}
	if b, ok := BookBySlug("juan"); !ok || b.Chapters != 21 {
		t.Errorf("juan = %+v, %v", b, ok)
	}
	if b, ok := BookBySlug("JUAN"); !ok || b.Name != "Juan" {
		t.Errorf("BookBySlug must be case-insensitive: %+v, %v", b, ok)
	}
	if _, ok := BookBySlug("Juan 3"); ok {
		t.Error("unexpected match")
	}
	// Books returns a copy.
	all[0].Name = "mutated"
	if Books()[0].Name != "Génesis" {
		t.Error("Books must return a copy")
	}
}

// U-BIB-2
func TestParseVersion(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"rv1960", "nvi"} {
		if v, ok := ParseVersion(s); !ok || string(v) != s {
			t.Errorf("ParseVersion(%q) = %q, %v", s, v, ok)
		}
	}
	for _, s := range []string{"", "NVI", "kjv", "rv1960 ", " nvi", "RV1960"} {
		if _, ok := ParseVersion(s); ok {
			t.Errorf("ParseVersion(%q) should fail", s)
		}
	}
	if got := VersionStrings(); len(got) != 2 || got[0] != "rv1960" || got[1] != "nvi" {
		t.Errorf("VersionStrings = %v", got)
	}
}

// U-BIB-4: Number is the canonical book number (column # of plan §4.1, the
// bookid of bolls.life).
func TestBookNumbers(t *testing.T) {
	t.Parallel()
	for i, b := range Books() {
		if b.Number != i+1 {
			t.Errorf("%s: Number = %d, want %d", b.Slug, b.Number, i+1)
		}
		if got, ok := BookByNumber(b.Number); !ok || got != b {
			t.Errorf("BookByNumber(%d) = %+v, %v; want %+v", b.Number, got, ok, b)
		}
	}
	// The 15 books of the catalog and both ends.
	want := map[string]int{
		"genesis": 1, "deuteronomio": 5, "salmos": 19, "eclesiastes": 21,
		"mateo": 40, "lucas": 42, "juan": 43, "hechos": 44, "romanos": 45,
		"1-corintios": 46, "efesios": 49, "colosenses": 51, "2-tesalonicenses": 53,
		"1-timoteo": 54, "1-pedro": 60, "apocalipsis": 66,
	}
	for slug, n := range want {
		if b, ok := BookBySlug(slug); !ok || b.Number != n {
			t.Errorf("%s: Number = %d (found %v), want %d", slug, b.Number, ok, n)
		}
	}
	for _, n := range []int{0, 67, -1} {
		if b, ok := BookByNumber(n); ok {
			t.Errorf("BookByNumber(%d) unexpectedly found %+v", n, b)
		}
	}
}

// U-BIB-3
func TestLookupBook(t *testing.T) {
	t.Parallel()
	found := map[string]string{
		"1 Corintios": "1 Corintios",
		"1 corintios": "1 Corintios",
		"1-CORINTIOS": "1 Corintios",
		"Génesis":     "Génesis",
		"genesis":     "Génesis",
		"GÉNESIS":     "Génesis",
		"juan":        "Juan",
		"Isaías":      "Isaías",
	}
	for in, want := range found {
		if b, ok := LookupBook(in); !ok || b.Name != want {
			t.Errorf("LookupBook(%q) = %+v, %v; want %s", in, b, ok, want)
		}
	}
	for _, in := range []string{"Genesís", "", "Hechizos", "1corintios", " Juan"} {
		if b, ok := LookupBook(in); ok {
			t.Errorf("LookupBook(%q) unexpectedly found %+v", in, b)
		}
	}
}

// U-BIB-5: USFM codes (docs/topics/plan.md §12.2), the book part of a
// YouVersion passage id.
func TestBookUSFM(t *testing.T) {
	t.Parallel()
	want := strings.Fields(`GEN EXO LEV NUM DEU JOS JDG RUT 1SA 2SA 1KI 2KI 1CH 2CH EZR NEH EST
		JOB PSA PRO ECC SNG ISA JER LAM EZK DAN HOS JOL AMO OBA JON MIC NAM HAB ZEP HAG ZEC MAL
		MAT MRK LUK JHN ACT ROM 1CO 2CO GAL EPH PHP COL 1TH 2TH 1TI 2TI TIT PHM HEB JAS 1PE 2PE
		1JN 2JN 3JN JUD REV`)
	all := Books()
	if len(want) != 66 || len(all) != 66 {
		t.Fatalf("%d codes in the plan's list, %d books", len(want), len(all))
	}
	seen := map[string]bool{}
	for i, b := range all {
		if b.USFM != want[i] {
			t.Errorf("%s: USFM = %q, want %q", b.Slug, b.USFM, want[i])
		}
		if len(b.USFM) != 3 || seen[b.USFM] {
			t.Errorf("%s: USFM %q is not a distinct 3-character code", b.Slug, b.USFM)
		}
		seen[b.USFM] = true
		if got, ok := BookByUSFM(b.USFM); !ok || got != b {
			t.Errorf("BookByUSFM(%q) = %+v, %v; want %+v", b.USFM, got, ok, b)
		}
	}
	// The 15 books of the catalog.
	catalog := map[string]string{
		"genesis": "GEN", "deuteronomio": "DEU", "salmos": "PSA", "eclesiastes": "ECC",
		"mateo": "MAT", "lucas": "LUK", "juan": "JHN", "hechos": "ACT", "romanos": "ROM",
		"1-corintios": "1CO", "efesios": "EPH", "colosenses": "COL", "2-tesalonicenses": "2TH",
		"1-timoteo": "1TI", "1-pedro": "1PE",
	}
	for slug, code := range catalog {
		if b, ok := BookBySlug(slug); !ok || b.USFM != code {
			t.Errorf("%s: USFM = %q (found %v), want %q", slug, b.USFM, ok, code)
		}
	}
	for _, code := range []string{"jhn", "XXX", "", "JHN "} {
		if b, ok := BookByUSFM(code); ok {
			t.Errorf("BookByUSFM(%q) unexpectedly found %+v", code, b)
		}
	}
}

// U-BIB-6: OSIS codes (docs/topics/plan.md §14.2), the book part of an API
// Biblia en español id.
func TestBookOSIS(t *testing.T) {
	t.Parallel()
	want := strings.Fields(`Gen Exod Lev Num Deut Josh Judg Ruth 1Sam 2Sam 1Kgs 2Kgs 1Chr 2Chr Ezra Neh
		Esth Job Ps Prov Eccl Song Isa Jer Lam Ezek Dan Hos Joel Amos Obad Jonah Mic Nah Hab Zeph Hag
		Zech Mal Matt Mark Luke John Acts Rom 1Cor 2Cor Gal Eph Phil Col 1Thess 2Thess 1Tim 2Tim Titus
		Phlm Heb Jas 1Pet 2Pet 1John 2John 3John Jude Rev`)
	all := Books()
	if len(want) != 66 || len(all) != 66 {
		t.Fatalf("%d codes in the plan's list, %d books", len(want), len(all))
	}
	seen := map[string]bool{}
	for i, b := range all {
		if b.OSIS != want[i] {
			t.Errorf("%s: OSIS = %q, want %q", b.Slug, b.OSIS, want[i])
		}
		if seen[b.OSIS] {
			t.Errorf("%s: OSIS %q is repeated", b.Slug, b.OSIS)
		}
		seen[b.OSIS] = true
		if got, ok := BookByOSIS(b.OSIS); !ok || got != b {
			t.Errorf("BookByOSIS(%q) = %+v, %v; want %+v", b.OSIS, got, ok, b)
		}
	}
	// The 15 books of the catalog.
	catalog := map[string]string{
		"genesis": "Gen", "deuteronomio": "Deut", "salmos": "Ps", "eclesiastes": "Eccl",
		"mateo": "Matt", "lucas": "Luke", "juan": "John", "hechos": "Acts", "romanos": "Rom",
		"1-corintios": "1Cor", "efesios": "Eph", "colosenses": "Col", "2-tesalonicenses": "2Thess",
		"1-timoteo": "1Tim", "1-pedro": "1Pet",
	}
	for slug, code := range catalog {
		if b, ok := BookBySlug(slug); !ok || b.OSIS != code {
			t.Errorf("%s: OSIS = %q (found %v), want %q", slug, b.OSIS, ok, code)
		}
	}
	for _, code := range []string{"john", "JHN", "", "John "} {
		if b, ok := BookByOSIS(code); ok {
			t.Errorf("BookByOSIS(%q) unexpectedly found %+v", code, b)
		}
	}
}
