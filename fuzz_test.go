package slug

import (
	"strings"
	"testing"
	"unicode"
)

// FuzzMake checks what must hold for the slug of any title, not just the
// examples in TestMake. go test runs the seeds below; go test -fuzz=FuzzMake
// also tries titles of its own.
func FuzzMake(f *testing.F) {
	for _, seed := range []string{
		"",
		"Hello, World!",
		"Hello  World",
		"Release - notes",
		"-- Leading and trailing --",
		"___",
		"Q & A",
		"Café crème",
		"a - - - b",
		"\xff\xfe invalid UTF-8",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, title string) {
		s := Make(title)
		for _, r := range s {
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-') {
				t.Fatalf("Make(%q) = %q, which has %q: want only letters, digits and dashes", title, s, r)
			}
		}
		if strings.Contains(s, "--") {
			t.Fatalf("Make(%q) = %q, which has a run of dashes", title, s)
		}
		if strings.HasPrefix(s, "-") || strings.HasSuffix(s, "-") {
			t.Fatalf("Make(%q) = %q, which starts or ends with a dash", title, s)
		}
		if again := Make(s); again != s {
			t.Fatalf("Make(%q) = %q, but Make(%q) = %q: a slug should be its own slug", title, s, s, again)
		}
	})
}
