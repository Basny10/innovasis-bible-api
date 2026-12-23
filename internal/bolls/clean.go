package bolls

import (
	"html"
	"regexp"
	"strings"

	"innovasis-bible-api/internal/provider"
)

// tagPattern finds the tags of a text field (docs/topics/plan.md §10.5, L2).
var tagPattern = regexp.MustCompile(`<[^>]*>`)

// tagNamePattern is what a tag name may look like in an error message or a
// log. Anything else between "<" and ">" is reported as "?", so that verse
// text never reaches a log.
var tagNamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,9}$`)

// tagError reports a disallowed tag (rule L3). It only holds the tag name.
type tagError struct{ Tag string }

func (e *tagError) Error() string { return "disallowed markup <" + e.Tag + ">" }

// The fixed errors of rules L6 and L7, shared with API Biblia en español
// through provider.PlainText (docs/topics/plan.md D26 and D35).
var (
	errEmptyText      = provider.ErrEmptyText
	errLeftoverMarkup = provider.ErrLeftoverMarkup
)

// cleanText applies the rules of docs/topics/plan.md §10.5, in order, to the
// text field of one verse (L1, using nothing but that field, is the caller's
// job):
//
//   - L2: the line breaks <br>, <br/>, <br /> and </br> become a space and the
//     italics tags <i> and </i> are removed, keeping their content (case is
//     ignored);
//   - L3: any other tag (anything matching <[^>]*>) invalidates the verse;
//   - L4: HTML entities are decoded, after L2–L3, so "&lt;i&gt;" is never
//     taken for an allowed tag;
//   - L5–L7, through provider.PlainText: whitespace is collapsed and trimmed,
//     an empty result is invalid, and so is a result that still contains "<",
//     ">" or an "&" followed by an ASCII letter or "#" (any HTML character
//     reference, with or without ";"), wherever it comes from: an unclosed tag
//     ("<br"), a stray "<" or ">", a reference decoded by L4 ("&lt;i&gt;",
//     "&#60;", "&lt" without ";") or a doubly encoded one, with or without ";"
//     ("&amp;lt;" leaves "&lt;" and "&amp;lt" leaves "&lt"). So the text of a
//     verse never carries markup (T-08, T-11).
func cleanText(raw string) (string, error) {
	var bad *tagError
	s := tagPattern.ReplaceAllStringFunc(raw, func(tag string) string {
		switch strings.ToLower(tag) {
		case "<br>", "<br/>", "<br />", "</br>":
			return " "
		case "<i>", "</i>":
			return ""
		}
		if bad == nil {
			bad = &tagError{Tag: tagName(tag)}
		}
		return ""
	})
	if bad != nil {
		return "", bad
	}
	return provider.PlainText(html.UnescapeString(s))
}

// tagName extracts the element name of a tag: "<a href=…>" → "a",
// "</sup>" → "sup", "<S>" → "S". Anything that does not look like a tag
// name is reported as "?".
func tagName(tag string) string {
	name := strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(tag, "<"), ">"), "/")
	if i := strings.IndexAny(name, " \t\r\n/"); i >= 0 {
		name = name[:i]
	}
	if !tagNamePattern.MatchString(name) {
		return "?"
	}
	return name
}
