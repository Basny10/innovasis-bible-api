// Package spanishbible is the HTTP client for API Biblia en español, the nvi
// fallback that needs no account and no key (docs/contract.md §2.3,
// docs/topics/plan.md §14). It asks for each reference with one request, and
// it only accepts verses whose ids say that they are the requested ones of the
// NVI.
package spanishbible

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
	"innovasis-bible-api/internal/upstream"
)

const (
	// translationNVI is the API's code for the NVI, the only translation that
	// Passage asks for.
	translationNVI = "NVI"
	// maxInFlight caps the requests in flight in the whole process (D38): the
	// API is one person's project and publishes no rate limit.
	maxInFlight = 4
	// maxBodyBytes caps how much of a 2xx body is read.
	maxBodyBytes = 1 << 20
	// maxDrainBytes caps how much of an error body is drained (and discarded).
	maxDrainBytes = 64 << 10
	userAgent     = "innovasis-bible-api"
)

// ErrUnsupportedVersion is returned by Passage, without any request, for a
// version other than nvi. The API also has RVR1960, but bolls.life is the only
// fallback of rv1960 (D42). The topics service never calls Passage that way,
// because it checks Supports first.
var ErrUnsupportedVersion = errors.New("spanishbible: version not served")

// Fixed causes of a failure. They never quote the body nor the text of a verse.
var (
	errRange       = errors.New("spanishbible: invalid verse range")
	errPaused      = errors.New("paused by an earlier 429 with Retry-After")
	errShape       = errors.New("not a JSON array of verses of the expected shape")
	errCount       = errors.New("not one element per verse of the range sent")
	errMissing     = errors.New("id, chapterNumber, verseNumber or cleanText is missing")
	errVerseRange  = errors.New("a verse number is outside the requested range")
	errRepeated    = errors.New("repeated verse number")
	errChapter     = errors.New("chapterNumber is not the requested chapter")
	errID          = errors.New("the id is not the one of the requested verse and translation")
	errOtherNumber = errors.New("a number other than the verse's own comes before the text")
	errSameText    = errors.New("another verse of the answer has the same text")
)

// Client talks to API Biblia en español. The deadline comes from the caller's
// context: its http.Client has no Timeout. It is safe for concurrent use.
type Client struct {
	baseURL string
	http    *http.Client
	// turns holds one element per request in flight: at most maxInFlight.
	turns chan struct{}
	// now is the clock of the pause and the cache; the tests of the package
	// replace it.
	now func() time.Time
	// cache holds the validated verses of each URL for as long as its
	// Cache-Control allows (D37), and pause, the Retry-After of a 429 (D38).
	cache *upstream.Cache[[]provider.Verse]
	pause upstream.Pause
}

// NewClient builds a client for baseURL, which may have a path
// (config.SpanishBibleBaseURL has /dev). Redirects are never followed: a 3xx
// is reported as upstream_status.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		turns: make(chan struct{}, maxInFlight),
		now:   time.Now,
		cache: upstream.NewCache[[]provider.Verse](),
	}
}

// Supports reports whether this client serves version v: only nvi (D42).
func (c *Client) Supports(v bible.Version) bool { return v == bible.NVI }

// Passage fetches verses from..to (inclusive) of book chapter of the NVI, with
// one request, GET {base}/api/books/spa-NVI:{OSIS}/verses/{chapter}:{from}-{to}?version=NVI
// (D34), and returns exactly those, in order and clean (D35). There are no
// retries.
//
// A single verse goes out with a neighbour (T-15, D43): the one before, which
// always exists, or verse 2 for verse 1. Both are validated, and only the
// requested one is returned. A notice put in place of a withdrawn translation
// is the same text in every verse, and one verse alone would have nothing to
// be compared with; this way every answer checks itself, also when the other
// references of the topic come from a cache.
func (c *Client) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
	if !c.Supports(v) {
		return nil, ErrUnsupportedVersion
	}
	if from != to || from < 1 { // a range, or one that passage rejects
		return c.passage(ctx, translationNVI, book, chapter, from, to)
	}
	first := from - 1
	if from == 1 {
		first = 1
	}
	verses, err := c.passage(ctx, translationNVI, book, chapter, first, first+1)
	if err != nil {
		return nil, err
	}
	// passage returns exactly first..first+1, in order.
	return []provider.Verse{verses[from-first]}, nil
}

// passage does the request for a translation code of the API, and validates
// the ids against that same code. It is apart from Passage so that the live
// test LT-6 can compare the NVI with RVR1960 without going through the version.
//
// In this order (docs/topics/plan.md §14.4.5): a fresh cache entry is served
// without any request; the call waits for one of the turns, within its
// deadline; the cache is checked again, because another call may have filled it
// meanwhile; a pause opened by a 429 fails at once; otherwise the request goes
// out. The turn is given back at the end, also after a failure.
func (c *Client) passage(ctx context.Context, code string, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
	if chapter < 1 || from < 1 || to < from || book.OSIS == "" {
		return nil, errRange
	}
	// The end of the range always goes: for this API "15:16" means "from verse
	// 16 to the end of the chapter".
	bookID := "spa-" + code + ":" + book.OSIS
	verses := fmt.Sprintf("%d:%d-%d", chapter, from, to)
	url := c.baseURL + "/api/books/" + bookID + "/verses/" + verses + "?version=" + code
	ref := bookID + " " + verses

	if out, ok := c.cached(url); ok {
		return out, nil
	}
	select {
	case c.turns <- struct{}{}:
		defer func() { <-c.turns }()
	case <-ctx.Done():
		return nil, fail(failureKind(ctx, ctx.Err()), 0, ref, fmt.Errorf("waiting for a turn: %w", ctx.Err()))
	}
	if out, ok := c.cached(url); ok {
		return out, nil
	}
	if left := c.pause.Left(c.now()); left > 0 {
		perr := fail(provider.KindUpstreamStatus, http.StatusTooManyRequests, ref, errPaused)
		perr.RetryAfter = left
		return nil, perr
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fail(provider.KindNetwork, 0, ref, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fail(failureKind(ctx, err), 0, ref, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxDrainBytes))
		perr := fail(provider.KindUpstreamStatus, resp.StatusCode, ref, nil)
		if resp.StatusCode == http.StatusTooManyRequests {
			if d, ok := upstream.RetryAfter(resp.Header); ok {
				perr.RetryAfter = d
				c.pause.Extend(c.now(), d)
			}
		}
		return nil, perr
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, fail(failureKind(ctx, err), 0, ref, err)
	}
	out, err := decode(body, bookID, chapter, from, to)
	if err != nil {
		return nil, fail(provider.KindInvalidPayload, 0, ref, err)
	}
	if resp.StatusCode == http.StatusOK {
		if life, ok := upstream.Lifetime(resp.Header); ok {
			c.cache.Put(url, slices.Clone(out), c.now().Add(life))
		}
	}
	return out, nil
}

// cached returns a copy of the fresh entry of url, if there is one: the caller
// may change its list without changing the next hit.
func (c *Client) cached(url string) ([]provider.Verse, bool) {
	out, ok := c.cache.Get(url, c.now())
	return slices.Clone(out), ok
}

// fail builds a failure of this provider. ref names the request in errors and
// logs, with the range exactly as it was sent ("spa-NVI:1Cor 11:23-26",
// "spa-NVI:John 15:15-16" for John 15:16).
func fail(kind provider.Kind, status int, ref string, err error) *provider.Error {
	return &provider.Error{Provider: provider.NameSpanishBible, Kind: kind, UpstreamStatus: status, Ref: ref, Err: err}
}

// failureKind tells an expired deadline (timeout) from any other failure to get
// an answer, a cancelled request included (network).
func failureKind(ctx context.Context, err error) provider.Kind {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return provider.KindTimeout
	}
	return provider.KindNetwork
}

// rawVerse is one element of the answer. Pointers tell "absent" (or null) from
// "zero". Any other field is ignored, on purpose: reference uses the API's own
// book names, and text is not the verse but the titles around it, if any.
type rawVerse struct {
	ID            *string `json:"id"`
	ChapterNumber *int    `json:"chapterNumber"`
	VerseNumber   *int    `json:"verseNumber"`
	CleanText     *string `json:"cleanText"`
}

// decode validates the body of a 2xx for verses from..to of a chapter of bookID
// ("spa-NVI:John") and returns them in order. The answer must be an array with
// exactly one complete element per verse of the range sent (T-01), each one
// with the id and the numbers of that verse and a valid text (cleanText). Two
// verses with the same text are invalid too: it is what a withdrawn
// translation looks like, because bolls.life put the same notice in every
// verse of its NVI (D34).
func decode(body []byte, bookID string, chapter, from, to int) ([]provider.Verse, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 || body[0] != '[' { // null decodes into an empty list
		return nil, errShape
	}
	var raws []rawVerse
	if err := json.Unmarshal(body, &raws); err != nil {
		return nil, errShape
	}
	want := to - from + 1
	if len(raws) != want {
		return nil, fmt.Errorf("%w: got %d, want %d", errCount, len(raws), want)
	}

	out := make([]provider.Verse, 0, want)
	seen := make(map[int]bool, want)
	texts := make(map[string]bool, want)
	for _, r := range raws {
		if r.ID == nil || r.ChapterNumber == nil || r.VerseNumber == nil || r.CleanText == nil {
			return nil, errMissing
		}
		n := *r.VerseNumber
		switch {
		case n < from || n > to:
			return nil, errVerseRange
		case seen[n]:
			return nil, fmt.Errorf("verse %d: %w", n, errRepeated)
		case *r.ChapterNumber != chapter:
			return nil, fmt.Errorf("verse %d: %w", n, errChapter)
		case *r.ID != fmt.Sprintf("%s.%d.%d", bookID, chapter, n):
			return nil, fmt.Errorf("verse %d: %w", n, errID)
		}
		seen[n] = true
		text, err := cleanText(*r.CleanText, n)
		if err != nil {
			return nil, fmt.Errorf("verse %d: %w", n, err)
		}
		if texts[text] {
			return nil, fmt.Errorf("verse %d: %w", n, errSameText)
		}
		texts[text] = true
		out = append(out, provider.Verse{Number: n, Text: text})
	}
	// There are as many elements as verses in the range, and no number is
	// repeated or out of it, so the range is complete.
	slices.SortFunc(out, func(a, b provider.Verse) int { return a.Number - b.Number })
	return out, nil
}

// leadingDigits are all the digits that a text starts with: "161Texto" does not
// start with 16.
var leadingDigits = regexp.MustCompile(`^[0-9]+`)

// digitBeforeLetter matches a text with a digit, of any script, before its
// first letter, or with digits and no letter at all (D44).
var digitBeforeLetter = regexp.MustCompile(`^\P{L}*\p{N}`)

// cleanText returns the text of verse n (D35, D44), in three steps:
//
//  1. The ends are trimmed. The API sticks the number of the verse to the
//     start of cleanText ("16Texto"): if all the leading digits are that
//     number, they are removed. A text without a number is used as it is, so
//     that nothing breaks the day the API stops sending it.
//  2. No digit may be left before the first letter: "17Texto", "16 17Texto",
//     "[16] Texto" or "¹⁶Texto" may belong to another verse, or be two verses
//     joined (T-16). "16. Texto" and "16 y 17Texto" pass: a sign alone is not
//     another verse, and a digit after a letter may be part of the text.
//  3. The rest must be plain text (rules L5–L7, provider.PlainText): nothing
//     is decoded.
func cleanText(s string, n int) (string, error) {
	s = strings.TrimSpace(s)
	if digits := leadingDigits.FindString(s); digits == strconv.Itoa(n) {
		s = s[len(digits):]
	}
	if digitBeforeLetter.MatchString(s) {
		return "", errOtherNumber
	}
	return provider.PlainText(s)
}
