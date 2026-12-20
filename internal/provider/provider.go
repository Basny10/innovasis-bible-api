// Package provider holds what the verse providers (Bible API, bolls.life,
// YouVersion and API Biblia en español) and the topics service share: the
// provider names, the verse type and the classified provider error
// (docs/topics/plan.md §10.4.2), the reference type of a batch request
// (§11.3.4) and the plain-text rules L5–L7 (PlainText, D26). It depends only on
// package bible, which imports no other package of the module, so no import
// cycle can go through it.
package provider

import (
	"fmt"
	"time"

	"innovasis-bible-api/internal/bible"
)

// Provider names, as reported in the "provider" field of
// GET /api/v1/topics/{id}/verses and in details.fallback.provider.
const (
	NameBibleAPI     = "bible-api"
	NameBolls        = "bolls.life"
	NameYouVersion   = "youversion"
	NameSpanishBible = "spanish-bible-api"
)

// Ref is one reference of a topic: verses From..To (inclusive) of Book
// Chapter. A batch request (bolls.life) carries one per reference, in order.
type Ref struct {
	Book              bible.Book
	Chapter, From, To int
}

// Verse is one verse returned by a provider, with clean text.
type Verse struct {
	Number int
	Text   string
}

// Kind classifies provider failures. It is the details.reason of a 502 and
// the details.fallback.reason of a failed fallback (docs/contract.md §5).
type Kind string

// Failure kinds.
const (
	KindUpstreamStatus Kind = "upstream_status"
	KindInvalidPayload Kind = "invalid_payload"
	KindNetwork        Kind = "network"
	KindTimeout        Kind = "timeout"
)

// Error is returned by a provider client for every provider failure. It never
// carries verse text: Ref names the request and Err the cause.
type Error struct {
	Provider       string // one of the Name constants
	Kind           Kind
	UpstreamStatus int
	Ref            string
	Err            error
	// RetryAfter (> 0) is how long the provider asked to wait: only on a 429
	// of YouVersion or API Biblia en español with a valid Retry-After, or while
	// the pause it opened lasts, with the time left (docs/topics/plan.md D24
	// and D38).
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	msg := fmt.Sprintf("%s %s (%s)", e.Provider, e.Kind, e.Ref)
	if e.UpstreamStatus != 0 {
		msg += fmt.Sprintf(": upstream status %d", e.UpstreamStatus)
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *Error) Unwrap() error { return e.Err }
