package combat

import (
	"encoding/json"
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

func whenSpecs(names ...string) []SkillSpec {
	var out []SkillSpec
	for _, n := range names {
		out = append(out, SkillSpec{Name: n})
	}
	return out
}

func skNames(order []SkillSpec) []string {
	var out []string
	for _, s := range order {
		out = append(out, s.Name)
	}
	return out
}

// Card slotwhen, criterion 4: a Necromancer band lists Bone Spear as a boss-only entry; the same line serves a boss and
// a trash target, and only the boss keeps it. Written as band JSON so the object form of an attack entry is read too.
func TestBandEntryBossOnlyForTheNecromancer(t *testing.T) {
	var b Band
	raw := `{"minLevel":18,"requires":"Bone Spear","attack":[{"skill":"Bone Spear","when":{"targetIs":["boss"]}},"Teeth","Attack"]}`
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(b.Attack, []string{"Bone Spear", "Teeth", "Attack"}) {
		t.Fatalf("names %v", b.Attack)
	}
	none := func(string) int { return 0 }
	nobody := func(int) int { return 0 }
	boss := Target{Boss: true, Elite: true, LifePct: 100}
	elite := Target{Elite: true, LifePct: 100}
	trash := Target{LifePct: 100}
	order := whenSpecs("Bone Spear", "Teeth", "Attack")
	if got := skNames(filterWhen(&b, order, &boss, d2.Normal, none, nobody)); !slices.Equal(got, []string{"Bone Spear", "Teeth", "Attack"}) {
		t.Errorf("boss: %v", got)
	}
	for name, tg := range map[string]Target{"elite": elite, "trash": trash} {
		if got := skNames(filterWhen(&b, order, &tg, d2.Normal, none, nobody)); !slices.Equal(got, []string{"Teeth", "Attack"}) {
			t.Errorf("%s: %v, want Bone Spear dropped", name, got)
		}
	}
	// the real Necromancer profile reads the same shape: no entry has a condition today, so its order is untouched
	for _, pr := range Profiles() {
		for _, bd := range pr.Bands {
			if len(bd.When) != 0 {
				t.Errorf("%s: band %d carries conditions the card did not ship", pr.ProfileID(), bd.MinLevel)
			}
		}
	}
}

// The other conditions: life floor per difficulty, casts per target, crowd, and the immune fallback, on a Paladin-style
// band (a second class, build rules need two builds).
func TestBandEntryConditions(t *testing.T) {
	var b Band
	raw := `{"attack":["Fire Bolt",
		{"skill":"Smite","when":{"targetLifeAbovePct":{"hell":50},"maxCastsPerTarget":2}},
		{"skill":"Holy Fire","when":{"crowdWithin":{"n":3,"radius":5}}},
		{"skill":"Static Field","when":{"onlyWhenBlocked":true}}]}`
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		t.Fatal(err)
	}
	order := whenSpecs("Fire Bolt", "Smite", "Holy Fire", "Static Field")
	casts := map[string]int{}
	crowd := 0
	run := func(tg Target, d d2.Difficulty) []string {
		return skNames(filterWhen(&b, order, &tg, d, func(n string) int { return casts[n] }, func(int) int { return crowd }))
	}
	tg := Target{LifePct: 40}
	if got := run(tg, d2.Normal); !slices.Equal(got, []string{"Fire Bolt", "Smite"}) {
		t.Errorf("normal 40 percent: %v", got)
	}
	if got := run(tg, d2.Hell); !slices.Equal(got, []string{"Fire Bolt"}) {
		t.Errorf("hell 40 percent (floor 50): %v", got)
	}
	casts["Smite"] = 2
	if got := run(tg, d2.Normal); !slices.Equal(got, []string{"Fire Bolt"}) {
		t.Errorf("after two casts: %v", got)
	}
	crowd = 3
	if got := run(tg, d2.Normal); !slices.Equal(got, []string{"Fire Bolt", "Holy Fire"}) {
		t.Errorf("crowd of three: %v", got)
	}
	for i := 0; i < 3; i++ {
		order[i].Elem = data.Fire
	}
	immune := Target{LifePct: 100, HasRes: true}
	immune.Res[data.Fire] = 100
	crowd = 0
	if got := run(Target{LifePct: 100, HasRes: true}, d2.Normal); slices.Contains(got, "Static Field") {
		t.Errorf("a target the first entry hurts still offers the fallback: %v", got)
	}
	if got := run(immune, d2.Normal); !slices.Contains(got, "Static Field") {
		t.Errorf("fire immune target keeps no fallback: %v", got)
	}
}

func TestSlotRowsValidate(t *testing.T) {
	skills := map[string]skillMeta{"Static Field": {}, "Frost Nova": {}}
	ok := Profile{Class: "sorceress", Build: "x", Slots: []SlotRow{{Skill: "Static Field", Role: SlotOpener, Source: "U"}}}
	if err := validateSlots([]Profile{ok}, skills); err != nil {
		t.Fatal(err)
	}
	for name, row := range map[string]SlotRow{
		"unknown role":    {Skill: "Static Field", Role: "boss", Source: "U"},
		"no source":       {Skill: "Static Field", Role: SlotOpener},
		"unknown skill":   {Skill: "Nope", Role: SlotOpener, Source: "U"},
		"crowd w/o crowd": {Skill: "Frost Nova", Role: SlotCrowd, Source: "U"},
		"fallback always": {Skill: "Static Field", Role: SlotFallback, Source: "U"},
		"bad difficulty":  {Skill: "Static Field", Role: SlotOpener, Source: "U", When: delivery.AttackWhen{TargetLifeAbovePct: map[string]int{"easy": 5}}},
	} {
		p := Profile{Class: "sorceress", Build: "x", Slots: []SlotRow{row}}
		err := validateSlots([]Profile{p}, skills)
		if err == nil || !strings.Contains(err.Error(), "sorceress") {
			t.Errorf("%s: err %v, want one naming the profile", name, err)
		}
	}
}

// Build data: only the Sorceress profiles carry the three rows, and a profile without rows plays none of them.
func TestSorceressProfilesCarryTheSlotRows(t *testing.T) {
	for _, pr := range Profiles() {
		pr := pr
		want := pr.Class == "sorceress"
		for _, role := range []string{SlotOpener, SlotCrowd, SlotFallback} {
			if got := pr.slotRow(role) != nil; got != want {
				t.Errorf("%s: row %s present %v, want %v", pr.ProfileID(), role, got, want)
			}
		}
	}
	if noProfile.slotRow(SlotOpener) != nil {
		t.Error("the no-profile placeholder has an opener row")
	}
}
