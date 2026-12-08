package favorites

import (
	"encoding/json"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
)

// U-F-1
func TestKey(t *testing.T) {
	t.Parallel()
	topic := Favorite{Type: TypeTopic, TopicID: "baptism", Name: "Bautismo"}
	if got := topic.Key(); got != "topic:baptism" {
		t.Errorf("topic key = %q", got)
	}
	rv := Favorite{Type: TypeVerse, Book: "Juan", Chapter: 15, Verse: 16, Text: "a", Version: bible.RV1960}
	if got := rv.Key(); got != "verse:Juan:15:16:rv1960" {
		t.Errorf("verse key = %q", got)
	}
	nvi := rv
	nvi.Version = bible.NVI
	if nvi.Key() == rv.Key() {
		t.Error("same reference in another version must have a different key")
	}
	otherText := rv
	otherText.Text = "b"
	if otherText.Key() != rv.Key() {
		t.Error("text must not be part of the key")
	}
	in := CreateInput{Type: TypeVerse, Book: "Juan", Chapter: 15, Verse: 16, Text: "x", Version: bible.RV1960}
	if in.Key() != rv.Key() {
		t.Errorf("input key = %q", in.Key())
	}
}

func TestFavoriteJSONOmitsOtherTypeFields(t *testing.T) {
	t.Parallel()
	created := time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)
	b, err := json.Marshal(Favorite{ID: "x", Type: TypeTopic, CreatedAt: created, TopicID: "baptism", Name: "Bautismo"})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"x","type":"topic","createdAt":"2026-12-07T18:00:00Z","topicId":"baptism","name":"Bautismo"}`
	if string(b) != want {
		t.Errorf("got %s", b)
	}
	b, _ = json.Marshal(Favorite{ID: "y", Type: TypeVerse, CreatedAt: created, Book: "Juan", Chapter: 15, Verse: 16, Text: "t", Version: bible.NVI})
	want = `{"id":"y","type":"verse","createdAt":"2026-12-07T18:00:00Z","book":"Juan","chapter":15,"verse":16,"text":"t","version":"nvi"}`
	if string(b) != want {
		t.Errorf("got %s", b)
	}
}
