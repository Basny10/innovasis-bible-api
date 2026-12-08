package favorites

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/bible"
)

func apiErr(t *testing.T, err error) *apierr.Error {
	t.Helper()
	var e *apierr.Error
	if !errors.As(err, &e) {
		t.Fatalf("expected *apierr.Error, got %T %v", err, err)
	}
	return e
}

func fieldsOf(t *testing.T, err error) []apierr.FieldIssue {
	t.Helper()
	e := apiErr(t, err)
	if e.Code != apierr.CodeValidation || e.Status != 400 {
		t.Fatalf("code = %s status = %d", e.Code, e.Status)
	}
	return e.Details["fields"].([]apierr.FieldIssue)
}

const validVerse = `{"type":"verse","book":"Juan","chapter":3,"verse":16,"text":"[rv1960] Juan 3:16 — texto de prueba","version":"rv1960"}`

// U-F-2
func TestDecodeTopic(t *testing.T) {
	t.Parallel()
	in, err := DecodeCreate([]byte(`{"type":"topic","topicId":"baptism"}`))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, CreateInput{Type: TypeTopic, TopicID: "baptism"}) {
		t.Errorf("got %+v", in)
	}
	// a well-formed but unknown topic passes decoding (404 is decided by the handler)
	if _, err := DecodeCreate([]byte(`{"type":"topic","topicId":"love"}`)); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// U-F-3
func TestDecodeVerse(t *testing.T) {
	t.Parallel()
	in, err := DecodeCreate([]byte(`{"type":"verse","book":"juan","chapter":3,"verse":16,"text":"  hola  ","version":"nvi"}`))
	if err != nil {
		t.Fatal(err)
	}
	want := CreateInput{Type: TypeVerse, Book: "Juan", Chapter: 3, Verse: 16, Text: "hola", Version: bible.NVI}
	if !reflect.DeepEqual(in, want) {
		t.Errorf("got %+v", in)
	}
	in, err = DecodeCreate([]byte(`{"version":"rv1960","text":"x","verse":23,"chapter":11,"book":"1-CORINTIOS","type":"verse"}`))
	if err != nil {
		t.Fatal(err)
	}
	if in.Book != "1 Corintios" || in.Chapter != 11 || in.Verse != 23 || in.Version != bible.RV1960 {
		t.Errorf("got %+v", in)
	}
	if _, err := DecodeCreate([]byte(validVerse)); err != nil {
		t.Errorf("contract example rejected: %v", err)
	}
	// boundaries
	for _, body := range []string{
		`{"type":"verse","book":"Juan","chapter":21,"verse":176,"text":"x","version":"nvi"}`,
		`{"type":"verse","book":"Salmos","chapter":150,"verse":1,"text":"` + strings.Repeat("á", 2000) + `","version":"nvi"}`,
		`{"type":"topic","topicId":"a` + strings.Repeat("b", 63) + `"}`,
	} {
		if _, err := DecodeCreate([]byte(body)); err != nil {
			t.Errorf("boundary rejected %.80s: %v", body, err)
		}
	}
}

// U-F-4
func TestDecodeInvalidJSON(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"", "   ", "{", "[]", `"x"`, "null", "{} {}", "{}x", "42", `{"type":"topic",}`} {
		_, err := DecodeCreate([]byte(body))
		if e := apiErr(t, err); e.Code != apierr.CodeInvalidJSON || e.Status != 400 {
			t.Errorf("%q: got %s", body, e.Code)
		}
	}
}

// U-F-5
func TestDecodePayloadTooLarge(t *testing.T) {
	t.Parallel()
	body := `{"type":"topic","topicId":"baptism","x":"` + strings.Repeat("a", 65537) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/favorites", strings.NewReader(body[:65537]))
	_, err := DecodeCreateRequest(httptest.NewRecorder(), req)
	e := apiErr(t, err)
	if e.Status != 413 || e.Code != apierr.CodePayloadTooLarge || e.Details["maxBytes"] != int64(65536) {
		t.Errorf("got %+v", e)
	}
	// exactly at the limit is accepted by the size check (and then fails as unknown field)
	pad := 65536 - len(`{"type":"topic","topicId":"baptism","x":""}`)
	ok := `{"type":"topic","topicId":"baptism","x":"` + strings.Repeat("a", pad) + `"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/favorites", strings.NewReader(ok))
	_, err = DecodeCreateRequest(httptest.NewRecorder(), req)
	if e := apiErr(t, err); e.Code != apierr.CodeValidation {
		t.Errorf("64 KiB body: got %s", e.Code)
	}
}

// U-F-6
func TestDecodeUnknownType(t *testing.T) {
	t.Parallel()
	for _, body := range []string{
		`{}`,
		`{"topicId":"baptism"}`,
		`{"type":null,"topicId":"baptism"}`,
		`{"type":1}`,
		`{"type":"chapter"}`,
		`{"type":"Topic","topicId":"baptism"}`,
		`{"type":["topic"]}`,
	} {
		_, err := DecodeCreate([]byte(body))
		e := apiErr(t, err)
		if e.Code != apierr.CodeUnknownFavoriteType || e.Status != 400 {
			t.Errorf("%s: got %s", body, e.Code)
		}
		if !reflect.DeepEqual(e.Details["allowed"], []string{"topic", "verse"}) {
			t.Errorf("%s: allowed = %v", body, e.Details["allowed"])
		}
	}
}

// U-F-7
func TestDecodeTopicValidation(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		`{"type":"topic"}`:                              "topicId",
		`{"type":"topic","topicId":null}`:               "topicId",
		`{"type":"topic","topicId":""}`:                 "topicId",
		`{"type":"topic","topicId":"Bad Id"}`:           "topicId",
		`{"type":"topic","topicId":"Baptism"}`:          "topicId",
		`{"type":"topic","topicId":"1abc"}`:             "topicId",
		`{"type":"topic","topicId":7}`:                  "topicId",
		`{"type":"topic","topicId":"baptism","text":1}`: "text",
	}
	for body, field := range cases {
		fields := fieldsOf(t, decodeErr(body))
		if len(fields) != 1 || fields[0].Field != field || fields[0].Issue == "" {
			t.Errorf("%s: fields = %+v", body, fields)
		}
	}
	long := `{"type":"topic","topicId":"a` + strings.Repeat("b", 64) + `"}`
	if f := fieldsOf(t, decodeErr(long)); f[0].Field != "topicId" {
		t.Errorf("65-char topicId accepted")
	}
}

func decodeErr(body string) error {
	_, err := DecodeCreate([]byte(body))
	return err
}

// U-F-8
func TestDecodeVerseValidation(t *testing.T) {
	t.Parallel()
	base := map[string]string{
		"book": `"Juan"`, "chapter": `3`, "verse": `16`, "text": `"hola"`, "version": `"rv1960"`,
	}
	build := func(override map[string]string, drop string) string {
		parts := []string{`"type":"verse"`}
		for _, k := range []string{"book", "chapter", "verse", "text", "version"} {
			if k == drop {
				continue
			}
			v := base[k]
			if o, ok := override[k]; ok {
				v = o
			}
			parts = append(parts, `"`+k+`":`+v)
		}
		for k, v := range override {
			if _, known := base[k]; !known {
				parts = append(parts, `"`+k+`":`+v)
			}
		}
		return "{" + strings.Join(parts, ",") + "}"
	}

	// each required field missing or null
	for _, f := range []string{"book", "chapter", "verse", "text", "version"} {
		if got := fieldsOf(t, decodeErr(build(nil, f))); len(got) != 1 || got[0].Field != f {
			t.Errorf("missing %s: %+v", f, got)
		}
		if got := fieldsOf(t, decodeErr(build(map[string]string{f: "null"}, ""))); len(got) != 1 || got[0].Field != f {
			t.Errorf("null %s: %+v", f, got)
		}
	}

	cases := []struct {
		field, value string
	}{
		{"chapter", `"3"`},
		{"chapter", `3.5`},
		{"chapter", `3.0`},
		{"chapter", `1e1`},
		{"chapter", `0`},
		{"chapter", `-1`},
		{"chapter", `22`}, // Juan has 21 chapters
		{"chapter", `true`},
		{"verse", `0`},
		{"verse", `177`},
		{"verse", `"16"`},
		{"book", `"Hechizos"`},
		{"book", `""`},
		{"book", `"` + strings.Repeat("a", 41) + `"`},
		{"book", `3`},
		{"text", `"   "`},
		{"text", `""`},
		{"text", `"` + strings.Repeat("a", 2001) + `"`},
		{"text", `5`},
		{"version", `"kjv"`},
		{"version", `"NVI"`},
		{"version", `""`},
		{"version", `"nvi "`},
		{"study", `null`},
		{"id", `"abc"`},
		{"createdAt", `"2026-12-07T18:00:00Z"`},
		{"topicId", `"baptism"`},
	}
	for _, tc := range cases {
		body := build(map[string]string{tc.field: tc.value}, "")
		got := fieldsOf(t, decodeErr(body))
		if len(got) != 1 || got[0].Field != tc.field || got[0].Issue == "" {
			t.Errorf("%s=%s: fields = %+v", tc.field, tc.value, got)
		}
	}

	// unknown book: chapter is checked against the generic 1..150 range
	got := fieldsOf(t, decodeErr(build(map[string]string{"book": `"Hechizos"`, "chapter": `151`}, "")))
	if len(got) != 2 || got[0].Field != "book" || got[1].Field != "chapter" {
		t.Errorf("unknown book + chapter 151: %+v", got)
	}
	if got := decodeErr(build(map[string]string{"book": `"Hechizos"`, "chapter": `150`}, "")); len(fieldsOf(t, got)) != 1 {
		t.Errorf("chapter 150 with unknown book should only report the book")
	}
}

// U-F-9
func TestDecodeAccumulatesSortedIssues(t *testing.T) {
	t.Parallel()
	body := `{"version":"kjv","type":"verse","text":"  ","book":"Juan","chapter":99,"verse":16}`
	got := fieldsOf(t, decodeErr(body))
	if len(got) != 3 {
		t.Fatalf("fields = %+v", got)
	}
	if got[0].Field != "chapter" || got[1].Field != "text" || got[2].Field != "version" {
		t.Errorf("not sorted by field: %+v", got)
	}
	if got[0].Issue != "debe ser un entero entre 1 y 21 para Juan" {
		t.Errorf("chapter issue = %q", got[0].Issue)
	}
}

// U-F-24 (F-01): exactly one leading UTF-8 BOM is ignored; any other BOM
// placement and UTF-16 bodies stay INVALID_JSON.
func TestDecodeBOM(t *testing.T) {
	t.Parallel()
	const bom = "\xEF\xBB\xBF"
	const topic = `{"type":"topic","topicId":"baptism"}`

	plain, err := DecodeCreate([]byte(topic))
	if err != nil {
		t.Fatal(err)
	}
	withBOM, err := DecodeCreate([]byte(bom + topic))
	if err != nil {
		t.Fatalf("one leading BOM rejected: %v", err)
	}
	if !reflect.DeepEqual(withBOM, plain) {
		t.Errorf("BOM changed the result: %+v, want %+v", withBOM, plain)
	}
	if _, err := DecodeCreate([]byte(bom + validVerse)); err != nil {
		t.Errorf("verse with one BOM rejected: %v", err)
	}

	utf16Body := func(bigEndian bool) []byte {
		out := []byte{0xFF, 0xFE}
		if bigEndian {
			out = []byte{0xFE, 0xFF}
		}
		for _, u := range utf16.Encode([]rune(topic)) {
			if bigEndian {
				out = append(out, byte(u>>8), byte(u))
			} else {
				out = append(out, byte(u), byte(u>>8))
			}
		}
		return out
	}
	invalid := map[string][]byte{
		"two BOMs":             []byte(bom + bom + topic),
		"BOM only":             []byte(bom),
		"BOM after a space":    []byte(" " + bom + topic),
		"BOM after a newline":  []byte("\n" + bom + topic),
		"BOM after the object": []byte(topic + bom),
		"UTF-16 LE with BOM":   utf16Body(false),
		"UTF-16 BE with BOM":   utf16Body(true),
	}
	for name, body := range invalid {
		_, err := DecodeCreate(body)
		if e := apiErr(t, err); e.Code != apierr.CodeInvalidJSON || e.Status != 400 {
			t.Errorf("%s: got %s %d", name, e.Code, e.Status)
		}
	}

	// The BOM counts toward the 64 KiB limit: the size check (E2) runs on
	// the received bytes, before the BOM is dropped.
	sized := func(n int) string {
		head, tail := bom+`{"type":"topic",`, `"topicId":"baptism"}`
		return head + strings.Repeat(" ", n-len(head)-len(tail)) + tail
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/favorites", strings.NewReader(sized(65536)))
	if in, err := DecodeCreateRequest(httptest.NewRecorder(), req); err != nil || !reflect.DeepEqual(in, plain) {
		t.Errorf("65 536 bytes with BOM: %+v, %v", in, err)
	}
	req = httptest.NewRequest(http.MethodPost, "/api/v1/favorites", strings.NewReader(sized(65537)))
	_, err = DecodeCreateRequest(httptest.NewRecorder(), req)
	if e := apiErr(t, err); e.Status != 413 || e.Code != apierr.CodePayloadTooLarge {
		t.Errorf("65 537 bytes with BOM: got %+v", e)
	}
}
