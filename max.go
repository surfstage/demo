package slug

import "strings"

// MakeMax is Make, cut to at most n bytes at a dash, so a long title never ends
// halfway through a word: MakeMax("A very long title", 10) is "a-very".
func MakeMax(title string, n int) string {
	s := Make(title)
	if len(s) <= n {
		return s
	}
	s = s[:n]
	if i := strings.LastIndexByte(s, '-'); i > 0 {
		s = s[:i]
	}
	return strings.Trim(s, "-")
}
