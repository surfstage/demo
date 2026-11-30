package slug

import "testing"

func TestMakeMax(t *testing.T) {
	for _, c := range []struct {
		in   string
		n    int
		want string
	}{
		{"Hello, World!", 20, "hello-world"},
		{"A very long title", 10, "a-very"},
		{"Supercalifragilistic", 5, "super"},
	} {
		if got := MakeMax(c.in, c.n); got != c.want {
			t.Errorf("MakeMax(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
		}
	}
}
