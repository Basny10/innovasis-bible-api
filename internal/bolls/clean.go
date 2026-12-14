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

// entityPattern finds the start of an HTML character reference left after L4
// (rule L7, T-11): an "&" followed by an ASCII letter or "#". That covers every
// reference, named or numeric, known or not, with or without ";" ("&lt;",
// "&lt", "&#60", "&#x3c", "&foo"), however many times it was encoded. An "&"
// followed by a space, a sign, a digit or the end of the text is kept.
var entityPattern = regexp.MustCompile(`&[A-Za-z#]`)

// errLeftoverMarkup reports a cleaned text that still contains "<", ">" or an
// HTML character reference (rule L7). The message is fixed, so no verse text
// reaches a log.
var errLeftoverMarkup = errors.New("markup left after cleaning (<, > or an HTML character reference)")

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
//   - L7: a result that still contains "<", ">" or an "&" followed by an ASCII
//     letter or "#" (any HTML character reference, with or without ";") is
//     invalid, wherever it comes from: an unclosed tag ("<br"), a stray "<"
//     or ">", a reference decoded by L4 ("&lt;i&gt;", "&#60;", "&lt" without
//     ";") or a doubly encoded one, with or without ";" ("&amp;lt;" leaves
//     "&lt;" and "&amp;lt" leaves "&lt"). So the text of a verse never carries
//     markup (T-08, T-11). "A&B" is rejected too, a false positive the plan
//     accepts (§11.7); "A & B" and "A &, B" are kept.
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
