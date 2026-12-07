// Package slug turns titles into URL slugs: "Hello, World!" becomes "hello-world".
package slug

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// plain drops accents: "Café" becomes "Cafe".
var plain = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// Make returns the slug for a title: lower case letters and digits, with a dash
// between words. Punctuation is dropped, and accented letters lose their accents.
func Make(title string) string {
	// Invalid UTF-8 would be dropped anyway, but left in, it stops plain from
	// taking the accent off the letter after it.
	title = strings.ToValidUTF8(title, "")
	if s, _, err := transform.String(plain, title); err == nil {
		title = s
	}
	var b strings.Builder
	dash := false // a separator was seen since the last letter or digit
	for _, r := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			// One dash between words, however many separators were between them,
			// and none before the first word.
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			dash = true
		}
	}
	return b.String()
}
