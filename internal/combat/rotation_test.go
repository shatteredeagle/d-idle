package combat

import (
	"fmt"
	"hash/fnv"
	"reflect"
	"slices"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/delivery"
)

// Golden parity (card dlv-rotation, Q11): for every profile of every class and every character level the Rotation
// says what AttackNames, Buffs and AuraLadder said, for a hero that knows everything and for one that knows nothing
// but the requires skills. The Fighter reads slots, so equality here is equality of the decisions.
func TestRotationEqualsTheProfileLists(t *testing.T) {
	for _, pr := range Profiles() {
		pr := pr
		knowAll := func(string) bool { return true }
		knowNone := func(string) bool { return false }
		for _, known := range []func(string) bool{knowAll, knowNone} {
			for clvl := 1; clvl <= 99; clvl++ {
				r := pr.Rotation(clvl, known)
				if got, want := r.Names(delivery.RoleAttack), pr.AttackNames(clvl, known); !slices.Equal(got, want) && !(len(got) == 0 && len(want) == 0) {
					t.Fatalf("%s clvl %d attack: rotation %v, profile %v", pr.ProfileID(), clvl, got, want)
				}
				if got, want := auraPrefs(r), pr.AuraLadder(clvl, known); !reflect.DeepEqual(got, want) && !(len(got) == 0 && len(want) == 0) {
					t.Fatalf("%s clvl %d aura: rotation %+v, profile %+v", pr.ProfileID(), clvl, got, want)
				}
				if got := r.Groups(); !reflect.DeepEqual(got, pr.Buffs) && !(len(got) == 0 && len(pr.Buffs) == 0) {
					t.Fatalf("%s clvl %d buffs: rotation %v, profile %v", pr.ProfileID(), clvl, got, pr.Buffs)
				}
			}
		}
	}
}

// The test must be able to fail: a rotation with one swapped slot differs (two classes).
func TestRotationParityFailsOnAReorder(t *testing.T) {
	for _, id := range []string{"sorceress", "paladin"} {
		var pr *Profile
		for i := range Profiles() {
			if p := Profiles()[i]; p.Class == id {
				pr = &p
				break
			}
		}
		if pr == nil {
			t.Fatalf("no profile for %s", id)
		}
		all := func(string) bool { return true }
		r := pr.Rotation(60, all)
		names := r.Names(delivery.RoleAttack)
		if len(names) < 2 {
			t.Fatalf("%s: need two attack slots, have %v", id, names)
		}
		r.Slots[0], r.Slots[1] = r.Slots[1], r.Slots[0]
		if slices.Equal(r.Names(delivery.RoleAttack), pr.AttackNames(60, all)) {
			t.Errorf("%s: a reordered rotation must differ from the profile", id)
		}
	}
}

// slotDecisionDigest runs the Static Field opener and cold-immune fallback decisions of the default Sorceress over a
// fixed matrix (difficulty, boss key, target kind, life, distance, casts so far, cold immunity, mana) and returns one
// line per case. Card slotwhen: the rows now come from the profile, the decisions must stay what the Go literals gave.
func slotDecisionDigest(t *testing.T) (string, int) {
	h := newHarness(t)
	var sb strings.Builder
	yes := 0
	for _, diff := range []d2.Difficulty{d2.Normal, d2.Nightmare, d2.Hell} {
		for _, key := range []string{"andariel", "bloodraven"} {
			for _, kind := range []string{"trash", "elite", "boss"} {
				for _, life := range []int{100, 51, 50, 34, 33, 26, 25, 10} {
					for _, dist := range []float64{2, 3, 4, 9} {
						for _, statics := range []int{0, 3, 4, 8} {
							for _, cold := range []bool{false, true} {
								for _, mana := range []int{0, 200} {
									hero := &d2.Player{Difficulty: diff, Skills: []d2.Skill{{ID: 36, Level: 5}, {ID: 42, Level: 1}}, Mana: mana, MaxMana: 200}
									tg := Target{Elite: kind != "trash", Boss: kind == "boss", Dist: dist, LifePct: life, Mon: &data.Monster{Key: key}, HasRes: true}
									if cold {
										tg.Res[data.Cold] = 100
									}
									_, op := h.f.staticOpener(hero, &tg, &track{statics: statics})
									_, fb := h.f.fallbackSkill(hero, &tg)
									bl := h.f.attackBlocked(hero, &tg)
									fmt.Fprintf(&sb, "%d %s %s %d %v %d %v %d: %v %v %v\n", diff, key, kind, life, dist, statics, cold, mana, op, fb, bl)
									if op {
										yes++
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return sb.String(), yes
}

func TestSlotDecisionsGoldenColdSorceress(t *testing.T) {
	s, yes := slotDecisionDigest(t)
	h := fnv.New64a()
	h.Write([]byte(s))
	t.Logf("opener yes %d digest %016x", yes, h.Sum64())
	const wantYes, wantDigest = 192, uint64(0xab2ce31a53d76465)
	if yes != wantYes || h.Sum64() != wantDigest {
		t.Fatalf("slot decisions changed: opener yes %d (want %d), digest %016x (want %016x)", yes, wantYes, h.Sum64(), wantDigest)
	}
}

// novaDecisionDigest is the same for the Frost Nova crowd cast: crowd size, distance of the pack and mana.
func novaDecisionDigest(t *testing.T) string {
	var sb strings.Builder
	for _, n := range []int{1, 2, 3, 4} {
		for _, dist := range []float64{1, 3, 4, 5} {
			for _, mana := range []int{20, 24, 25, 60} {
				{
					h := novaHarness(t)
					h.s.mana, h.s.maxM = float64(mana), 200
					for i := 0; i < n; i++ {
						h.s.addMon(uint32(10+i), clsFallen, 100+dist, 100, 60, 1, 0)
					}
					snap, _ := h.s.snapshot()
					ok, err := h.f.novaTick(snap, newFightState())
					fmt.Fprintf(&sb, "%d %v %d: %v %v\n", n, dist, mana, ok, err)
				}
			}
		}
	}
	return sb.String()
}

func TestNovaDecisionsGoldenColdSorceress(t *testing.T) {
	h := fnv.New64a()
	h.Write([]byte(novaDecisionDigest(t)))
	t.Logf("digest %016x", h.Sum64())
	if want := uint64(0xb6f97474b0f258d3); h.Sum64() != want {
		t.Fatalf("nova decisions changed: digest %016x (want %016x)", h.Sum64(), want)
	}
}
