package boss

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestEncounterRows(t *testing.T) {
	rows, err := Encounters()
	if err != nil {
		t.Fatal(err)
	}
	a := rows[NameAndariel]
	if !a.Enabled || a.Stage.Area != AreaCatacombs4 || !a.PortalBeforePull || a.Retreat != "portal" {
		t.Fatalf("andariel row: %+v", a)
	}
	for _, n := range []string{NameDuriel, NameMephisto, NameDiablo} {
		if r, ok := rows[n]; !ok || r.Enabled || r.Stage.Note == "" {
			t.Errorf("%s should be a documented stub: %+v", n, r)
		}
	}
	if m := rows[NameMephisto]; m.Stage.Area != AreaDurance3 || m.Stage.Alt == "" {
		t.Errorf("mephisto stub wants area %d and an alt spot: %+v", AreaDurance3, m.Stage)
	}
	if d := rows[NameDiablo]; d.Stage.Area != AreaChaosSanctuary {
		t.Errorf("diablo stub area: %+v", d.Stage)
	}
	// every enabled row must belong to a script of this package
	all := map[string]bool{}
	for _, m := range []map[string]*Script{Act1(), Act2(), Act3(), Act4()} {
		for n := range m {
			all[n] = true
		}
	}
	for n, r := range rows {
		if !all[n] {
			t.Errorf("row %q matches no script", n)
		}
		if r.Stage.Area != 0 && !scriptHasArena(n, r.Stage.Area) {
			t.Errorf("row %q stage area %d is not the arena", n, r.Stage.Area)
		}
	}
}

// A stub may be partial but still needs a boss and a stage.at; a malformed file is an error, not a silent skip.
func TestEncounterStubValidation(t *testing.T) {
	if err := (Encounter{Boss: "Diablo", Stage: Stage{At: "point", Area: 108}}).Validate(); err != nil {
		t.Fatalf("stub rejected: %v", err)
	}
	for name, e := range map[string]Encounter{
		"no boss":   {Stage: Stage{At: "point"}},
		"bad at":    {Boss: "Diablo", Stage: Stage{At: "centre"}},
		"empty row": {},
	} {
		if e.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func scriptHasArena(name string, area int) bool {
	for _, m := range []map[string]*Script{Act1(), Act2(), Act3(), Act4()} {
		if s, ok := m[name]; ok {
			return s.Arena == area
		}
	}
	return false
}

func TestEncounterValidate(t *testing.T) {
	good := Encounter{Boss: "x", Enabled: true, Stage: Stage{At: "arrival"}, PortalBeforePull: true, Retreat: "portal", RetreatPct: 40, MaxTrips: 2, ChickenPct: 10}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mod := range map[string]func(e *Encounter){
		"chicken above retreat": func(e *Encounter) { e.ChickenPct = 50 },
		"no trips":              func(e *Encounter) { e.MaxTrips = 0 },
		"no portal opened":      func(e *Encounter) { e.PortalBeforePull = false },
		"unknown retreat":       func(e *Encounter) { e.Retreat = "run" },
		"bad anchor":            func(e *Encounter) { e.Stage.At = "" },
		"no boss":               func(e *Encounter) { e.Boss = "" },
		"zero retreat":          func(e *Encounter) { e.RetreatPct = 0 },
	} {
		e := good
		mod(&e)
		if e.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// duel is a hero against a boss that hits every 1.5 s for hit points, with the fighter's leave-game line modelled by
// chickenAt (percent). The numbers are mechanics, not measurements (U): the point is the order of the survival lines.
type duel struct {
	*fake
	hit         int // boss damage per hit
	every       time.Duration
	heroPctPerS int // boss life percent taken per second
	chickenAt   int // fighter leave line, percent
	baseChicken int
	acc         time.Duration
	portalOpen  bool
	trips       int
	staged      bool
	tuned       []int
}

func (d *duel) Attack(ctx context.Context, id uint32, slice time.Duration) error {
	d.logf("attack %d", id)
	for step := time.Duration(0); step < slice; step += 500 * time.Millisecond {
		d.now = d.now.Add(500 * time.Millisecond)
		d.acc += 500 * time.Millisecond
		for _, m := range d.mons {
			if m.ID != id || !m.Alive() {
				continue
			}
			m.hp -= d.heroPctPerS / 2
			m.LifePct = max0(m.hp)
			if m.hp <= 0 {
				m.Mode, m.LifePct = 0, 0
				return nil
			}
		}
		if d.acc >= d.every {
			d.acc -= d.every
			d.life -= d.hit
			if d.life <= 0 {
				return ErrDead
			}
		}
		if d.life*100/d.max <= d.chickenAt {
			d.logf("fighter-chicken")
			return ErrChicken
		}
	}
	return nil
}

func (d *duel) OpenPortal(ctx context.Context) error {
	d.logf("open-portal at %d,%d", d.pos.X, d.pos.Y)
	d.portalOpen, d.staged = true, true
	return nil
}

func (d *duel) PortalTrip(ctx context.Context) error {
	d.logf("portal-trip")
	d.trips++
	d.life, d.potions = d.max, 8
	d.now = d.now.Add(40 * time.Second)
	return nil
}

func (d *duel) BossSurvival(pct int) func() {
	d.tuned = append(d.tuned, pct)
	d.chickenAt = pct
	return func() { d.chickenAt = d.baseChicken }
}

func newDuel(maxLife int, hit int, dps int, melee bool) *duel {
	f := newFake()
	f.area, f.max, f.life, f.level, f.potions, f.melee = AreaCatacombs4, maxLife, maxLife, 14, 4, melee
	f.addBoss(Mon{Class: ClassAndariel, UniqueNo: -1, Name: NameAndariel, Pos: Pt{150, 130}}, AreaCatacombs4, 100)
	d := &duel{fake: f, hit: hit, every: 1500 * time.Millisecond, heroPctPerS: dps, chickenAt: 25, baseChicken: 25}
	return d
}

func andarielRun(t *testing.T, d *duel) (Result, error) {
	t.Helper()
	s := andariel()
	s.Kite = nil // the walk-kite is review G4, a different card
	return Run(context.Background(), s, d.fake, d, Opts{RetreatForce: true})
}

// Two builds: a Paladin-shaped hero (250 life, hits hard) and a Sorceress-shaped one (170 life, slower kill). The boss
// hit is 45 points: 18 and 26 percent of the life bar (review G1).
func TestStagingPortalBeforePullAndRetreat(t *testing.T) {
	for _, h := range []struct {
		name          string
		life, dps     int
		melee         bool
		wantTripsAtLe int
	}{
		{"paladin", 250, 5, true, 3},
		{"sorceress", 170, 3, false, 3},
	} {
		t.Run(h.name, func(t *testing.T) {
			d := newDuel(h.life, 45, h.dps, h.melee)
			res, err := andarielRun(t, d)
			if err != nil {
				t.Fatalf("run: %v (phases %v notes %v)", err, res.Phases, res.Notes)
			}
			if d.mons[0].Alive() {
				t.Fatal("not killed")
			}
			if d.did("open-portal") != 1 {
				t.Fatalf("portal opened %d times, want once before the pull: %v", d.did("open-portal"), d.log)
			}
			if i, j := indexOf(d.log, "open-portal"), indexOf(d.log, "attack"); i < 0 || j < 0 || i > j {
				t.Fatalf("portal must come before the first attack: %v", d.log)
			}
			if d.did("fighter-chicken") != 0 || d.did("chicken") != 0 {
				t.Fatalf("left the game: %v", d.log)
			}
			if len(d.tuned) == 0 || d.tuned[0] != 10 {
				t.Fatalf("fighter line not set from the row: %v", d.tuned)
			}
			if d.trips == 0 || d.trips > h.wantTripsAtLe {
				t.Fatalf("trips %d, want 1..%d", d.trips, h.wantTripsAtLe)
			}
			if d.chickenAt != d.baseChicken {
				t.Fatalf("fighter line not restored: %d", d.chickenAt)
			}
		})
	}
}

// Without the portal (no Stager) the old lines run and the fighter's own leave line is untouched.
func TestEncounterIgnoredWithoutStager(t *testing.T) {
	d := newDuel(250, 45, 5, true)
	s := andariel()
	s.Kite = nil
	if _, err := Run(context.Background(), s, d.fake, actionsOnly{d}, Opts{RetreatForce: true}); err != nil && !errors.Is(err, ErrDead) && !errors.Is(err, ErrEscaped) {
		t.Fatalf("%v", err)
	}
	if d.did("open-portal") != 0 || d.trips != 0 {
		t.Fatal("staging used without a stager")
	}
}

// The trip cap: with a boss nobody can kill the third retreat is the last; the script's own lines decide afterwards.
func TestRetreatTripsAreCapped(t *testing.T) {
	d := newDuel(170, 45, 0, false) // hero does no damage
	d.mons[0].hp = 100
	_, err := andarielRun(t, d)
	rows, _ := Encounters()
	if d.trips > rows[NameAndariel].MaxTrips {
		t.Fatalf("trips %d over cap %d", d.trips, rows[NameAndariel].MaxTrips)
	}
	if err == nil {
		t.Fatal("an unkillable boss ended without error")
	}
}

// Review G1 for the old line: at the shared chickenPct (25) the same hero leaves the game; the row keeps it in the fight.
func TestRowChangesOutcomeAgainstDefaultLine(t *testing.T) {
	d := newDuel(170, 45, 3, false)
	s := andariel()
	s.Kite = nil
	_, err := Run(context.Background(), s, d.fake, actionsOnly{d}, Opts{})
	if !errors.Is(err, ErrChicken) {
		t.Fatalf("without the row's portal the hero should leave the game at the shared line: %v", err)
	}
}

// actionsOnly exposes just the Actions methods of a duel.
type actionsOnly struct{ d *duel }

func (a actionsOnly) Travel(c context.Context, x int) error { return a.d.Travel(c, x) }
func (a actionsOnly) ExitTo(c context.Context, x int) error { return a.d.ExitTo(c, x) }
func (a actionsOnly) GoTo(c context.Context, p Pt) error    { return a.d.GoTo(c, p) }
func (a actionsOnly) Explore(c context.Context, b time.Duration, s func() bool) error {
	return a.d.Explore(c, b, s)
}
func (a actionsOnly) Attack(c context.Context, id uint32, s time.Duration) error {
	return a.d.Attack(c, id, s)
}
func (a actionsOnly) ClearAround(c context.Context, p Pt, r int, b time.Duration) error {
	return a.d.ClearAround(c, p, r, b)
}
func (a actionsOnly) Antidote(c context.Context) error                { return a.d.Antidote(c) }
func (a actionsOnly) DrinkHealing(c context.Context) error            { return a.d.DrinkHealing(c) }
func (a actionsOnly) Loot(c context.Context, s LootSpec) (int, error) { return a.d.Loot(c, s) }
func (a actionsOnly) ToTown(c context.Context) error                  { return a.d.ToTown(c) }
func (a actionsOnly) Chicken(c context.Context) error                 { return a.d.Chicken(c) }

func indexOf(log []string, prefix string) int {
	for i, l := range log {
		if len(l) >= len(prefix) && l[:len(prefix)] == prefix {
			return i
		}
	}
	return -1
}
