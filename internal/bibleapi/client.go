// Package bibleapi is the HTTP client for Bible API (Atticus64/BibleApi),
// endpoint GET {base}/api/read/{version}/{book}/{chapter}/{verse|start-end}.
// See docs/topics/plan.md §4 and §5.3 for the upstream quirks handled here.
package bibleapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"innovasis-bible-api/internal/bible"
)

// maxBodyBytes caps how much of an upstream response is read.
const maxBodyBytes = 1 << 20

// Verse is one verse returned by the provider, with whitespace collapsed.
type Verse struct {
	Number int
	Text   string
}

// ErrorKind classifies provider failures (it is the details.reason of a 502).
type ErrorKind string

// Error kinds.
const (
	KindUpstreamStatus ErrorKind = "upstream_status"
	KindInvalidPayload ErrorKind = "invalid_payload"
	KindNetwork        ErrorKind = "network"
	KindTimeout        ErrorKind = "timeout"
)

// Error is returned by Passage for every provider failure.
type Error struct {
	Kind           ErrorKind
	UpstreamStatus int
	Ref            string
	Err            error
}

func (e *Error) Error() string {
	msg := fmt.Sprintf("bible api %s (%s)", e.Kind, e.Ref)
	if e.UpstreamStatus != 0 {
		msg += fmt.Sprintf(": upstream status %d", e.UpstreamStatus)
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

func (e *Error) Unwrap() error { return e.Err }

// Client talks to Bible API. The deadline comes from the caller's context;
// the http.Client should not set its own Timeout.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient builds a client; hc may be nil (a plain http.Client is used).
func NewClient(baseURL string, hc *http.Client) *Client {
	if hc == nil {
		hc = &http.Client{}
	}
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: hc}
}

type rawVerse struct {
	Verse  string `json:"verse"`
	Number int    `json:"number"`
}

// Passage fetches verses from..to (inclusive) of bookSlug chapter in version v.
// A single verse is requested as /{n} (upstream rejects "n-n" ranges).
func (c *Client) Passage(ctx context.Context, v bible.Version, bookSlug string, chapter, from, to int) ([]Verse, error) {
	seg := strconv.Itoa(from)
	if to != from {
		seg += "-" + strconv.Itoa(to)
	}
	ref := fmt.Sprintf("%s %s %d:%s", v, bookSlug, chapter, seg)
	fail := func(kind ErrorKind, status int, err error) error {
		return &Error{Kind: kind, UpstreamStatus: status, Ref: ref, Err: err}
	}

	u := c.baseURL + "/api/read/" + url.PathEscape(string(v)) + "/" + url.PathEscape(bookSlug) +
		"/" + strconv.Itoa(chapter) + "/" + seg
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fail(KindNetwork, 0, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "innovasis-bible-api")

	resp, err := c.http.Do(req)
	if err != nil {
		if isDeadline(ctx, err) {
			return nil, fail(KindTimeout, 0, err)
		}
		return nil, fail(KindNetwork, 0, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxBodyBytes))
		return nil, fail(KindUpstreamStatus, resp.StatusCode, nil)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		if isDeadline(ctx, err) {
			return nil, fail(KindTimeout, 0, err)
		}
		return nil, fail(KindNetwork, 0, err)
	}

	verses, err := decodeVerses(body, from, to)
	if err != nil {
		return nil, fail(KindInvalidPayload, 0, err)
	}
	return verses, nil
}

func isDeadline(ctx context.Context, err error) bool {
	return errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded)
}

// decodeVerses accepts both upstream shapes (object for one verse, array for a
// range) and requires the exact requested range (T-01, contract §2.3): the
// numbers must be exactly from..to, with no gaps, extras or duplicates. An
// object counts as a single verse, so it is only valid when from == to.
func decodeVerses(body []byte, from, to int) ([]Verse, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return nil, errors.New("empty body")
	}
	var raws []rawVerse
	switch body[0] {
	case '{':
		var one rawVerse
		if err := json.Unmarshal(body, &one); err != nil {
			return nil, fmt.Errorf("decode object: %w", err)
		}
		raws = []rawVerse{one}
	case '[':
		if err := json.Unmarshal(body, &raws); err != nil {
			return nil, fmt.Errorf("decode array: %w", err)
		}
	default:
		return nil, fmt.Errorf("unexpected payload starting with %q", body[0])
	}
	if len(raws) == 0 {
		return nil, errors.New("no verses")
	}

	seen := make(map[int]bool, len(raws))
	out := make([]Verse, 0, len(raws))
	for _, r := range raws {
		if r.Number < from || r.Number > to {
			return nil, fmt.Errorf("verse number %d outside %d-%d", r.Number, from, to)
		}
		if seen[r.Number] {
			return nil, fmt.Errorf("duplicate verse number %d", r.Number)
		}
		seen[r.Number] = true
		text := strings.Join(strings.Fields(r.Verse), " ")
		if text == "" {
			return nil, fmt.Errorf("empty text for verse %d", r.Number)
		}
		out = append(out, Verse{Number: r.Number, Text: text})
	}
	// Every number is unique and inside [from, to], so the count alone tells
	// whether the whole range is present.
	if want := to - from + 1; len(out) != want {
		return nil, fmt.Errorf("incomplete range: got %d of %d verses for %d-%d", len(out), want, from, to)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, nil
}
