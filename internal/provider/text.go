package provider

import (
	"errors"
	"regexp"
	"strings"
)

// Fixed errors of PlainText. They never quote the text, so no verse text
// reaches an error message or a log.
var (
	// ErrEmptyText reports a text that is empty after cleaning (rule L6).
	ErrEmptyText = errors.New("empty text after cleaning")
	// ErrLeftoverMarkup reports a cleaned text that still contains "<", ">"
	// or an HTML character reference (rule L7).
	ErrLeftoverMarkup = errors.New("markup left after cleaning (<, > or an HTML character reference)")
)

// charRefPattern finds the start of an HTML character reference (rule L7,
// T-11): an "&" followed by an ASCII letter or "#". That covers every
// reference, named or numeric, known or not, with or without ";" ("&lt;",
// "&lt", "&#60", "&#x3c", "&foo"), however many times it was encoded. An "&"
// followed by a space, a sign, a digit or the end of the text is kept.
var charRefPattern = regexp.MustCompile(`&[A-Za-z#]`)

// PlainText applies rules L5–L7 of docs/topics/plan.md §10.5 to a text that
// must be plain (D26):
//
//   - L5: every run of Unicode whitespace (U+00A0, "\n" and "\t" included)
//     becomes one space and both ends are trimmed;
//   - L6: an empty result is invalid (ErrEmptyText);
//   - L7: a result that still contains "<", ">" or an "&" followed by an ASCII
//     letter or "#" is invalid (ErrLeftoverMarkup). "A & B" and "A &, B" are
//     kept; "A&B" is rejected, a false positive the plan accepts (§11.7).
//
// It decodes nothing. bolls.life applies its own rules L2–L4 (allowed tags
// and entity decoding) first; the text of API Biblia en español gets no
// decoding at all (D35), so any markup in it, "&amp;" included, is rejected.
func PlainText(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return "", ErrEmptyText
	}
	if strings.ContainsAny(s, "<>") || charRefPattern.MatchString(s) {
		return "", ErrLeftoverMarkup
	}
	return s, nil
}
