package didleupdate

import "testing"

func TestVersionFile(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{VersionFileText("0.2.0", "d", "b"), "0.2.0"},
		{"bundle 0.1.2\nd2d-commit x\n", "0.1.2"}, // the published 0.1.2 bundles
		{"0.1.0", "0.1.0"},
		{"  0.3.0 \r\n", "0.3.0"},
		{"", ""},
	} {
		if got := ParseVersionFile([]byte(c.in)); got != c.want {
			t.Errorf("ParseVersionFile(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
