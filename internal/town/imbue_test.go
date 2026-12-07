package town_test

import (
	"context"
	"d2lod-bot/internal/gear/geartest"
	"errors"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/input"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/town"
)

// charsiRig: Charsi's dialog gets the Imbue line (index 2 of 4, the ImbueFlow table).
func charsiRig(t *testing.T) *rig {
	r := newRig(t)
	r.W.Lines = map[int]int{154: 4}
	r.W.Services = map[int]map[int]string{154: {2: "imbue"}}
	return r
}

// larzukRig moves the world to Harrogath; the Talk line (0 of 3) opens the picker.
func larzukRig(t *testing.T) *rig {
	r := newRig(t)
	w := r.W
	w.Player.Area, w.Player.Strength, w.Player.Dexterity = 109, 120, 120
	w.AddNPC(511, 5100, 5030)
	w.Services = map[int]map[int]string{511: {0: "socket"}}
	return r
}

func packItem(r *rig, code string, q, x, y int) d2.Unit {
	u := r.W.NewItem(code, q)
	u.Item.ILvl = 40
	return r.W.Put(u, d2.ContInventory, x, y)
}

func packBy(r *rig, id uint32) *d2.Unit {
	for i := range r.W.Items {
		if r.W.Items[i].ID == id {
			return &r.W.Items[i]
		}
	}
	return nil
}

func TestImbuePicksTheBiggestGain(t *testing.T) {
	geartest.Need(t)
	r := charsiRig(t)
	cap_ := packItem(r, "cap", d2.QualityNormal, 0, 0)
	qui := packItem(r, "qui", d2.QualityNormal, 2, 0)
	rep, err := r.T.Imbue(context.Background(), town.ImbueWant{})
	if err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	if got := packBy(r, qui.ID); got == nil || got.Item.Quality != d2.QualityRare {
		t.Fatalf("quilted armor not imbued: %+v", rep)
	}
	if packBy(r, cap_.ID).Item.Quality != d2.QualityNormal {
		t.Fatal("the cap was imbued too")
	}
	if r.W.UI != (d2.UIState{}) {
		t.Fatalf("panels left open: %v", r.W.UI)
	}
}

func TestImbueSkipsMagicSocketedAndEthereal(t *testing.T) {
	geartest.Need(t)
	r := charsiRig(t)
	packItem(r, "qui", d2.QualityMagic, 0, 0)
	s := packItem(r, "cap", d2.QualityNormal, 2, 0)
	s.Item.Flags |= d2.FlagSocketed
	packBy(r, s.ID).Item.Flags |= d2.FlagSocketed
	e := packItem(r, "lbt", d2.QualityNormal, 4, 0)
	packBy(r, e.ID).Item.Flags |= d2.FlagEthereal
	_, err := r.T.Imbue(context.Background(), town.ImbueWant{})
	if !errors.Is(err, town.ErrNoTarget) {
		t.Fatalf("want ErrNoTarget, got %v", err)
	}
	if len(r.W.Clicks) != 0 {
		t.Fatalf("the NPC was clicked although nothing qualified: %v", r.W.Clicks)
	}
}

func TestImbueTakesAWornWeaponOffFirst(t *testing.T) {
	geartest.Need(t)
	r := charsiRig(t)
	ssd := r.W.Add("ssd", d2.ContEquipment, 0, 0)
	r.W.Items[len(r.W.Items)-1].Item.Body = d2.BodyRHand
	rep, err := r.T.Imbue(context.Background(), town.ImbueWant{})
	if err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	got := packBy(r, ssd.ID)
	if !rep.WasWorn || got.Item.Where != d2.ContInventory || got.Item.Quality != d2.QualityRare {
		t.Fatalf("%+v %+v", rep, got.Item)
	}
}

func TestImbueRefusesWhenTheDialogHasNoImbueLine(t *testing.T) {
	geartest.Need(t)
	r := newRig(t) // plain Charsi: the Imbue click lands on Cancel
	packItem(r, "qui", d2.QualityNormal, 0, 0)
	if _, err := r.T.Imbue(context.Background(), town.ImbueWant{}); err == nil {
		t.Fatal("imbue claimed success")
	}
	if q := r.W.Items[len(r.W.Items)-1].Item.Quality; q != d2.QualityNormal {
		t.Fatalf("quality %d", q)
	}
}

func TestSocketPrefersTheRunewordBase(t *testing.T) {
	geartest.Need(t)
	r := larzukRig(t)
	qui := packItem(r, "qui", d2.QualityNormal, 0, 0)
	cap_ := packItem(r, "cap", d2.QualityNormal, 4, 0)
	rep, err := r.T.Socket(context.Background(), town.SocketWant{})
	if err != nil {
		t.Fatalf("%v %+v", err, rep)
	}
	// Spirit and Insight are ladder rows in the 1.14d tables (RunewordAvailableOffline false), so the 2-socket Smoke
	// (body armor, score 55) beats Lore (helm, 30).
	if !strings.Contains(rep.Why, "Smoke") {
		t.Errorf("why %q", rep.Why)
	}
	got := packBy(r, qui.ID)
	if !got.Item.Socketed() || r.W.Stats[got.Addr].Get(194) < 1 {
		t.Fatalf("armor not socketed: %+v", got.Item)
	}
	if packBy(r, cap_.ID).Item.Socketed() {
		t.Fatal("cap socketed too")
	}
}

func TestSocketWantListAndExplicitItem(t *testing.T) {
	r := larzukRig(t)
	qui := packItem(r, "qui", d2.QualityNormal, 0, 0)
	packItem(r, "bsw", d2.QualityNormal, 4, 0)
	if _, err := r.T.Socket(context.Background(), town.SocketWant{Item: qui.ID}); err != nil {
		t.Fatal(err)
	}
	if !packBy(r, qui.ID).Item.Socketed() {
		t.Fatal("explicit item not socketed")
	}
}

func TestSocketNeedsAct5(t *testing.T) {
	r := larzukRig(t)
	r.W.Player.Area = 1
	packItem(r, "qui", d2.QualityNormal, 0, 0)
	if _, err := r.T.Socket(context.Background(), town.SocketWant{}); !errors.Is(err, town.ErrNotInTown) {
		t.Fatalf("%v", err)
	}
}

func TestExpectedSocketsCapsByIlvl(t *testing.T) {
	r := newRig(t)
	db := r.W.DB
	for _, c := range []struct {
		code string
		ilvl int
		min  int
		max  int
	}{{"qui", 40, 2, 2}, {"bsw", 40, 3, 6}, {"bsw", 1, 1, 6}} {
		for _, b := range db.Items {
			if b.Code != c.code {
				continue
			}
			n := town.ExpectedSockets(db, b, c.ilvl)
			t.Logf("%s ilvl %d -> %d (gemsockets %d)", c.code, c.ilvl, n, b.Sockets)
			if n < c.min || n > c.max || n > b.Sockets {
				t.Errorf("%s ilvl %d: %d", c.code, c.ilvl, n)
			}
		}
	}
}

// ADR 0024: with the ladder switch off Larzuk never targets Spirit or Insight (the vanilla rule); on, each class's
// ladder list makes a sword the Spirit base. Both classes' lists are checked so a class row cannot hide a regression.
func TestSocketLadderRunewordsFollowTheSwitch(t *testing.T) {
	geartest.Need(t)
	for _, class := range []string{"paladin", "sorceress"} {
		want, err := plandata.LadderRunewords(class)
		if err != nil {
			t.Fatal(err)
		}
		for _, on := range []bool{false, true} {
			r := larzukRig(t)
			sword := packItem(r, "bsw", d2.QualityNormal, 0, 0)
			db := r.Env.Data
			if db == nil {
				t.Fatal("the rig has no game tables")
			}
			db.LadderRunewords = on
			rep, err := r.T.Socket(context.Background(), town.SocketWant{Runewords: want})
			db.LadderRunewords = false
			if err != nil {
				t.Fatalf("%s on=%v: %v", class, on, err)
			}
			// Off: the plain-base fallback may still socket the sword, but for no ladder runeword.
			if got := strings.Contains(rep.Why, "Spirit"); got != on || !packBy(r, sword.ID).Item.Socketed() {
				t.Errorf("%s on=%v: why %q", class, on, rep.Why)
			}
		}
	}
}

// A backend that lists the dialog lines and has no Imbue line (the d2d: talk, trade/repair, cancel): the flow stops before any
// click, never hits Cancel or Trade by the fixed index. Must fail without the guard: the pick is clicked and the error is
// "the item did not change". Two builds' worth of gear are not involved: the guard is class-free.
func TestImbueStopsWhenTheDialogHasNoImbueLine(t *testing.T) {
	geartest.Need(t)
	r := charsiRig(t)
	packItem(r, "qui", d2.QualityNormal, 2, 0)
	r.T.UseSource(town.Source{MenuEntry: func(e town.Entry) (input.Point, bool) {
		if e == town.EntryImbue {
			return input.Point{}, false
		}
		return input.Point{X: 1, Y: 1}, true
	}})
	_, err := r.T.Imbue(context.Background(), town.ImbueWant{})
	if !errors.Is(err, town.ErrNoServiceLine) {
		t.Fatalf("err %v", err)
	}
}

// d2d keeps the served item on the cursor (V d2d source). Before the fix the proof looked at the pack cell only: "the item
// did not change after the pick: Chain Boots" three times in the first earned run. Two builds: a Sorceress (default rig)
// and a Paladin, because the pick reads each class's worn gear.
func TestImbueProofAcceptsTheItemInHand(t *testing.T) {
	geartest.Need(t)
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := charsiRig(t)
		r.W.Player.Class = class
		r.W.ServiceInHand = true
		u := packItem(r, "lbt", d2.QualityNormal, 0, 0)
		rep, err := r.T.Imbue(context.Background(), town.ImbueWant{})
		if err != nil {
			t.Fatalf("class %v: %v %+v", class, err, rep)
		}
		if r.W.Cursor != nil {
			t.Fatalf("class %v: the imbued item is still held", class)
		}
		got := packBy(r, u.ID)
		if got == nil || got.Item.Where != d2.ContInventory || got.Item.Quality != d2.QualityRare {
			t.Fatalf("class %v: %+v", class, got)
		}
	}
}

// pickedCode runs Imbue for a class with the given worn weapon and pack items, and returns the base of the imbued one.
func imbuePicks(t *testing.T, class d2.Class, wornWeapon string, pack ...string) string {
	t.Helper()
	r := charsiRig(t)
	r.W.Player.Class = class
	if wornWeapon != "" {
		r.W.Add(wornWeapon, d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
	}
	ids := map[uint32]string{}
	for i, code := range pack {
		ids[packItem(r, code, d2.QualityNormal, i*2, 0).ID] = code
	}
	rep, err := r.T.Imbue(context.Background(), town.ImbueWant{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s: %s", rep.Name, rep.Why)
	for id, code := range ids {
		if packBy(r, id).Item.Quality == d2.QualityRare {
			return code
		}
	}
	t.Fatal("nothing imbued")
	return ""
}

// The weakest worn slot used to win (Chain Boots in the first earned Smith run): the slot weights of
// plandata imbue-slots.json now put the weapon (attack classes) and body armor first.
func TestImbueFavoursWeaponOrBodyArmorNotBoots(t *testing.T) {
	geartest.Need(t)
	if got := imbuePicks(t, d2.Paladin, "dgr", "lbt", "ssd"); got != "ssd" {
		t.Errorf("paladin imbued %s, want the sword", got)
	}
	if got := imbuePicks(t, d2.Sorceress, "", "lbt", "wnd"); got != "wnd" {
		t.Errorf("sorceress imbued %s, want the wand", got)
	}
}

func TestImbueSlotWeightsTable(t *testing.T) {
	for _, class := range []string{"sorceress", "paladin"} {
		w, err := plandata.ImbueSlotWeights(class)
		if err != nil || w["boots"] >= w["torso"] || w["boots"] >= w["weapon"] {
			t.Errorf("%s: %v %v", class, w, err)
		}
	}
	if w, err := plandata.ImbueSlotWeights("monk"); err != nil || w != nil {
		t.Errorf("a class without a row weighs every slot 1: %v %v", w, err)
	}
}

// The game swallowed the first item click (the Paladin run of seed 2605: "did not change after the pick: Scepter" with
// no second look). The pick is repeated from a fresh read of the pack, for the imbue and, as the second item-service
// quest, for Larzuk's sockets; two builds for the imbue.
func TestServicePickIsRetriedWhenTheGameIgnoresIt(t *testing.T) {
	geartest.Need(t)
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		r := charsiRig(t)
		r.W.Player.Class = class
		r.W.ServiceIgnore = 1
		u := packItem(r, "lbt", d2.QualityNormal, 0, 0)
		if _, err := r.T.Imbue(context.Background(), town.ImbueWant{}); err != nil {
			t.Fatalf("class %v: %v", class, err)
		}
		if got := packBy(r, u.ID); got == nil || got.Item.Quality != d2.QualityRare || r.W.Cursor != nil {
			t.Fatalf("class %v: %+v", class, got)
		}
	}
	r := charsiRig(t)
	r.W.ServiceIgnore = 5
	packItem(r, "lbt", d2.QualityNormal, 0, 0)
	if _, err := r.T.Imbue(context.Background(), town.ImbueWant{}); !errors.Is(err, town.ErrNotApplied) {
		t.Fatalf("a pick that never lands must still fail: %v", err)
	}
	if r.W.Cursor != nil {
		t.Fatal("the item stays held after the failure")
	}
}

func TestSocketPickIsRetriedWhenTheGameIgnoresIt(t *testing.T) {
	geartest.Need(t)
	r := larzukRig(t)
	r.W.ServiceIgnore = 1
	u := packItem(r, "ssd", d2.QualityNormal, 0, 0)
	if _, err := r.T.Socket(context.Background(), town.SocketWant{}); err != nil {
		t.Fatal(err)
	}
	if got := packBy(r, u.ID); got == nil || !got.Item.Socketed() {
		t.Fatalf("%+v", got)
	}
}
