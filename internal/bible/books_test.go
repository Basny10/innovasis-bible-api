package bible

import "testing"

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
