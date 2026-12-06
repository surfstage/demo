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
// Words are joined by a single dash, however many spaces, dashes or underscores
// separate them: "Release - notes" becomes "release-notes".
func Make(title string) string {
	if s, _, err := transform.String(plain, title); err == nil {
		title = s
	}
	var b strings.Builder
	dash := false // a separator was seen since the last letter or digit
	for _, r := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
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
