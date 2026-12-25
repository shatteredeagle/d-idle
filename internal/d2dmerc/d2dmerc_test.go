package d2dmerc

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dctl/fake"
	"d2lod-bot/internal/d2dsrc"
	"d2lod-bot/internal/merc"
)

type noTables struct{}

func (noTables) ItemRow(string) (int, bool)      { return 0, false }
func (noTables) MonsterClass(string) (int, bool) { return 0, false }

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "d2dsrc", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := json.Compact(&out, b); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

// source serves the recorded d2dsrc fixtures through a unix socket; head replaces the dump head line.
func source(t *testing.T, head string) *d2dsrc.Source {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "d.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	f := fake.Sample()
	pl := func(ls []string) string { return strings.Join(ls, "\n") + "\n" }
	reply := map[string]string{
		"info": "w=800 h=600 frame=100\nok\n", "state": f.State + "\nok\n",
		"monsters": pl(f.Monsters) + "ok\n", "npcs": pl(f.NPCs) + "ok\n", "ground": pl(f.Ground) + "ok\n",
		"menu": pl(f.Menu) + "ok\n", "items": pl(f.Items) + "ok\n",
		"debug players": pl(f.Players) + "ok\n", "debug portals": pl(f.Portals) + "ok\n",
		"debug corpses": pl(f.Corpses) + "ok\n", "debug warps": pl(f.Warps) + "ok\n", "debug level": "ok " + f.Level + "\n",
		"dump player,stats,skills,ui,merc,time": head + "\nok\n",
		"dump items":                            fixture(t, "dump_items_late.json") + "\nok\n",
		"dump quests":                           fixture(t, "dump_quests.json") + "\nok\n",
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				rd := bufio.NewReader(c)
				for {
					line, err := rd.ReadString('\n')
					if err != nil {
						return
					}
					line = strings.TrimSpace(line)
					r, ok := reply[line]
					if !ok {
						r = "err unknown verb '" + strings.Fields(line)[0] + "'\n"
					}
					c.Write([]byte(r))
				}
			}()
		}
	}()
	cl := d2dctl.New(path, d2dctl.Options{})
	t.Cleanup(func() { cl.Close() })
	return d2dsrc.New(cl, d2dsrc.Options{Tables: noTables{}, Logf: func(string, ...any) {}})
}

func state(t *testing.T, head string, est func(*d2.Snapshot) int) merc.MercState {
	t.Helper()
	src := source(t, head)
	r := &Reader{Read: src.Read, LevelEstimate: est}
	st, err := r.State()
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestRecordedDumps(t *testing.T) {
	late := fixture(t, "dump_head_late.json") // merc RG alive 63/80
	st := state(t, late, nil)
	if !st.Known || !st.Owned || !st.Alive || st.Class != merc.ClassRogue || st.LifePct != 78 || st.Level != 0 || st.StatsKnown || st.FreeCells != -1 {
		t.Errorf("alive: %+v", st)
	}
	dead := strings.Replace(late, `"dead":false`, `"dead":true`, 1)
	st = state(t, dead, nil)
	if !st.Known || !st.Owned || st.Alive || st.LifePct != 0 || st.Class != merc.ClassRogue {
		t.Errorf("dead: %+v", st)
	}
	none := state(t, fixture(t, "dump_head_necro.json"), nil) // merc present=false
	if !none.Known || none.Owned {
		t.Errorf("none: %+v", none)
	}
}

func TestUnknownCodeKeepsOwned(t *testing.T) {
	odd := strings.Replace(fixture(t, "dump_head_late.json"), `"code":"RG"`, `"code":"A2"`, 1)
	st := state(t, odd, nil)
	if !st.Owned || st.Class != 0 {
		t.Errorf("%+v", st) // owned and alive, class unknown (only RG is V)
	}
}

func TestLevelEstimateFeedsRevive(t *testing.T) {
	dead := strings.Replace(fixture(t, "dump_head_late.json"), `"dead":false`, `"dead":true`, 1)
	k := merc.DefaultKnobs()
	ctx := merc.Ctx{Gold: 10000, Kit: 0, HaveTP: true, HavePotions: true, Knobs: k}
	st := state(t, dead, nil)
	if d, _ := merc.ShouldRevive(st, ctx, 0); d.Do || d.Reason != merc.ReasonNoLevel {
		t.Errorf("no estimate must refuse: %+v", d)
	}
	st = state(t, dead, func(s *d2.Snapshot) int { return s.Player.Level })
	d, price := merc.ShouldRevive(st, ctx, 0)
	if !d.Do || price != merc.ReviveCost(24) {
		t.Errorf("estimate: %+v price %d", d, price)
	}
}

// Stock d2d has no dump: the merc section is unknown, so State is Known=false and the policy fails closed.
func TestStockD2DIsUnknown(t *testing.T) {
	dir := t.TempDir()
	srv, err := fake.New(filepath.Join(dir, "f.sock"), fake.Sample(), fake.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	cl := d2dctl.New(srv.Path(), d2dctl.Options{})
	defer cl.Close()
	src := d2dsrc.New(cl, d2dsrc.Options{Tables: noTables{}, Logf: func(string, ...any) {}})
	st, err := (&Reader{Read: src.Read}).State()
	if err != nil {
		t.Fatal(err)
	}
	if st.Known {
		t.Errorf("stock d2d must be unknown: %+v", st)
	}
	if _, err := (&Reader{Read: src.Read}).Offers(); err != ErrNoOffers {
		t.Error("offers")
	}
}

func TestActsAgainstFake(t *testing.T) {
	srv, err := fake.New(filepath.Join(t.TempDir(), "f.sock"), fake.Sample(), fake.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	cl := d2dctl.New(srv.Path(), d2dctl.Options{})
	defer cl.Close()
	ctx := context.Background()
	// the fake's Kashya menu has talk and cancel only: no resurrect line, nothing is clicked but cancel
	if _, err := (&Reviver{C: cl, Timeout: 3 * time.Second}).Revive(ctx); !errors.Is(err, ErrNoReviveLine) {
		t.Errorf("revive: %v", err)
	}
	// Probe shares the menu walk: no resurrect line is the same error, and nothing is paid
	if q, err := (&Reviver{C: cl, Timeout: 3 * time.Second}).Probe(ctx); !errors.Is(err, ErrNoReviveLine) || q != 0 {
		t.Errorf("probe: %d %v", q, err)
	}
	// the fake never grants a merc (state merc=-): the claim reports it, with the burial states
	if g, err := (Claimer{C: cl}).ClaimFreeRogue(ctx); g || err == nil {
		t.Errorf("claim: %v %v", g, err)
	}
}

// hirefix B2: d2d keeps header.merc_dead after the corpse is gone, so the dump says present:false,dead:true.
// The merc is still owned and dead (revivable), not "no merc".
func TestDeadAndGoneIsOwnedDead(t *testing.T) {
	gone := strings.Replace(fixture(t, "dump_head_necro.json"), `"merc":{"present":false,"dead":false}`, `"merc":{"present":false,"dead":true}`, 1)
	if !strings.Contains(gone, `"dead":true`) {
		t.Fatal("fixture edit missed")
	}
	st := state(t, gone, nil)
	if !st.Known || !st.Owned || st.Alive || st.LifePct != 0 {
		t.Errorf("dead and gone: %+v", st)
	}
}

// hirefix B1: every hireling code maps to its monstats class, so alive-and-following is observable for all four.
func TestHirelingCodesMapToClasses(t *testing.T) {
	for code, want := range map[string]int{"RG": merc.ClassRogue, "GU": merc.ClassDesert, "IW": merc.ClassIronWolf, "0A": merc.ClassBarb} {
		odd := strings.Replace(fixture(t, "dump_head_late.json"), `"code":"RG"`, `"code":"`+code+`"`, 1)
		st := state(t, odd, nil)
		if !st.Owned || !st.Alive || st.Class != want {
			t.Errorf("%s: %+v want class %d", code, st, want)
		}
	}
}

func TestParseQuote(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int
		ok   bool
	}{
		{"Resurrect Rimeraven: 256", 256, true},
		{"Resurrect Aldur: 12,345", 12345, true},
		{"Resurrect Aldur", 0, false},
		{"Resurrect Aldur: gold", 0, false},
	} {
		if got, ok := ParseQuote(c.in); got != c.want || ok != c.ok {
			t.Errorf("%q: %d %v", c.in, got, ok)
		}
	}
}

// The fork's merc gear patch: level, stats and worn items reach merc.MercState (synthetic dumps in the patch's
// format: U against a live d2d).
func TestMercGearDump(t *testing.T) {
	st := state(t, fixture(t, "dump_head_merc_desert.json"), nil)
	if !st.Known || !st.Owned || !st.Alive || st.Class != merc.ClassDesert || st.Level != 17 || st.Str != 60 || st.Dex != 50 || !st.StatsKnown || !st.GearKnown {
		t.Fatalf("desert: %+v", st)
	}
	if h, w := st.Gear[merc.SlotHelm], st.Gear[merc.SlotWeapon]; h == nil || h.Name != "Skull Cap" || h.W != 2 || h.H != 2 || w == nil || w.Name != "Spear" || w.Cells() != 8 ||
		st.Gear[merc.SlotArmor] != nil || st.Gear[merc.SlotShield] != nil {
		t.Errorf("gear %+v", st.Gear)
	}
	if !merc.GearBlocksReplace(st) {
		t.Error("a geared merc must block a replacing hire")
	}
	dead := state(t, fixture(t, "dump_head_merc_dead.json"), nil)
	if !dead.Owned || dead.Alive || dead.Level != 17 || dead.Gear[merc.SlotArmor] == nil || dead.Gear[merc.SlotArmor].Name != "Leather Armor" {
		t.Errorf("dead keeps gear: %+v", dead)
	}
	none := state(t, fixture(t, "dump_head_merc_none.json"), nil)
	if !none.Known || none.Owned || none.Level != 0 {
		t.Errorf("none: %+v", none)
	}
	// a bare, read merc may be replaced; an unread one blocks (stock d2d has no gear list)
	bare := st
	bare.Gear = [merc.NumSlots]*merc.Item{}
	if merc.GearBlocksReplace(bare) {
		t.Error("a bare merc whose gear was read must not block")
	}
	if !merc.GearBlocksReplace(state(t, fixture(t, "dump_head_late.json"), nil)) {
		t.Error("stock dump: gear unread, must block")
	}
}

func TestFillScore(t *testing.T) {
	stats := []Stat{
		{0, 0, 10}, {2, 0, 5}, {19, 0, 100}, {23, 0, 3}, {24, 0, 9}, {39, 0, 20}, {41, 0, 21}, {43, 0, 22}, {45, 0, 23},
		{48, 0, 4}, {49, 0, 6}, {52, 0, 1}, {57, 0, 512}, {60, 0, 7}, {74, 0, 8}, {93, 0, 30}, {99, 0, 12}, {127, 0, 1},
		{135, 0, 33}, {136, 0, 35}, {151, 123, 12}, {151, 120, 13}, {201, 267<<6 | 5, 15},
		{195, 66<<6 | 14, 5}, {195, 87<<6 | 15, 6}, {198, 66<<6 | 1, 7}, {198, 87<<6 | 63, 8}, {195, 99<<6 | 1, 50},
	}
	var it merc.Item
	if err := FillScore(&it, stats, d2.Paladin); err != nil {
		t.Fatal(err)
	}
	want := merc.Item{Str: 10, Dex: 5, AttackRating: 100, SecDmgMin: 3, SecDmgMax: 9, ResFire: 20, ResLight: 21, ResCold: 22,
		ResPoison: 23, EleDmg: 4 + 6 + 1 + 125, LifeLeech: 7, Regen: 8, IAS: 30, FHR: 12, AllSkills: 1, OpenWounds: 33,
		CrushingBlow: 35, AuraConviction: 12, AuraMeditation: 13, AuraFade: 15,
		AmplifyAttack: 5, DecrepifyAttack: 6, AmplifyStrike: 7, DecrepifyStrike: 8}
	if it != want {
		t.Fatalf("paladin:\n got %+v\nwant %+v", it, want)
	}
	for _, c := range []d2.Class{d2.Sorceress, d2.Necromancer, d2.Assassin} {
		var s merc.Item
		if err := FillScore(&s, stats, c); err != nil {
			t.Fatal(err)
		}
		if s.AmplifyAttack != 0 || s.DecrepifyAttack != 0 || s.AmplifyStrike != 0 || s.DecrepifyStrike != 0 {
			t.Errorf("%s keeps curse terms: %+v", c, s)
		}
		s.AmplifyAttack, s.DecrepifyAttack, s.AmplifyStrike, s.DecrepifyStrike = 5, 6, 7, 8
		if s != want {
			t.Errorf("%s: only the curse fields may differ", c)
		}
	}
}

func TestFillScoreUnknownClass(t *testing.T) {
	var it merc.Item
	err := FillScore(&it, []Stat{{195, 66<<6 | 14, 5}}, d2.Class(99))
	if err == nil || !strings.Contains(err.Error(), "99") {
		t.Fatalf("want an error naming the class, got %v", err)
	}
	if it != (merc.Item{}) {
		t.Errorf("item changed on error: %+v", it)
	}
}
