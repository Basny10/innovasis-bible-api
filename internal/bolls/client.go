// Package bolls is the HTTP client for bolls.life, the automatic fallback
// provider (docs/contract.md §2.3, docs/topics/plan.md §10 and §11.3). It asks
// for every reference of a topic with one POST {base}/get-verses/ (D13), and it
// only serves rv1960: bolls.life replaced every NVI verse with a notice.
package bolls

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// maxBodyBytes caps how much of an upstream response is read.
const maxBodyBytes = 1 << 20

// ErrUnsupportedVersion is returned by Passages and Passage, without any HTTP
// request, for a version that bolls.life does not serve (nvi). The topics
// service never calls them that way, because it checks Supports first.
var ErrUnsupportedVersion = errors.New("bolls: version not served")

// errNoRefs is returned, without any HTTP request, for an empty batch. It
// never happens with the catalog, which has 2-4 references per topic.
var errNoRefs = errors.New("bolls: no references to fetch")

// translations maps our versions to bolls.life translation codes (decision D4
// of docs/topics/plan.md §10.3). nvi has no entry, on purpose: bolls.life
// answers a notice instead of any NVI verse, and serving another translation
// labelled "nvi" is not an option.
var translations = map[bible.Version]string{bible.RV1960: "RV1960"}

// Client talks to bolls.life. The deadline comes from the caller's context.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient builds a client; hc may be nil (a plain http.Client is used), and
// it should not set its own Timeout. Redirects are never followed (decision
// D11): following a 301 would turn the POST into a GET without a body, so a
// 3xx is reported as upstream_status. hc itself is not modified.
func NewClient(baseURL string, hc *http.Client) *Client {
	c := http.Client{}
	if hc != nil {
		c = *hc
	}
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: &c}
}

// Supports reports whether bolls.life serves version v: only rv1960.
func (c *Client) Supports(v bible.Version) bool {
	_, ok := translations[v]
	return ok
}

// Passages fetches every reference in refs with a single POST
// {base}/get-verses/ (decision D13 of docs/topics/plan.md §11.3.3): result i
// holds verses From..To of refs[i], in order. All or nothing: if the request
// fails, or any reference comes back wrong, the whole batch fails. There are
// no retries, not even after a 429 (D15).
func (c *Client) Passages(ctx context.Context, v bible.Version, refs []provider.Ref) ([][]provider.Verse, error) {
	code, ok := translations[v]
	if !ok {
		return nil, ErrUnsupportedVersion
	}
	return c.passages(ctx, code, refs)
}

// Passage fetches verses from..to (inclusive) of book chapter in version v:
// Passages with a single reference. The book is requested by its canonical
// number (bible.Book.Number).
func (c *Client) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
	out, err := c.Passages(ctx, v, []provider.Ref{{Book: book, Chapter: chapter, From: from, To: to}})
	if err != nil {
		return nil, err
	}
	return out[0], nil
}

// requestItem is one element of the body of POST /get-verses/. Book, chapter
// and verses go as JSON integers: bolls.life compares them with ==.
type requestItem struct {
	Translation string `json:"translation"`
	Book        int    `json:"book"`
	Chapter     int    `json:"chapter"`
	Verses      []int  `json:"verses"`
}

// refLabel names a reference in errors and logs: "46 11:23-26", "43 15:16".
func refLabel(r provider.Ref) string {
	s := fmt.Sprintf("%d %d:%d", r.Book.Number, r.Chapter, r.From)
	if r.To != r.From {
		s += "-" + strconv.Itoa(r.To)
	}
	return s
}

// passages does the request for a bolls.life translation code. It is apart
// from Passages so that the live test LT-2 can request the withdrawn NVI
// without going through the version map.
func (c *Client) passages(ctx context.Context, code string, refs []provider.Ref) ([][]provider.Verse, error) {
	if len(refs) == 0 {
		return nil, errNoRefs
	}
	labels := make([]string, len(refs))
	items := make([]requestItem, len(refs))
	for i, r := range refs {
		labels[i] = refLabel(r)
		numbers := make([]int, 0, r.To-r.From+1)
		for n := r.From; n <= r.To; n++ {
			numbers = append(numbers, n)
		}
		items[i] = requestItem{Translation: code, Book: r.Book.Number, Chapter: r.Chapter, Verses: numbers}
	}
	// A failure of the whole request names every reference
	// ("RV1960 46 11:23-26, 42 22:19-20"); a wrong reference names only itself.
	batch := code + " " + strings.Join(labels, ", ")
	fail := func(kind provider.Kind, status int, ref string, err error) error {
		return &provider.Error{Provider: provider.NameBolls, Kind: kind, UpstreamStatus: status, Ref: ref, Err: err}
	}

	payload, err := json.Marshal(items)
	if err != nil {
		return nil, fail(provider.KindNetwork, 0, batch, err)
	}
	// The trailing slash is required: without it bolls.life answers 301.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/get-verses/", bytes.NewReader(payload))
	if err != nil {
		return nil, fail(provider.KindNetwork, 0, batch, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "innovasis-bible-api")

	resp, err := c.http.Do(req)
	if err != nil {
		if isDeadline(ctx, err) {
			return nil, fail(provider.KindTimeout, 0, batch, err)
		}
		return nil, fail(provider.KindNetwork, 0, batch, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxBodyBytes))
		return nil, fail(provider.KindUpstreamStatus, resp.StatusCode, batch, nil)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		if isDeadline(ctx, err) {
			return nil, fail(provider.KindTimeout, 0, batch, err)
		}
		return nil, fail(provider.KindNetwork, 0, batch, err)
	}

	out, bad, err := decodeBatch(body, code, refs)
	if err != nil {
		ref := batch
		if bad >= 0 {
			ref = code + " " + labels[bad]
		}
		return nil, fail(provider.KindInvalidPayload, 0, ref, err)
	}
	return out, nil
}

func isDeadline(ctx context.Context, err error) bool {
	return errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded)
}

// rawVerse is one object of the inner array. Pointers tell "absent" from
// "zero"; pk, comment and any other field are ignored (rule L1).
type rawVerse struct {
	Verse       *int    `json:"verse"`
	Text        *string `json:"text"`
	Book        *int    `json:"book"`
	Chapter     *int    `json:"chapter"`
	Translation *string `json:"translation"`
}

// decodeBatch validates the answer to a batch (docs/topics/plan.md §11.3.4):
// an array with exactly one inner array per reference, and inner array i
// valid for refs[i] (decodeVerses). On error it also returns the index of the
// failing reference, or -1 when what fails is the answer as a whole.
func decodeBatch(body []byte, code string, refs []provider.Ref) ([][]provider.Verse, int, error) {
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return nil, -1, errors.New("empty body")
	}
	var outer []json.RawMessage
	if err := json.Unmarshal(body, &outer); err != nil {
		return nil, -1, fmt.Errorf("decode: %w", err)
	}
	if len(outer) != len(refs) {
		return nil, -1, fmt.Errorf("got %d inner arrays for %d references", len(outer), len(refs))
	}
	out := make([][]provider.Verse, len(refs))
	for i, r := range refs {
		verses, err := decodeVerses(outer[i], code, r.Book.Number, r.Chapter, r.From, r.To)
		if err != nil {
			return nil, i, err
		}
		out[i] = verses
	}
	return out, -1, nil
}

// decodeVerses validates the inner array of one reference
// (docs/topics/plan.md §10.4.4): an array (it may be empty: bolls.life omits
// what it does not have); every object complete and for the requested
// translation, book and chapter; exactly the verses from..to, with no gaps,
// extras or repeats (T-01), so an omitted verse is a missing number; and
// every text clean (§10.5). Error messages never include verse text.
func decodeVerses(inner []byte, code string, book, chapter, from, to int) ([]provider.Verse, error) {
	inner = bytes.TrimSpace(inner)
	if len(inner) == 0 || inner[0] != '[' {
		return nil, errors.New("the entry of the reference is not an array")
	}
	var raws []rawVerse
	if err := json.Unmarshal(inner, &raws); err != nil {
		return nil, fmt.Errorf("decode verses: %w", err)
	}

	seen := make(map[int]bool, len(raws))
	out := make([]provider.Verse, 0, len(raws))
	for i, r := range raws {
		if r.Verse == nil {
			// get-verses omits a missing verse; an object without a number is invalid.
			return nil, fmt.Errorf("item %d: no verse number", i)
		}
		n := *r.Verse
		switch {
		case r.Text == nil:
			return nil, fmt.Errorf("verse %d: no text", n)
		case r.Translation == nil || *r.Translation != code:
			return nil, fmt.Errorf("verse %d: translation %s, want %s", n, safeCode(r.Translation), code)
		case r.Book == nil || *r.Book != book:
			return nil, fmt.Errorf("verse %d: wrong or missing book, want %d", n, book)
		case r.Chapter == nil || *r.Chapter != chapter:
			return nil, fmt.Errorf("verse %d: wrong or missing chapter, want %d", n, chapter)
		case n < from || n > to:
			return nil, fmt.Errorf("verse number %d outside %d-%d", n, from, to)
		case seen[n]:
			return nil, fmt.Errorf("duplicate verse number %d", n)
		}
		seen[n] = true
		text, err := cleanText(*r.Text)
		if err != nil {
			return nil, fmt.Errorf("verse %d: %w", n, err)
		}
		out = append(out, provider.Verse{Number: n, Text: text})
	}
	// Every number is unique and inside [from, to], so the count alone tells
	// whether the whole range is present.
	if want := to - from + 1; len(out) != want {
		return nil, fmt.Errorf("incomplete range: got %d of %d verses for %d-%d", len(out), want, from, to)
	}
	// bolls.life keeps the requested order, but that is not relied upon.
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, nil
}

var codePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,16}$`)

// safeCode renders a translation code received from upstream for an error
// message, or "?" when it is absent or does not look like a code.
func safeCode(s *string) string {
	if s == nil || !codePattern.MatchString(*s) {
		return "?"
	}
	return *s
}
