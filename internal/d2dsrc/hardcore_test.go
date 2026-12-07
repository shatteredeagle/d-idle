package d2dsrc

import (
	"context"
	"strings"
	"testing"
)

// The dump head carries the character's hardcore bit (U live: fixture shape, docs/d2d-backend.md 4.3).
func TestSnapshotHardcoreBit(t *testing.T) {
	for _, tc := range []struct {
		name, edit string
		known, hc  bool
	}{
		{"softcore", `"hardcore":false`, true, false},
		{"hardcore", `"hardcore":true`, true, true},
		{"absent", ``, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := lateReplies(t)
			repl := tc.edit + ","
			if tc.edit == "" {
				repl = ""
			}
			r[headSections] = strings.Replace(r[headSections], `"hardcore":false,`, repl, 1)
			_, c := startScript(t, r)
			res, err := New(c, Options{Tables: fakeTables{}, Logf: quiet}).Read(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			p := res.Snap.Player
			if p.HardcoreKnown != tc.known || p.Hardcore != tc.hc {
				t.Fatalf("known=%v hc=%v, want %v %v", p.HardcoreKnown, p.Hardcore, tc.known, tc.hc)
			}
		})
	}
}
