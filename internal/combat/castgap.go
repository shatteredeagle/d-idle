package combat

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"d2lod-bot/internal/d2"
)

const tickMs = 40 // one game tick (25 per second)

// statFasterCastRate is the stat id of item_fastercastrate (S: D2MOO STAT_ITEM_FASTERCASTRATE = 105; the stat vector
// the snapshot carries holds every stat, a live read of a hero with FCR gear is still U).
const statFasterCastRate = 105

// Cast lengths in 40 ms ticks, derived from the game's own animation rules (docs/fixcastgap.md section 2). A plain
// SC cast lasts ceil(N * 256 / speed) - 1 ticks and a sequence ceil(S * 256 / speed), speed = floor(animspeed * rate
// / 100), rate = min(100 + 120 FCR / (120 + FCR), 175). N, S and animspeed are per class and live in
// classdata/basic.json ("cast", tagged there); N is 14 frames for the Sorceress SC (V game.exe, oracle table at FCR
// 0 / 9 / 20 / 37 / 63 / 105 / 200 = 13 / 12 / 11 / 10 / 9 / 8 / 7) and S 19 steps for the Lightning sequence (V).
// Skill names are unique in Skills.txt, so a skill row names its class and the hero's class is not needed here.

type castClass struct {
	Class  string `json:"class"`
	Base   int    `json:"base"`  // plain cast frames
	Seq    int    `json:"seq"`   // sequence steps of the class's SQ casts, 0 = it has none
	Speed  int    `json:"speed"` // animdata speed at 0 FCR (256, Druid human 208)
	Source string `json:"source"`
}

type castKind struct {
	Class  string   `json:"class"`
	Kind   string   `json:"kind"` // "sc" plain cast, "sq" sequence with seqtrans SC
	Names  []string `json:"names"`
	Source string   `json:"source"`
}

type castSkill struct {
	class *castClass
	seq   bool
}

type castTable map[string]castSkill

// loadCastTable reads the "cast" block of classdata/basic.json. A class without a base, a skill under an unknown
// class, an unknown kind, a sequence for a class with no sequence length or a skill listed twice is an error that
// names it: no skill falls back to another class's length.
func loadCastTable(b []byte) (castTable, error) {
	var f struct {
		Cast *struct {
			Classes []castClass `json:"classes"`
			Skills  []castKind  `json:"skills"`
		} `json:"cast"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	if f.Cast == nil {
		return nil, fmt.Errorf("no cast block")
	}
	classes := map[string]*castClass{}
	for i := range f.Cast.Classes {
		c := &f.Cast.Classes[i]
		if c.Base <= 0 || c.Speed <= 0 {
			return nil, fmt.Errorf("cast class %q: base %d and speed %d must be positive", c.Class, c.Base, c.Speed)
		}
		classes[c.Class] = c
	}
	t := castTable{}
	for _, k := range f.Cast.Skills {
		c := classes[k.Class]
		if c == nil {
			return nil, fmt.Errorf("cast skills for unknown class %q", k.Class)
		}
		if k.Kind != "sc" && k.Kind != "sq" {
			return nil, fmt.Errorf("cast skills of %q: unknown kind %q", k.Class, k.Kind)
		}
		if k.Kind == "sq" && c.Seq <= 0 {
			return nil, fmt.Errorf("cast class %q lists a sequence skill but has no seq length", k.Class)
		}
		for _, n := range k.Names {
			if _, dup := t[n]; dup {
				return nil, fmt.Errorf("cast skill %q listed twice", n)
			}
			t[n] = castSkill{class: c, seq: k.Kind == "sq"}
		}
	}
	return t, nil
}

var (
	castOnce sync.Once
	castTbl  castTable
)

func castData() castTable {
	castOnce.Do(func() {
		b, err := classFS.ReadFile("classdata/basic.json")
		if err == nil {
			castTbl, err = loadCastTable(b)
		}
		if err != nil {
			panic(fmt.Sprintf("combat: classdata/basic.json: %v", err))
		}
	})
	return castTbl
}

// heroFCR is the faster cast rate the gap assumes: the knob when it is above 0 (the override), else the hero's own
// stat, 0 when it is not in the snapshot (0 is the safe worst case: more FCR only shortens a cast).
func heroFCR(p *d2.Player, knob int) int {
	if knob > 0 {
		return knob
	}
	if p == nil {
		return 0
	}
	return max(int(p.Stats.Get(statFasterCastRate)), 0)
}

// castTicks is the length of one cast of the named skill at the given faster cast rate, 0 for a skill the table does
// not know. game.exe (d2d false): the model above. d2d: Lightning and Chain Lightning are plain SC casts there (d2d
// ignores seqtrans, sklight D3, S), so they follow the SC row. THE ONE PLACE to change when upstream's
// fix/lightning-sequence lands in the lab binary: drop the `d2d` test below.
func castTicks(name string, fcr int, d2d bool) int {
	sk, ok := castData()[name]
	if !ok {
		return 0
	}
	if fcr < 0 {
		fcr = 0
	}
	rate := min(100+120*fcr/(120+fcr), 175)
	speed := sk.class.Speed * rate / 100
	if sk.seq && !d2d {
		return (sk.class.Seq*256 + speed - 1) / speed
	}
	return (sk.class.Base*256+speed-1)/speed - 1
}

// castGapFor is the minimum time between a cast of the named skill and the next command. A known skill gets its
// cast length plus one dispatch tick (d2d took 14 ticks for a 13 tick SC cast, V-d2d docs/d2d-casts-real.md) plus
// the margin, but never less than CastGapMs; an unknown skill, or CastPerSkill 0, gets CastGapMs.
func castGapFor(name string, castGapMs, margin, fcr int, perSkill, d2d bool) time.Duration {
	g := castGapMs
	if perSkill {
		if tk := castTicks(name, fcr, d2d); tk > 0 {
			if p := (tk+1)*tickMs + margin; p > g {
				g = p
			}
		}
	}
	return ms(g)
}

// castFCR is the faster cast rate for the next gap: the knob override, else the hero's stat from a fresh snapshot.
// The snapshot is read only for a skill the table knows, so a fighter without one never reads.
func (f *Fighter) castFCR(knob int) int {
	if knob > 0 || f.snapFn == nil || castTicks(f.lastCastName, 0, false) == 0 {
		return knob
	}
	s, err := f.snapFn()
	if err != nil || s == nil {
		return 0
	}
	return heroFCR(s.Player, 0)
}

func (f *Fighter) castGap() time.Duration {
	t := f.tune()
	return castGapFor(f.lastCastName, t.CastGapMs, t.CastMarginMs, f.castFCR(t.CastFCR), t.CastPerSkill != 0, f.D2D)
}
