package questboard

import (
	"strings"
	"testing"
)

func TestParkHintNamesNextQuest(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		r := newRig(t, class, 6)
		d := r.desk(nil)
		v := d.View()
		var want OfferView
		for _, o := range v.Offers {
			if o.Startable {
				want = o
				break
			}
		}
		if want.Quest == "" {
			t.Fatalf("%s: no startable offer to name: %+v", class, v.Offers)
		}
		h := d.ParkHint()
		if !strings.Contains(h, want.QuestTitle) || !strings.Contains(h, "Tap Start") || h == ParkHintGeneric {
			t.Fatalf("%s: hint %q does not name %q", class, h, want.QuestTitle)
		}
		q, _ := r.b.Quest(want.Quest)
		if q.Blurb != "" && !strings.Contains(h, q.Blurb) {
			t.Fatalf("%s: hint %q lacks the blurb %q", class, h, q.Blurb)
		}
	}
}

func TestParkHintFallbacks(t *testing.T) {
	none := NewDesk(mustBoard(t), DeskConfig{Exec: func() (*Exec, *Store) { return nil, nil }})
	if h := none.ParkHint(); h != ParkHintGeneric {
		t.Fatalf("no hero: %q", h)
	}
	blurb := func(string) string { return "" }
	v := View{Enabled: true, Next: &NextView{Kind: NextLevel, Text: "Next: Sisters' Burial Grounds at level 9"}}
	if h := parkHint(v, blurb); !strings.HasPrefix(h, "Next: Sisters' Burial Grounds at level 9.") {
		t.Fatalf("next unlock: %q", h)
	}
	if h := parkHint(View{Enabled: true, Next: &NextView{Kind: NextUnknown, Text: "x"}}, blurb); h != ParkHintGeneric {
		t.Fatalf("unknown: %q", h)
	}
	v = View{Enabled: true, Offers: []OfferView{{Quest: "q", QuestTitle: "Q", Title: "Do it", Startable: true}}}
	if h := parkHint(v, blurb); !strings.Contains(h, "Q. Do it.") {
		t.Fatalf("no blurb: %q", h)
	}
}
