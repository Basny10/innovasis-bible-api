// Package youversion is the HTTP client for YouVersion Platform, the nvi
// fallback (docs/contract.md §2.3, docs/topics/plan.md §12). It is only built
// with the operator's App Key (config.YouVersionActive). It asks for the
// metadata of the configured NVI edition, for its attribution, and for each
// verse on its own, in plain-text format.
package youversion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
	"innovasis-bible-api/internal/secret"
)

const (
	// maxBodyBytes caps how much of a 2xx body is read.
	maxBodyBytes = 1 << 20
	// maxDrainBytes caps how much of an error body is drained (and discarded).
	maxDrainBytes = 64 << 10
	// maxRetryAfter caps the pause that a 429 opens (D24).
	maxRetryAfter = 86400 * time.Second
	// keyHeader carries the App Key, the only place where it is ever sent.
	keyHeader = "X-YVP-App-Key"
	userAgent = "innovasis-bible-api"
)

// ErrUnsupportedVersion is returned by Attribution and Passage, without any
// request, for a version that YouVersion does not serve here (rv1960: that is
// bolls.life's). The topics service never calls them that way, because it
// checks Supports first.
var ErrUnsupportedVersion = errors.New("youversion: version not served")

// Fixed causes of invalid_payload. They never quote the body, the key, the
// text of a verse or the attribution.
var (
	errEmptyBody     = errors.New("empty body")
	errShape         = errors.New("not a JSON object of the expected shape")
	errBibleID       = errors.New("the metadata id is not the configured edition")
	errNoAttribution = errors.New("neither copyright nor promotional_content has text")
	errPassageID     = errors.New("the passage id is not the one requested")
	errNoContent     = errors.New("content is missing or not a string")
	errPaused        = errors.New("paused by an earlier 429 with Retry-After")
	errRange         = errors.New("youversion: invalid verse range")
)

// Options configure a Client.
type Options struct {
	// BaseURL is the origin, without /v1 (config.YouVersionBaseURL).
	BaseURL string
	// BibleID is the NVI edition: 128, 2664 or 1637 (config.YouVersionBibleIDs).
	BibleID int
	// Key is the operator's App Key.
	Key secret.Secret
}

// Client talks to YouVersion Platform. The deadline comes from the caller's
// context: its http.Client has no Timeout. It is safe for concurrent use.
type Client struct {
	baseURL string
	bibleID int
	key     secret.Secret
	http    *http.Client
	// now is the clock of the pause and the cache; the tests of the package
	// replace it.
	now   func() time.Time
	cache *responseCache
	// observe, when set, learns of every response that arrives, once its body
	// is read or drained. Only the live tests set it (LT-5 notes the status,
	// the latency and the cache headers); it is nil otherwise.
	observe func(observed)

	mu          sync.Mutex
	pausedUntil time.Time
}

// observed is what the observe hook learns of a response. The body is only
// kept for a 2xx; it may hold Bible text, so it is never printed.
type observed struct {
	path    string
	status  int
	latency time.Duration
	header  http.Header
	body    []byte
}

// notify tells the observe hook, if any, about a response whose request
// started at start.
func (c *Client) notify(path string, resp *http.Response, start time.Time, body []byte) {
	if c.observe != nil {
		c.observe(observed{path: path, status: resp.StatusCode, latency: time.Since(start), header: resp.Header.Clone(), body: body})
	}
}

// NewClient builds a client. Its http.Client never follows a redirect (D23):
// Go would send X-YVP-App-Key on to the target, even on another host, so a
// 3xx is reported as upstream_status. Its transport does not ask for gzip, so
// a request carries exactly the headers of §12.4.4 and nothing else.
func NewClient(o Options) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableCompression = true
	return &Client{
		baseURL: strings.TrimRight(o.BaseURL, "/"),
		bibleID: o.BibleID,
		key:     o.Key,
		http: &http.Client{
			Transport:     transport,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		now:   time.Now,
		cache: newResponseCache(),
	}
}

// Supports reports whether YouVersion serves version v here: only nvi.
func (c *Client) Supports(v bible.Version) bool { return v == bible.NVI }

// Attribution returns the attribution of the configured edition, which must be
// shown next to its text (D22): its copyright, trimmed, or, if that is empty,
// absent or null, its promotional_content, trimmed. With neither, or with
// markup in the chosen one, it fails with invalid_payload. It makes one
// request, GET {base}/v1/bibles/{id}, which also tells whether the key may
// read the edition (403 while its license is not accepted).
func (c *Client) Attribution(ctx context.Context, v bible.Version) (string, error) {
	if !c.Supports(v) {
		return "", ErrUnsupportedVersion
	}
	id := strconv.Itoa(c.bibleID)
	return c.get(ctx, "/v1/bibles/"+id, id, c.decodeBible)
}

// Passage fetches verses from..to (inclusive) of book chapter, one request per
// verse (D21), GET {base}/v1/bibles/{id}/passages/{USFM}.{chapter}.{verse}?format=text,
// in order and one at a time, stopping at the first failure. Each answer must
// repeat the requested passage in its id, so the range is exact by
// construction.
func (c *Client) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
	if !c.Supports(v) {
		return nil, ErrUnsupportedVersion
	}
	if from < 1 || to < from || book.USFM == "" {
		return nil, errRange
	}
	bibleID := strconv.Itoa(c.bibleID)
	out := make([]provider.Verse, 0, to-from+1)
	for n := from; n <= to; n++ {
		passage := fmt.Sprintf("%s.%d.%d", book.USFM, chapter, n)
		text, err := c.get(ctx, "/v1/bibles/"+bibleID+"/passages/"+passage+"?format=text",
			bibleID+" "+passage, func(body []byte) (string, error) { return decodePassage(body, passage) })
		if err != nil {
			return nil, err
		}
		out = append(out, provider.Verse{Number: n, Text: text})
	}
	return out, nil
}

// get returns the clean value that decode extracts from the answer to GET
// {base}{path}. ref names the request in errors and logs ("128",
// "128 JHN.15.16"). In this order: a fresh cache entry is served without any
// request (C6); a pause opened by a 429 fails at once (D24); otherwise the
// request goes out. A valid 200 is stored for as long as its Cache-Control
// allows (C2–C5).
func (c *Client) get(ctx context.Context, path, ref string, decode func([]byte) (string, error)) (string, error) {
	fail := func(kind provider.Kind, status int, ref string, err error) *provider.Error {
		return &provider.Error{Provider: provider.NameYouVersion, Kind: kind, UpstreamStatus: status, Ref: ref, Err: err}
	}

	url := c.baseURL + path
	if value, ok := c.cache.get(url, c.now()); ok {
		return value, nil
	}
	if left := c.pauseLeft(); left > 0 {
		perr := fail(provider.KindUpstreamStatus, http.StatusTooManyRequests, strconv.Itoa(c.bibleID)+" pausa Retry-After", errPaused)
		perr.RetryAfter = left
		return "", perr
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fail(provider.KindNetwork, 0, ref, err)
	}
	req.Header.Set(keyHeader, c.key.Value())
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		if isDeadline(ctx, err) {
			return "", fail(provider.KindTimeout, 0, ref, err)
		}
		return "", fail(provider.KindNetwork, 0, ref, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxDrainBytes))
		c.notify(path, resp, start, nil)
		perr := fail(provider.KindUpstreamStatus, resp.StatusCode, ref, nil)
		if resp.StatusCode == http.StatusTooManyRequests {
			if d, ok := parseRetryAfter(resp.Header.Get("Retry-After")); ok {
				perr.RetryAfter = d
				c.pause(d)
			}
		}
		return "", perr
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		if isDeadline(ctx, err) {
			return "", fail(provider.KindTimeout, 0, ref, err)
		}
		return "", fail(provider.KindNetwork, 0, ref, err)
	}
	c.notify(path, resp, start, body)
	value, err := decode(bytes.TrimSpace(body))
	if err != nil {
		return "", fail(provider.KindInvalidPayload, 0, ref, err)
	}
	if resp.StatusCode == http.StatusOK {
		if life, ok := lifetime(resp.Header); ok {
			c.cache.put(url, value, c.now().Add(life))
		}
	}
	return value, nil
}

func isDeadline(ctx context.Context, err error) bool {
	return errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded)
}

// pauseLeft is what is left of the pause, or 0.
func (c *Client) pauseLeft() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	if now := c.now(); now.Before(c.pausedUntil) {
		return c.pausedUntil.Sub(now)
	}
	return 0
}

// pause extends the pause to now+d, if that is later (D24).
func (c *Client) pause(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if until := c.now().Add(d); until.After(c.pausedUntil) {
		c.pausedUntil = until
	}
}

// parseRetryAfter reads a Retry-After in seconds (D24): digits only and at
// least 1, capped at 86 400. A date, a decimal, a sign or 0 are not valid.
func parseRetryAfter(v string) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return 0, false
		}
	}
	v = strings.TrimLeft(v, "0")
	switch {
	case v == "":
		return 0, false
	case len(v) > 5: // 100000 s or more
		return maxRetryAfter, true
	}
	n, _ := strconv.Atoi(v)
	return min(time.Duration(n)*time.Second, maxRetryAfter), true
}

// rawBible is the part of GET /v1/bibles/{id} that the client uses. Pointers
// tell "absent" (or null) from "empty"; a field of another type fails to
// decode. Any other field is ignored.
type rawBible struct {
	ID                 *int    `json:"id"`
	Copyright          *string `json:"copyright"`
	PromotionalContent *string `json:"promotional_content"`
}

// decodeBible validates the metadata and picks the attribution (D22): the id
// must be the configured edition; copyright, trimmed, unless it is empty,
// absent or null; then promotional_content, trimmed; then nothing, which is
// invalid. The chosen one goes through provider.PlainText: markup makes it
// invalid, without falling back to the second field.
func (c *Client) decodeBible(body []byte) (string, error) {
	var raw rawBible
	if err := decodeObject(body, &raw); err != nil {
		return "", err
	}
	if raw.ID == nil || *raw.ID != c.bibleID {
		return "", errBibleID
	}
	attribution := ""
	if raw.Copyright != nil {
		attribution = strings.TrimSpace(*raw.Copyright)
	}
	if attribution == "" && raw.PromotionalContent != nil {
		attribution = strings.TrimSpace(*raw.PromotionalContent)
	}
	if attribution == "" {
		return "", errNoAttribution
	}
	return provider.PlainText(attribution)
}

// rawPassage is the part of a passage that the client uses (rule L1: only
// content counts; reference and any other field are ignored).
type rawPassage struct {
	ID      *string `json:"id"`
	Content *string `json:"content"`
}

// decodePassage validates the answer for passage: its id must be exactly the
// requested passage, and its content a string that is clean after L5–L7
// (D26). Nothing is decoded, so an entity such as "&amp;" is rejected.
func decodePassage(body []byte, passage string) (string, error) {
	var raw rawPassage
	if err := decodeObject(body, &raw); err != nil {
		return "", err
	}
	if raw.ID == nil || *raw.ID != passage {
		return "", errPassageID
	}
	if raw.Content == nil {
		return "", errNoContent
	}
	return provider.PlainText(*raw.Content)
}

// decodeObject decodes a JSON object into v. Any failure is reported with a
// fixed error, so that nothing of the body reaches an error or a log.
func decodeObject(body []byte, v any) error {
	if len(body) == 0 {
		return errEmptyBody
	}
	if body[0] != '{' || json.Unmarshal(body, v) != nil {
		return errShape
	}
	return nil
}
