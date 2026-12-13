package bolls

import (
	"errors"
	"html"
	"regexp"
	"strings"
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

// errEmptyText reports a text that is empty after cleaning (rule L6).
var errEmptyText = errors.New("empty text after cleaning")

// entityPattern finds what still has the shape of an HTML entity after L4
// (rule L7): named (&lt;), decimal (&#60;) or hexadecimal (&#x3c;).
var entityPattern = regexp.MustCompile(`&(?:[A-Za-z][A-Za-z0-9]*|#[0-9]+|#[xX][0-9A-Fa-f]+);`)

// errLeftoverMarkup reports a cleaned text that still contains "<", ">" or an
// HTML entity (rule L7). The message is fixed, so no verse text reaches a log.
var errLeftoverMarkup = errors.New("markup left after cleaning (<, > or an HTML entity)")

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
//   - L5: every run of Unicode whitespace (U+00A0 included) becomes one space
//     and both ends are trimmed;
//   - L6: an empty result is invalid;
//   - L7: a result that still contains "<", ">" or something shaped like an
//     HTML entity is invalid, wherever it comes from: an unclosed tag ("<br"),
//     a stray "<" or ">", an entity decoded by L4 ("&lt;i&gt;", "&#60;", "&lt"
//     without ";") or a doubly encoded one ("&amp;lt;" leaves "&lt;"). So the
//     text of a verse never carries markup (T-08).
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
	s = strings.Join(strings.Fields(html.UnescapeString(s)), " ")
	if s == "" {
		return "", errEmptyText
	}
	if strings.ContainsAny(s, "<>") || entityPattern.MatchString(s) {
		return "", errLeftoverMarkup
	}
	return s, nil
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
