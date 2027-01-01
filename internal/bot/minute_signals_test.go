package bot

import (
	"log/slog"
	"regexp"
	"strings"
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
)

// weaponFighter answers WeaponState from fixed gear; the rest of the Fighter is never called by minuteLine.
type weaponFighter struct {
	Fighter
	e     gear.Equipped
	known bool
}

func (w weaponFighter) WeaponState(*d2.Snapshot) combat.WeaponState {
	return combat.WeaponStateOf(w.e, w.known)
}

// needItemTables skips a test that classifies real item codes: CI has no extracted game tables.
func needItemTables(t *testing.T) {
	t.Helper()
	if err := gear.Available(); err != nil {
		t.Skip(err)
	}
}

func minuteWith(t *testing.T, f Fighter) (string, *rig) {
	t.Helper()
	g := newRig(t)
	buf := &lockedBuf{}
	g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
	g.r.d.Fighter = f
	s := beltSnap(0, 0)
	g.r.obMu.Lock()
	g.r.minuteLine(s, s.Player, g.r.e.Clock.Now())
	g.r.obMu.Unlock()
	return lastMinute(buf), g
}

// Two builds: an Amazon bow with an empty quiver and a melee class.
func TestMinuteLineWeaponAmmo(t *testing.T) {
	needItemTables(t)
	cases := []struct {
		name string
		f    Fighter
		want string
	}{
		{"bow ammo 0", weaponFighter{e: gear.Equipped{Weapon: "sbw", Offhand: "aqv"}, known: true}, " weapon=launcher ammo=0"},
		{"melee", weaponFighter{e: gear.Equipped{Weapon: "ssd", Offhand: "buc"}, known: true}, " weapon=melee ammo=n/a"},
		{"item data absent", weaponFighter{known: false}, " weapon=UNKNOWN ammo=UNKNOWN"},
		{"fighter cannot say", nil, " weapon=UNKNOWN ammo=UNKNOWN"},
	}
	for _, c := range cases {
		line, _ := minuteWith(t, c.f)
		if !strings.Contains(line, c.want) {
			t.Errorf("%s: %q not in\n%s", c.name, c.want, line)
		}
	}
}

func TestMinuteLineRefusalsCumulative(t *testing.T) {
	g := newRig(t)
	buf := &lockedBuf{}
	g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
	g.r.d.Fighter = weaponFighter{} // item data absent: needs no game tables
	s := beltSnap(0, 0)
	line := func() string {
		g.r.obMu.Lock()
		defer g.r.obMu.Unlock()
		g.r.minuteLine(s, s.Player, g.r.e.Clock.Now())
		return lastMinute(buf)
	}
	if l := line(); strings.Contains(l, "refusedStep") {
		t.Fatalf("quiet line carries refusals: %s", l)
	}
	for i := 0; i < 3; i++ {
		g.r.noteRefused("step:gold", &Refused{StepOutcome{Need: "gold", Why: "poor", Wake: "gold>=100"}})
	}
	g.r.noteRefused("hold:rest", &Refused{StepOutcome{Need: "rest", Why: "tired", Wake: "life"}})
	l := line()
	for _, w := range []string{" refusedStep=3", " refusedHold=1", " refusedHoldEp=1"} {
		if !strings.Contains(l, w) {
			t.Fatalf("%q not in %s", w, l)
		}
	}
	g.r.noteRefused("step:gold", &Refused{StepOutcome{Need: "gold", Why: "poor", Wake: "gold>=100"}})
	if l = line(); !strings.Contains(l, " refusedStep=4") {
		t.Fatalf("not cumulative: %s", l)
	}
	// a standing hold counts per tick in refusedHold and once in refusedHoldEp; a new reason is a second episode
	for i := 0; i < 4; i++ {
		g.r.noteRefused("hold:rest", &Refused{StepOutcome{Need: "rest", Why: "tired", Wake: "life"}})
	}
	if l = line(); !strings.Contains(l, " refusedHold=5") || !strings.Contains(l, " refusedHoldEp=1") {
		t.Fatalf("ticks vs episodes: %s", l)
	}
	g.r.noteRefused("hold:rest", &Refused{StepOutcome{Need: "rest", Why: "hungry", Wake: "life"}})
	if l = line(); !strings.Contains(l, " refusedHold=6") || !strings.Contains(l, " refusedHoldEp=2") {
		t.Fatalf("reason change is not a new episode: %s", l)
	}
	// the reason changes: the ring restarts its count, the total keeps growing
	g.r.noteRefused("step:gold", &Refused{StepOutcome{Need: "gold", Why: "broke", Wake: "gold>=100"}})
	if l = line(); !strings.Contains(l, " refusedStep=5") {
		t.Fatalf("reason change lost: %s", l)
	}
}

// The text keys d2soak reads must survive the new fields (cmd/d2soak ParseMinuteLines reads msg, goal, step, area,
// clvl, kills, deaths, potions, gold, restarts, rung, state, rstate, mana as space-separated key=value).
func TestMinuteLineKeepsSoakKeys(t *testing.T) {
	needItemTables(t)
	g := newRig(t)
	buf := &lockedBuf{}
	g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
	g.r.d.Fighter = weaponFighter{e: gear.Equipped{Weapon: "sbw", Offhand: "aqv"}, known: true}
	g.r.noteRefused("step:gold", &Refused{StepOutcome{Need: "gold", Why: "poor", Wake: "w"}})
	s := beltSnap(0, 0)
	g.r.obMu.Lock()
	g.r.minuteLine(s, s.Player, g.r.e.Clock.Now())
	g.r.obMu.Unlock()
	l := lastMinute(buf)
	for _, k := range []string{"area", "clvl", "kills", "deaths", "potions", "gold", "restarts", "rung", "state", "rstate", "mana"} {
		if !regexp.MustCompile(`(^| )` + k + `=\S`).MatchString(l) {
			t.Errorf("key %s missing in %s", k, l)
		}
	}
	if !strings.Contains(l, "refusedBy=step:gold:1") {
		t.Errorf("refusedBy: %s", l)
	}
}
