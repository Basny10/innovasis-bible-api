// Package favorites implements slice 2: favorite topics and verses kept in a
// single local JSON file (docs/favorites/plan.md). It deliberately does not
// import the provider client: favorites never call Bible API.
package favorites

import (
	"strconv"
	"time"

	"innovasis-bible-api/internal/bible"
)

// Type discriminates the two kinds of favorite.
type Type string

// Favorite types.
const (
	TypeTopic Type = "topic"
	TypeVerse Type = "verse"
)

// Favorite is serialized as-is to clients and to the file. Fields of the
// other type are omitted.
type Favorite struct {
	ID        string        `json:"id"`
	Type      Type          `json:"type"`
	CreatedAt time.Time     `json:"createdAt"`
	TopicID   string        `json:"topicId,omitempty"`
	Name      string        `json:"name,omitempty"`
	Book      string        `json:"book,omitempty"`
	Chapter   int           `json:"chapter,omitempty"`
	Verse     int           `json:"verse,omitempty"`
	Text      string        `json:"text,omitempty"`
	Version   bible.Version `json:"version,omitempty"`
}

// Key is the natural key used to detect duplicates:
// "topic:{topicId}" or "verse:{book}:{chapter}:{verse}:{version}".
// The text is not part of the key.
func (f Favorite) Key() string {
	if f.Type == TypeTopic {
		return "topic:" + f.TopicID
	}
	return "verse:" + f.Book + ":" + strconv.Itoa(f.Chapter) + ":" + strconv.Itoa(f.Verse) + ":" + string(f.Version)
}

// CreateInput is a validated creation request. Book is the canonical name,
// Text is trimmed and Name (topic) is filled from the catalog by the handler.
type CreateInput struct {
	Type    Type
	TopicID string
	Name    string
	Book    string
	Chapter int
	Verse   int
	Text    string
	Version bible.Version
}

// favorite builds the record to store (without ID and CreatedAt).
func (in CreateInput) favorite() Favorite {
	if in.Type == TypeTopic {
		return Favorite{Type: TypeTopic, TopicID: in.TopicID, Name: in.Name}
	}
	return Favorite{Type: TypeVerse, Book: in.Book, Chapter: in.Chapter, Verse: in.Verse, Text: in.Text, Version: in.Version}
}

// Key returns the natural key the input would have once stored.
func (in CreateInput) Key() string { return in.favorite().Key() }
