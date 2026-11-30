package unlock

import (
	"encoding/json"
	"strings"
	"testing"

	unlockdata "d2lod-bot/data/unlocks"
)

func shippedJSON() string { return string(unlockdata.JSON) }

// The shipped file ships one card per ladder row (group_reveals false); Regroup(true) is the grouped mode.
func TestRevealSeparateIsTheDefault(t *testing.T) {
	l, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	if l.GroupReveals {
		t.Fatal("the shipped ladder groups the vault rows; the default is one card per row")
	}
	e, err := Open("", "p", l, fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Observe(Event{Type: EvSeen, Name: "vault_nowhere"}); err != nil {
		t.Fatal(err)
	}
	ov := e.Overlays()
	if len(ov) != 3 {
		t.Fatalf("overlays %d, want 3", len(ov))
	}
	for i, id := range vaultRows {
		if ov[i].ID != id || len(ov[i].Entries) != 1 || ov[i].Acked || !ov[i].Anim || ov[i].Target == "" {
			t.Fatalf("overlay %d: %+v", i, ov[i])
		}
	}
	if n, err := e.Ack("lootfilter"); err != nil || n != 1 {
		t.Fatalf("ack one card: %d %v", n, err)
	}
	if got := e.Overlays(); !got[2].Acked || got[0].Acked || got[1].Acked {
		t.Fatalf("acking one card touched the others: %+v", got)
	}
}

func TestRevealGroupFlagInTheFile(t *testing.T) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(shippedJSON()), &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["group_reveals"]) != "false" {
		t.Fatalf("group_reveals in the file: %s", raw["group_reveals"])
	}
	on := strings.Replace(shippedJSON(), `"group_reveals": false`, `"group_reveals": true`, 1)
	l, err := Parse([]byte(on))
	if err != nil {
		t.Fatal(err)
	}
	e, _ := Open("", "p", l, fixedClock())
	if _, err := e.Observe(Event{Type: EvSeen, Name: "vault_nowhere"}); err != nil {
		t.Fatal(err)
	}
	if ov := e.Overlays(); len(ov) != 1 || ov[0].ID != "vault" || len(ov[0].Entries) != 3 {
		t.Fatalf("grouped file: %+v", ov)
	}
	// both modes must be well formed whichever the file picks: a grouped id nobody defines is refused
	bad := strings.Replace(shippedJSON(), `"overlay_group": "vault"`, `"overlay_group": "nope"`, 1)
	if _, err := Parse([]byte(bad)); err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Fatalf("unknown group overlay: %v", err)
	}
}

// The miss payload rides on the opening event, survives a reload, and an older event (none) leaves it out.
func TestRevealMissPayload(t *testing.T) {
	dir := t.TempDir()
	fresh := func() *Ladder { l, _ := Shipped(); return l }
	e, err := Open(dir, "hero", fresh(), fixedClock())
	if err != nil {
		t.Fatal(err)
	}
	m := &Miss{V: MissVersion, Name: "Plate Mail", Quality: "rare", W: 2, H: 3, HasPos: true, X: 10, Y: 20, HeroX: 8, HeroY: 18}
	if _, err := e.Observe(Event{Type: EvSeen, Name: "vault_nowhere", Miss: m}); err != nil {
		t.Fatal(err)
	}
	e2, _ := Open(dir, "hero", fresh(), fixedClock())
	for _, ov := range e2.Overlays() {
		if ov.Miss == nil || *ov.Miss != *m {
			t.Fatalf("%s: miss %+v", ov.ID, ov.Miss)
		}
		b, _ := json.Marshal(ov)
		if !strings.Contains(string(b), `"miss":{"v":1,"name":"Plate Mail","quality":"rare","w":2,"h":3,"hasPos":true`) {
			t.Fatalf("wire: %s", b)
		}
	}
	// an older bot sends none; a version this build does not know is ignored
	e3, _ := Open("", "a", fresh(), fixedClock())
	e3.Observe(Event{Type: EvSeen, Name: "vault_nowhere"})
	e4, _ := Open("", "b", fresh(), fixedClock())
	e4.Observe(Event{Type: EvSeen, Name: "vault_nowhere", Miss: &Miss{V: 99, Name: "x"}})
	for _, e := range []*Engine{e3, e4} {
		for _, ov := range e.Overlays() {
			if ov.Miss != nil {
				t.Fatalf("%s carries a miss it should not: %+v", ov.ID, ov.Miss)
			}
		}
	}
}
