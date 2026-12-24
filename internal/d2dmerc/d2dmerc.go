// Package d2dmerc is the merc.Reader of the d2d backend: it answers from d2dsrc snapshots (the dump "merc" section)
// and reads nothing else.
//
// What the d2d dump carries about the merc (V: internal/d2dsrc/player.go merc(), testdata/dump_head_late.json):
// present, code, position, life current/max, dead. It carries NO level, name, aura, stats or equipped items
// (d2dsrc marks merc.level, merc.name, merc.aura unknown; docs/d2d-probes.md section 4: no verb lists merc gear).
// So State is Known with owned/alive/class(RG only)/life, and Level 0, Aura "", StatsKnown false, Gear nil: the policy
// then fails closed on everything that needs those (revive without a level estimate, gear, requirements).
// The d2d fork with the merc gear patch adds level, Str, Dex and the worn items to the dump (Snapshot.Merc): then
// StatsKnown and GearKnown are true.
package d2dmerc

import (
	"context"
	"errors"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dsrc"
	"d2lod-bot/internal/merc"
)

// ErrNoOffers: no offer rows were read (no Menu source, or the menu shows no hire row).
var ErrNoOffers = errors.New("d2dmerc: no hire window rows read")

// Reader implements merc.Reader over a d2dsrc read.
type Reader struct {
	// Read returns one snapshot with its report: (*d2dsrc.Source).Read.
	Read func(ctx context.Context) (*d2dsrc.Result, error)
	// LevelEstimate, when set, supplies a merc level for the price formula while the dump has none (U: the caller
	// decides what to guess; an overestimate only makes the revive stricter). Zero or nil keeps Level 0.
	LevelEstimate func(s *d2.Snapshot) int
	// Timeout per read, 0 = 10 s.
	Timeout time.Duration
	// Menu returns the lines of the open NPC menu (the "menu" verb: (*d2dctl.Client).Menu). With the hire window open
	// they are the offer rows. Nil keeps Offers failing with ErrNoOffers.
	Menu func(ctx context.Context) ([]d2dctl.MenuLine, error)
}

var _ merc.Reader = (*Reader)(nil)

// State reads the merc. An error from the source is returned as is; an unreadable merc section is Known false.
func (r *Reader) State() (merc.MercState, error) {
	d := r.Timeout
	if d == 0 {
		d = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	res, err := r.Read(ctx)
	if err != nil {
		return merc.MercState{}, err
	}
	st := FromResult(res)
	if st.Owned && st.Level == 0 && r.LevelEstimate != nil {
		st.Level = r.LevelEstimate(res.Snap)
	}
	return st, nil
}

// Offers reads the open hire window through the menu verb: see ParseOffers. It is a reader only and clicks nothing.
func (r *Reader) Offers() ([]merc.HireOffer, error) {
	if r.Menu == nil {
		return nil, ErrNoOffers
	}
	d := r.Timeout
	if d == 0 {
		d = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), d)
	defer cancel()
	lines, err := r.Menu(ctx)
	if err != nil {
		return nil, err
	}
	return ParseOffers(lines)
}

// FromResult converts one d2dsrc snapshot. Known needs the dump's merc.present flag: on stock d2d (no dump) the
// merc section is unknown and so is the answer, which keeps "no merc" apart from "cannot tell".
func FromResult(res *d2dsrc.Result) merc.MercState {
	out := merc.MercState{FreeCells: -1}
	if res == nil || res.Snap == nil || res.Snap.Player == nil || !res.Report.Has("merc.present") {
		return out
	}
	out.Known = true
	x := res.Extras.Merc
	if x == nil {
		return out // present=false and not dead: no merc
	}
	out.Owned = true
	out.Alive = !x.Dead
	if res.Report.Has("merc.class") {
		out.Class = d2.FindMerc(res.Snap).Class
	}
	if out.Alive && res.Report.Has("merc.life") {
		out.LifePct = max(d2.FindMerc(res.Snap).LifePct, 1)
	}
	if sh := res.Snap.Merc; sh != nil {
		// The fork's merc gear patch (V offline on the fixtures, U live): his own level and stats, what he wears.
		out.Level, out.Str, out.Dex, out.StatsKnown = sh.Level, sh.Str, sh.Dex, true
		out.GearKnown = sh.GearKnown
		for _, u := range sh.Gear {
			if u.Item == nil {
				continue
			}
			slot, ok := mercSlot[u.Item.Body]
			if !ok {
				continue
			}
			ex := res.Extras.Merc.Gear[u.ID]
			out.Gear[slot] = &merc.Item{Name: ex.Name, Base: ex.Code, Sockets: max(ex.Sockets, 0), Ethereal: u.Item.Ethereal(),
				Identified: u.Item.Identified(), Broken: ex.MaxDur > 0 && ex.Dur == 0, W: ex.W, H: ex.H}
		}
	}
	return out
}

// mercSlot maps the d2s body location of a merc's worn item to a merc.Slot: 1 head, 3 torso, 4 right hand, 5 left hand
// (V d2d source tests/test_d2s.cpp asserts these four; which hand holds a shield is S).
var mercSlot = map[int]merc.Slot{d2.BodyHead: merc.SlotHelm, d2.BodyTorso: merc.SlotArmor, d2.BodyRHand: merc.SlotWeapon, d2.BodyLHand: merc.SlotShield}

// Stat is one item stat as the game's ItemStatCost carries it: id, param (skill id for auras, skill<<6|level for the
// skill-on-attack and skill-on-hit stats) and value. The d2d dump does not list item stats today (V: dumpItemIn in
// internal/d2dsrc/items.go reads only code, quality, flags, size, durability, sockets and the name; the merc fixtures
// carry no stat list), so FromResult cannot call FillScore yet; it is the filler for the day a stat source exists.
type Stat struct{ ID, Param, Value int }

// Stat ids and skill ids below are V against itemstatcost.txt and skills.txt of the 1.14d tables (the table extract
// under the lab's drills/tables). The skill-on-attack params are the exact ones DynamicTiers.js:76-86 reads (skill<<6|level:
// 4225 = Amplify Damage 1, 4238 = Amplify Damage 14, 5583 = Decrepify 15, 5631 = Decrepify 63).
const (
	statStr, statDex, statAR                = 0, 2, 19
	statSecMin, statSecMax                  = 23, 24
	statResFire, statResLight               = 39, 41
	statResCold, statResPoison              = 43, 45
	statEleFirst, statEleLast               = 48, 55
	statPoisonMin                           = 57
	statLifeLeech, statRegen                = 60, 74
	statIAS, statFHR                        = 93, 99
	statAllSkills                           = 127
	statOpenWounds, statCrushing            = 135, 136
	statAura                                = 151
	statOnAttack, statOnHit, statOnGet      = 195, 198, 201
	skillAmplify, skillDecrepify, skillFade = 66, 87, 267
	skillMeditation, skillConviction        = 120, 123
)

// noCurseScore: the classes for which SoloPlay does not score the on-attack/on-strike curses (their own curses
// cover it; DynamicTiers.js:89). Data keyed by class, not a class check at the call site.
var noCurseScore = map[d2.Class]bool{d2.Sorceress: true, d2.Necromancer: true, d2.Assassin: true}

// FillScore sets every SoloPlay merc score field of it from its stats for a hero of the given class. Stats not listed
// leave the field 0. Not filled: RunewordBase (needs the wanted-runeword list, which lives in the bot's plan data, and
// the item's quality and class id, which merc.Item does not carry); Defense, DmgMin/Max, Life, Res and the requirements
// keep whatever the caller set. U: the Fade rule (reference matches the Treachery prefix; here the stat is the
// skill-on-get-hit with skill Fade, which is what Treachery grants).
func FillScore(it *merc.Item, stats []Stat, class d2.Class) {
	ele := 0.0
	for _, s := range stats {
		switch {
		case s.ID == statStr:
			it.Str += s.Value
		case s.ID == statDex:
			it.Dex += s.Value
		case s.ID == statAR:
			it.AttackRating += s.Value
		case s.ID == statSecMin:
			it.SecDmgMin += s.Value
		case s.ID == statSecMax:
			it.SecDmgMax += s.Value
		case s.ID == statResFire:
			it.ResFire += s.Value
		case s.ID == statResLight:
			it.ResLight += s.Value
		case s.ID == statResCold:
			it.ResCold += s.Value
		case s.ID == statResPoison:
			it.ResPoison += s.Value
		case s.ID >= statEleFirst && s.ID <= statEleLast:
			ele += float64(s.Value)
		case s.ID == statPoisonMin:
			ele += float64(s.Value) * 125 / 512
		case s.ID == statLifeLeech:
			it.LifeLeech += s.Value
		case s.ID == statRegen:
			it.Regen += s.Value
		case s.ID == statIAS:
			it.IAS += s.Value
		case s.ID == statFHR:
			it.FHR += s.Value
		case s.ID == statAllSkills:
			it.AllSkills += s.Value
		case s.ID == statOpenWounds:
			it.OpenWounds += s.Value
		case s.ID == statCrushing:
			it.CrushingBlow += s.Value
		case s.ID == statAura && s.Param == skillConviction:
			it.AuraConviction += s.Value
		case s.ID == statAura && s.Param == skillMeditation:
			it.AuraMeditation += s.Value
		case s.ID == statOnGet && s.Param>>6 == skillFade:
			it.AuraFade += s.Value
		case s.ID == statOnAttack:
			amp, dec := curseParam(s.Param)
			if amp {
				it.AmplifyAttack += s.Value
			}
			if dec {
				it.DecrepifyAttack += s.Value
			}
		case s.ID == statOnHit:
			amp, dec := curseParam(s.Param)
			if amp {
				it.AmplifyStrike += s.Value
			}
			if dec {
				it.DecrepifyStrike += s.Value
			}
		}
	}
	it.EleDmg = int(ele) // the reference sums fractional poison; whole points
	if noCurseScore[class] {
		it.AmplifyAttack, it.DecrepifyAttack, it.AmplifyStrike, it.DecrepifyStrike = 0, 0, 0, 0
	}
}

// curseParam: the exact skill-on-attack params the reference scores (Amplify Damage 1 and 14, Decrepify 15 and 63).
func curseParam(p int) (amp, dec bool) {
	return p == skillAmplify<<6|14 || p == skillAmplify<<6|1, p == skillDecrepify<<6|15 || p == skillDecrepify<<6|63
}
