package leveler

import (
	"errors"
	"fmt"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/gear"
	"d2lod-bot/internal/gearscore"
	"d2lod-bot/internal/power"
)

// The derived gear score of leveler.gearScore 2 (card gswire, study docs/probes/gswire-study-2026-12-23.md section 4).
// levelerModels is the one data source of the three model interfaces of internal/gearscore (skills, rates, mana) read
// from internal/power's skill data, the game tables in internal/data and gearscore's manadata.json; the margin
// provider is powerMargin (gearmargin.go), passed in. A missing class, skill or table is an error naming it, never a
// default class (AGENTS.md, build flexibility).

// The mana plan numbers: the stretch of play the mana has to last, the kills in it and the mana potions carried into
// it. U: assumptions (the same the gearscore tests use, internal/gearscore/SOURCES.md), not read from game files.
const (
	derivedWindowSeconds = 60.0
	derivedKills         = 20
	derivedPotions       = 4
	derivedPotionTier    = "mp3" // misc.txt tier of the potions carried (U)
)

type levelerModels struct {
	sd        *power.SkillData
	db        *data.DB
	md        *gearscore.ManaData
	tier      string
	weaponAvg float64 // average damage of the worn weapon, for weapon skills
	wclass    string  // animation weapon class of the worn weapon ("1HS"); "" is the model default
	wsm       int
}

var (
	_ gearscore.SkillModel = (*levelerModels)(nil)
	_ gearscore.RateModel  = (*levelerModels)(nil)
	_ gearscore.ManaModel  = (*levelerModels)(nil)
)

func newLevelerModels(db *data.DB) (*levelerModels, error) {
	if db == nil {
		return nil, errors.New("leveler: derived gear score: no game data")
	}
	sd, err := power.LoadSkillData()
	if err != nil {
		return nil, fmt.Errorf("leveler: derived gear score: skill data: %w", err)
	}
	md, err := gearscore.DefaultManaData()
	if err != nil {
		return nil, fmt.Errorf("leveler: derived gear score: %w", err)
	}
	return &levelerModels{sd: sd, db: db, md: md, tier: derivedPotionTier}, nil
}

func (m *levelerModels) class(name string) (*data.CharClass, error) {
	c := m.db.ClassByName(name)
	for _, cc := range m.db.Classes { // gearscore hands over the class code ("sor") as well as the name
		if c == nil && strings.EqualFold(cc.Code, name) {
			c = cc
		}
	}
	if c == nil {
		return nil, fmt.Errorf("leveler: derived gear score: unknown class %q in charstats", name)
	}
	return c, nil
}

func (m *levelerModels) skill(class, name string) (*data.Skill, error) {
	if _, err := m.class(class); err != nil {
		return nil, err
	}
	s := m.db.SkillByName(name)
	if s == nil {
		return nil, fmt.Errorf("leveler: derived gear score: unknown skill %q (class %q)", name, class)
	}
	return s, nil
}

// Offence is the damage of one use (power.SkillData.Estimate PerUse). A weapon skill with no weapon read, or a skill
// the data gives no damage, is ErrNoDamage.
func (m *levelerModels) Offence(class, skill string, level int, synergyPoints float64) (float64, error) {
	if _, err := m.sd.Skill(skill); err != nil {
		// a skill of the game that the damage data does not list (an aura, a buff, a passive) deals no damage in it
		if _, e2 := m.skill(class, skill); e2 != nil {
			return 0, e2
		}
		return 0, fmt.Errorf("%w: %v", gearscore.ErrNoDamage, err)
	}
	o, err := m.sd.Estimate(class, power.Attack{Skill: skill, Level: level, SynergyPoints: synergyPoints, WeaponClass: m.wclass, WSM: m.wsm, WeaponAvg: m.weaponAvg})
	if err != nil {
		if strings.Contains(err.Error(), "deals no damage") {
			return 0, fmt.Errorf("%w: %v", gearscore.ErrNoDamage, err)
		}
		return 0, err
	}
	if o.PerUse <= 0 {
		return 0, fmt.Errorf("%w: skill %q needs a weapon average (none worn)", gearscore.ErrNoDamage, skill)
	}
	return o.PerUse, nil
}

func (m *levelerModels) Synergies(class, skill string) ([]string, error) {
	s, err := m.skill(class, skill)
	if err != nil {
		return nil, err
	}
	return s.Synergies(), nil
}

func (m *levelerModels) Tab(class, skill string) (int, error) {
	s, err := m.skill(class, skill)
	if err != nil {
		return 0, err
	}
	if s.Page < 1 || s.Page > 3 {
		return 0, fmt.Errorf("leveler: derived gear score: skill %q has no skill tab (page %d)", skill, s.Page)
	}
	return s.Page, nil
}

// Ticks composes the use time from the exported frame functions of power.SkillData (the rule of its Estimate: the
// larger of the animation and the skill's own delay).
func (m *levelerModels) Ticks(q gearscore.RateQuery) (int, string, error) {
	sk, err := m.sd.Skill(q.Skill)
	if err != nil {
		return 0, "", err
	}
	mode := sk.SeqTrans
	if mode == "" {
		mode = sk.Anim
	}
	wc := q.WeaponClass
	if wc == "" {
		wc = "1HS"
	}
	frames, err := m.sd.Frames(q.Class, mode, wc)
	if err != nil {
		return 0, "", err
	}
	var ticks int
	kind := gearscore.RateAttack
	switch sk.RateKind {
	case "cast":
		kind = gearscore.RateCast
		ticks = m.sd.CastTicks(frames, q.FCR, sk.Anim == "SQ")
	case "attack", "attack_sq":
		if ticks, err = m.sd.AttackTicks(frames, q.IAS, q.WSM); err != nil {
			return 0, "", err
		}
	default:
		return 0, "", fmt.Errorf("leveler: derived gear score: skill %q has rate kind %q", q.Skill, sk.RateKind)
	}
	if sk.DelayFrames != nil {
		ticks = max(ticks, int(*sk.DelayFrames))
	}
	return ticks, kind, nil
}

func (m *levelerModels) ManaPerUse(class, skill string, level int) (float64, error) {
	if _, err := m.class(class); err != nil {
		return 0, err
	}
	sk, err := m.sd.Skill(skill)
	if err != nil {
		return 0, err
	}
	if level < 1 || len(sk.Mana) == 0 {
		return 0, fmt.Errorf("leveler: derived gear score: skill %q has no mana row at level %d", skill, level)
	}
	return sk.Mana[min(level, len(sk.Mana))-1], nil
}

// Pool is the class start mana (the Int column of charstats.txt is the start energy and the start mana alike, S: equal
// to internal/reach's startMana for all seven classes) plus the quarter-point gains of charstats.txt (V, the formula
// of internal/reach Curve).
func (m *levelerModels) Pool(class string, charLevel, energyPoints int) (float64, error) {
	c, err := m.class(class)
	if err != nil {
		return 0, err
	}
	return float64(c.Int) + float64((charLevel-1)*c.ManaPerLevel+energyPoints*c.ManaPerEnergy)/4, nil
}

func (m *levelerModels) PerEnergy(class string) (float64, error) {
	c, err := m.class(class)
	if err != nil {
		return 0, err
	}
	return float64(c.ManaPerEnergy) / 4, nil
}

func (m *levelerModels) RegenPerSec(class string, pool float64) (float64, error) {
	if _, err := m.class(class); err != nil {
		return 0, err
	}
	return m.md.RegenPerSec(int(pool)), nil
}

func (m *levelerModels) PotionMana(class string) (float64, error) {
	return m.md.PotionMana(class, m.tier)
}

// derivedScorer scores items by the combined derived weights of one hero and build. The weights of the rate and mana
// terms depend on what the other slots give, so one gearscore.Derived is built per replaced slot.
type derivedScorer struct {
	l      *Leveler
	p      *d2.Player
	w      *gearscore.Weights
	gb     heroBuild
	eq     map[int]Cand
	m      *levelerModels
	plan   gearscore.DerivedPlan
	margin gearscore.MarginProvider
	bySlot map[int]*gearscore.Derived
}

// newDerivedScorer reads the build table and the worn weapon once. margin may be nil (SoloLeveling's defensive terms).
func (l *Leveler) newDerivedScorer(p *d2.Player, w *gearscore.Weights, gb heroBuild, eq map[int]Cand, margin gearscore.MarginProvider) (*derivedScorer, error) {
	m, err := newLevelerModels(l.e.Data)
	if err != nil {
		return nil, err
	}
	if l.builds == nil {
		return nil, errors.New("leveler: derived gear score: no build tables")
	}
	b, err := l.buildFor(p)
	if err != nil {
		return nil, fmt.Errorf("leveler: derived gear score: %w", err)
	}
	class := p.Class.String()
	pts, ene := map[string]int{}, 0
	for _, r := range b.Rows {
		for _, sp := range r.Skills {
			pts[sp.Skill] += sp.Points
		}
		if r.Clvl <= p.Level {
			ene += r.Attr[Ene]
		}
	}
	// The main attack at this level, when the gear package has a row for the table; otherwise the derivation picks the
	// damage skill with the most points.
	attack := ""
	if ma, err := gear.MainAttackAt(b.Name, p.Level); err == nil && pts[ma.Skill] > 0 {
		attack = ma.Skill
	}
	if w0, ok := eq[d2.BodyRHand]; ok {
		if it, ok := l.gearItem(w0, d2.BodyRHand, gb); ok && w0.Unit.Class >= 0 && w0.Unit.Class < len(l.e.Data.Items) {
			bi := l.e.Data.Items[w0.Unit.Class]
			m.weaponAvg, m.wclass, m.wsm = it.AvgDamage, strings.ToUpper(bi.WClass), bi.Speed
		}
	}
	if m.wclass == "" {
		m.wclass = "1HS"
	}
	sp := gearscore.SkillPlan{Class: class, Build: gb.id, Attack: attack, Points: pts}
	return &derivedScorer{l: l, p: p, w: w, gb: gb, eq: eq, m: m, margin: margin, bySlot: map[int]*gearscore.Derived{},
		plan: gearscore.DerivedPlan{
			Skill: sp,
			Rate:  gearscore.RatePlan{Class: class, Build: gb.id, Attack: attack, WeaponClass: m.wclass, WSM: m.wsm},
			Mana: gearscore.ManaPlan{Class: class, Build: gb.id, Attack: attack, CharLevel: p.Level, EnergyPts: ene,
				WindowSeconds: derivedWindowSeconds, Kills: derivedKills, ManaPotions: derivedPotions},
		}}, nil
}

// forSlot is the derived scorer for an item replacing the piece worn in slot: the worn rates and mana of the other
// slots go into the plan.
func (d *derivedScorer) forSlot(slot int) (*gearscore.Derived, error) {
	if dv, ok := d.bySlot[slot]; ok {
		return dv, nil
	}
	rp, mp := d.plan.Rate, d.plan.Mana
	for s, c := range d.eq {
		if s == slot {
			continue
		}
		if it, ok := d.l.gearItem(c, s, d.gb); ok {
			rp.HaveFCR += it.FCR
			rp.HaveIAS += it.IAS
			mp.HaveMana += it.Mana
			mp.HaveRecovery += it.ManaRegen
		}
	}
	rp.HaveFCR, rp.HaveIAS = max(rp.HaveFCR, 0), max(rp.HaveIAS, 0)
	mp.HaveMana, mp.HaveRecovery = max(mp.HaveMana, 0), max(mp.HaveRecovery, 0)
	plan := d.plan
	plan.Rate, plan.Mana = rp, mp
	dv, err := d.w.NewDerived(gearscore.DerivedModels{Skills: d.m, Rates: d.m, Mana: d.m}, plan, d.margin, false)
	if err != nil {
		return nil, err
	}
	d.bySlot[slot] = dv
	return dv, nil
}

// score is the derived worth of it in slot against replaced.
func (d *derivedScorer) score(slot int, it gearscore.Item, h gearscore.Hero, replaced *gearscore.Item) (gearscore.Result, error) {
	dv, err := d.forSlot(slot)
	if err != nil {
		return gearscore.Result{}, err
	}
	return dv.Score(it, h, replaced)
}
