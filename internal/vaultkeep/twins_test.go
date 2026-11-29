package vaultkeep

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/vault"
)

// twinRig is a rig whose hero knows the keep mark: the fakeHand's protected set is the mark, and BotOwned is "a backpack
// item without it" (the contract cmd/d2bot implements over the inventory desk).
func twinRig(t *testing.T, class string) (*rig, *fakeHand) {
	r, h := equipRig(t, class)
	r.wireTwins(h)
	return r, h
}

func (r *rig) wireTwins(h *fakeHand) {
	r.k.Hand, r.k.EquipPath = h, r.dir+"/equip.json"
	r.k.BotOwned = func(unit int) bool {
		for _, c := range h.api.Carried {
			if c.Rec.UnitID == unit {
				return c.Where == d2dctl.FakePack && !h.protected[uint32(unit)]
			}
		}
		return false
	}
}

// botTwin puts the bot's own copy of the bytes in the backpack: picked up from the floor, never marked.
func (r *rig) botTwin(norm string) int {
	r.t.Helper()
	res, err := r.api.VaultFake.ItemCreate(context.Background(), norm, d2dctl.CreateOpts{Pack: true})
	if err != nil {
		r.t.Fatal(err)
	}
	return res.ID
}

// copies counts the hero's items with the bytes by place; marked counts the backpack ones that carry the keep mark.
func (r *rig) copies(h *fakeHand, norm string) (byWhere map[string]int, marked int) {
	byWhere = map[string]int{}
	for _, c := range r.api.VaultFake.Carried {
		if strings.EqualFold(c.Rec.Norm, norm) {
			byWhere[c.Where]++
			if c.Where == d2dctl.FakePack && h.protected[uint32(c.Rec.UnitID)] {
				marked++
			}
		}
	}
	return byWhere, marked
}

func (r *rig) present(unit int) (string, bool) {
	for _, c := range r.api.VaultFake.Carried {
		if c.Rec.UnitID == unit {
			return c.Where, true
		}
	}
	return "", false
}

// MUST FAIL if a bot twin in the pack lets an interrupted Keep pass as created: the process dies after every game call
// (with and without the last call taking effect), and the record must end kept with the player's own copy on the hero,
// the twin untouched and unmarked. Stash and backpack targets, two classes.
func TestTwinKeepCrash(t *testing.T) {
	for _, class := range classes {
		for _, where := range []string{vault.WhereStash, vault.WhereInv} {
			for _, lost := range []bool{false, true} {
				for limit := 0; limit < 8; limit++ {
					t.Run(fmt.Sprintf("%s/%s/lost%v/%d", class, where, lost, limit), func(t *testing.T) {
						r, h := twinRig(t, class)
						id := r.add(1, "wsp", 6)
						if err := r.st.KeepTo(id, where); err != nil {
							t.Fatal(err)
						}
						norm := r.state(id).Raw
						twin := r.botTwin(norm)
						r.ch = &chaos{limit: limit, lost: lost}
						r.open()
						r.wireTwins(h)
						r.run() // dies somewhere
						r.ch.limit = 1 << 30
						r.open()
						r.wireTwins(h)
						for i := 0; i < 3; i++ {
							r.run()
						}
						if rec := r.state(id); rec.State != vault.Kept {
							t.Fatalf("record %s %q", rec.State, rec.Reason)
						}
						if w, ok := r.present(twin); !ok || w != d2dctl.FakePack || h.protected[uint32(twin)] {
							t.Fatalf("the twin moved or got the player's mark: %q %v", w, ok)
						}
						by, marked := r.copies(h, norm)
						if where == vault.WhereStash && (by[d2dctl.FakeStash] != 1 || marked != 0) {
							t.Fatalf("want the player's copy in the stash: %v marked %d", by, marked)
						}
						if where == vault.WhereInv && marked != 1 {
							t.Fatalf("want one marked copy in the backpack beside the twin: %v marked %d", by, marked)
						}
					})
				}
			}
		}
	}
}

// The same crash without a twin and with BotOwned wired: today's hero ends exactly as the existing restart tests say, one
// copy and one create (the backpack copy marked).
func TestTwinSeamKeepsTodaysRecovery(t *testing.T) {
	for _, class := range classes {
		for _, where := range []string{vault.WhereStash, vault.WhereInv} {
			for _, lost := range []bool{false, true} {
				for limit := 0; limit < 8; limit++ {
					t.Run(fmt.Sprintf("%s/%s/lost%v/%d", class, where, lost, limit), func(t *testing.T) {
						r, h := twinRig(t, class)
						id := r.add(1, "wsp", 6)
						_ = r.st.KeepTo(id, where)
						r.ch = &chaos{limit: limit, lost: lost}
						r.open()
						r.wireTwins(h)
						r.run()
						r.ch.limit = 1 << 30
						r.open()
						r.wireTwins(h)
						for i := 0; i < 3; i++ {
							r.run()
						}
						if rec := r.state(id); rec.State != vault.Kept {
							t.Fatalf("record %s %q", rec.State, rec.Reason)
						}
						if s, _ := r.api.VaultStats(context.Background()); s.Creates != 1 || len(r.api.VaultFake.Carried) != 1 {
							t.Fatalf("creates %d carried %d", s.Creates, len(r.api.VaultFake.Carried))
						}
					})
				}
			}
		}
	}
}

// MUST FAIL if a kept earlier copy plus a bot twin are counted as this Keep's copy (identical units in the vault and the
// pack): one earlier record of the same bytes is kept and its item is in the stash, the bot carries a twin, and a new
// record of those bytes is in flight when the bot restarts. The new record must be created, not closed on the count.
func TestTwinIdenticalUnitsKeptAndCarried(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			r, h := twinRig(t, class)
			first := r.add(1, "gsv", 2) // a chipped-gem-like plain item: identical bytes are the normal case
			r.enq(first)
			r.run()
			if r.state(first).State != vault.Kept {
				t.Fatal("first copy not kept")
			}
			norm := r.state(first).Raw
			rec, err := r.st.Add(vault.Item{Raw: norm, Code: "gsv", Name: "gsv again", Quality: 2, Ilvl: 31, Identified: true})
			if err != nil {
				t.Fatal(err)
			}
			second := rec.ID
			r.botTwin(norm)
			r.enq(second)
			if err := r.st.BeginKeep(second); err != nil { // stopped between begin and the create
				t.Fatal(err)
			}
			r.open()
			r.wireTwins(h)
			lines := r.run()
			if got := r.state(second); got.State != vault.Kept {
				t.Fatalf("second %s %q lines %v", got.State, got.Reason, lines)
			}
			if by, _ := r.copies(h, norm); by[d2dctl.FakeStash] != 2 || by[d2dctl.FakePack] != 1 {
				t.Fatalf("want two stash copies and the twin: %v lines %v", by, lines)
			}
			if !strings.Contains(strings.Join(lines, "\n"), "twinsafe: set aside 1 unmarked backpack twin(s) judging keep "+second) {
				t.Fatalf("no evidence line: %v", lines)
			}
		})
	}
}

// The game made an item under the Keep's key but its mark was lost (the reply never arrived): the unmarked copy is claimed
// and marked by the rule of doubt, never failed as "not on the hero".
func TestTwinDupClaimsTheUnmarkedCopy(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			r, h := twinRig(t, class)
			id := r.add(1, "wsp", 6)
			_ = r.st.KeepTo(id, vault.WhereInv)
			_ = r.st.BeginKeep(id)
			norm := r.state(id).Raw
			if _, err := r.api.VaultFake.ItemCreate(context.Background(), norm, d2dctl.CreateOpts{Pack: true, Key: keyPrefix + id}); err != nil {
				t.Fatal(err)
			}
			r.open()
			r.wireTwins(h)
			lines := r.run()
			if got := r.state(id); got.State != vault.Kept {
				t.Fatalf("%s %q lines %v", got.State, got.Reason, lines)
			}
			if by, marked := r.copies(h, norm); by[d2dctl.FakePack] != 1 || marked != 1 {
				t.Fatalf("want the one copy, marked: %v %d", by, marked)
			}
		})
	}
}

// Equip never wears the bot's twin in place of the player's copy: the wear fails after the withdraw, the bot picks
// up a twin (a newer unit), and the resumed order must wear the marked copy and leave the twin unmarked in the pack.
func TestTwinEquipWearsThePlayersCopy(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			r, h := twinRig(t, class)
			id := r.addID(1, "cap")
			if res := r.order(id, ""); !res.OK {
				t.Fatalf("order %+v", res)
			}
			h.failWear = context.Canceled
			r.run()
			if o := r.k.EquipOrderOf(id); o.State != EqEquipping {
				t.Fatalf("%+v", o)
			}
			twin := r.botTwin(r.state(id).Raw)
			r.open()
			r.wireTwins(h)
			h.failWear = nil
			r.run()
			if o := r.k.EquipOrderOf(id); o == nil || o.State != EqDone {
				t.Fatalf("%+v", o)
			}
			worn := h.wornIn("head")
			if worn == 0 || worn == twin {
				t.Fatalf("worn %d, twin %d", worn, twin)
			}
			if w, ok := r.present(twin); !ok || w != d2dctl.FakePack || h.protected[uint32(twin)] {
				t.Fatalf("twin %q %v marked %v", w, ok, h.protected[uint32(twin)])
			}
		})
	}
}

// A sale interrupted at every game call with a bot twin in the pack: the record is sold exactly once and one unit of the
// content is left with the bot (units are interchangeable: the twin or the leftover copy), never a marked one.
func TestTwinSellCrash(t *testing.T) {
	for _, class := range classes {
		for _, lost := range []bool{false, true} {
			for limit := 0; limit < 10; limit++ {
				t.Run(fmt.Sprintf("%s/lost%v/%d", class, lost, limit), func(t *testing.T) {
					r, h := twinRig(t, class)
					a := r.add(1, "wsp", 4)
					norm := r.state(a).Raw
					r.botTwin(norm)
					r.ch = &chaos{limit: limit, lost: lost}
					r.open()
					r.wireTwins(h)
					r.withVendor(100, 37)
					r.sell(a)
					r.run()
					r.ch.limit = 1 << 30
					r.open()
					r.wireTwins(h)
					r.k.Vendor = chaosVendor{r.vend, r.ch}
					for i := 0; i < 4; i++ {
						r.run()
					}
					if rec := r.state(a); rec.State != vault.Sold || r.vend.sold != 1 {
						t.Fatalf("state %s sold %d", rec.State, r.vend.sold)
					}
					if by, marked := r.copies(h, norm); by[d2dctl.FakePack] != 1 || marked != 0 {
						t.Fatalf("want one unmarked unit left: %v marked %d", by, marked)
					}
				})
			}
		}
	}
}

// A bot twin of a charm appears between the carry intent and the repair: the repair must not take it for the charm.
func TestTwinCarryRepair(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			r, h := carryRig(t, class)
			r.wireTwins(h)
			r.k.CarryPath = r.dir + "/carried.json"
			id := r.charm(1, "cm1", 4, true)
			norm := r.state(id).Raw
			c := Carried{ID: id, Name: "cm1 1", Code: "cm1", Cells: 1, At: t0, State: carryIntent, Hex: norm}
			if err := r.k.carryPut(id, &c); err != nil { // the intent is down, the create never ran
				t.Fatal(err)
			}
			twin := r.botTwin(norm)
			r.k.repairCarry(context.Background())
			if rec := r.state(id); rec.State != vault.Recorded {
				t.Fatalf("the record was retired for the bot's twin: %s", rec.State)
			}
			if h.protected[uint32(twin)] || len(r.k.CarriedList()) != 0 {
				t.Fatalf("twin marked %v carried %+v", h.protected[uint32(twin)], r.k.CarriedList())
			}
		})
	}
}

// consume: identical units in flight are confirmed only as far as the count explains.
func TestTwinConsumeCountsUnits(t *testing.T) {
	a := d2dctl.FakeRecord(5, "gcv", 2, 1, "")
	b := a
	b.UnitID = 9
	have := []d2dctl.VaultRecord{a, b}
	left := consume(have, a.Norm)
	if len(left) != 1 || left[0].UnitID != 5 || len(have) != 2 {
		t.Fatalf("left %+v have %d", left, len(have))
	}
	if left = consume(consume(left, a.Norm), a.Norm); len(left) != 0 {
		t.Fatalf("%+v", left)
	}
}
