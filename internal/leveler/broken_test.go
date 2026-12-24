package leveler_test

import (
	"context"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/town/sim"
)

// A broken worn body armor (durability 0) gives no defence in game.exe, so a weaker but whole pack armor replaces it; an
// intact one is kept. Seed 2601 earned Paladin (2026-12-06) wore a full broken set at defence 5. Paladin and Sorceress.
func TestBrokenWornArmorIsReplaced(t *testing.T) {
	geartest.Need(t)
	for _, cls := range []d2.Class{d2.Paladin, d2.Sorceress} {
		for _, dur := range []int32{0, 12} {
			r := sim.NewRig(t)
			r.Env.Tune.Leveler.GearScore = 0 // pins leveler.scoreOf
			w := r.W
			w.Player.Class = cls
			w.Player.Level, w.Player.Strength, w.Player.Dexterity = 15, 40, 30
			worn := w.Add("lea", d2.ContEquipment, 0, 0) // leather armor, the better base
			worn.Item.Body = d2.BodyTorso
			w.Items[len(w.Items)-1] = worn
			w.Stats[worn.Addr] = d2.Stats{72: dur, 73: 24}
			spare := w.Add("qui", d2.ContInventory, 0, 0) // quilted armor, whole
			w.Stats[spare.Addr] = d2.Stats{72: 20, 73: 20}
			r.Env.Read = statsOnly{w: w}
			lv := leveler.New(r.Env, leveler.Options{Snapshot: w.Snapshot})
			snap, _ := w.Snapshot()
			swaps := lv.SwapsFor(snap)
			rep := lv.Equip(context.Background())
			if rep.Err != nil {
				t.Fatalf("%s dur %d: %v", cls, dur, rep.Err)
			}
			body, on := wornAt(w, spare.ID)
			if dur == 0 && (!on || body != d2.BodyTorso || len(swaps) != 1) {
				t.Errorf("%s: broken leather armor kept (quilted worn %v, swaps %v)", cls, on, swaps)
			}
			if dur > 0 && (on || len(swaps) != 0) {
				t.Errorf("%s: intact leather armor swapped for quilted (swaps %v)", cls, swaps)
			}
		}
	}
}

// A broken pack item is never planned into a slot, and an item without durability (max 0) is never broken.
func TestBrokenPackItemNotWorn(t *testing.T) {
	geartest.Need(t)
	for _, cls := range []d2.Class{d2.Paladin, d2.Sorceress} {
		r := sim.NewRig(t)
		r.Env.Tune.Leveler.GearScore = 0 // pins leveler.scoreOf
		w := r.W
		w.Player.Class = cls
		w.Player.Level, w.Player.Strength, w.Player.Dexterity = 15, 40, 30
		broken := w.Add("lea", d2.ContInventory, 0, 0)
		w.Stats[broken.Addr] = d2.Stats{72: 0, 73: 24}
		boots := w.Add("lbt", d2.ContInventory, 2, 0)
		w.Stats[boots.Addr] = d2.Stats{72: 0, 73: 0}
		r.Env.Read = statsOnly{w: w}
		lv := leveler.New(r.Env, leveler.Options{Snapshot: w.Snapshot})
		var torso, feet bool
		snap, _ := w.Snapshot()
		for _, sw := range lv.SwapsFor(snap) {
			torso = torso || sw.Item.Unit.ID == broken.ID
			feet = feet || sw.Item.Unit.ID == boots.ID
		}
		if torso || !feet {
			t.Errorf("%s: broken armor planned %v, boots without durability planned %v", cls, torso, feet)
		}
	}
}

func wornAt(w *sim.World, id uint32) (int, bool) { return worn(w, id) }

// statsOnly serves the sim world's item stats as the env reader (the rig has none); any other read panics, so a test
// that passes proves the leveler needed only the stats.
type statsOnly struct {
	d2.StateReader
	w *sim.World
}

func (s statsOnly) UnitStats(addr uint32) (d2.Stats, error) { return s.w.UnitStats(addr) }
