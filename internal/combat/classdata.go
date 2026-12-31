package combat

import (
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/delivery"
)

// The skill model and the per-class attack profiles are data, not code (docs/combat.md "Class profiles"):
// classdata/skills.json says how each skill is aimed (kind, hand, reach, hold), classdata/profiles.json says which
// skills a class attacks with per level band, which aura it keeps up and which F-keys it uses. Mana, level and
// prerequisites come from skills.txt through the Catalog. Tags: the Sorceress rows are the former skillTable
// (VERIFIED LIVE for Fire Bolt); every other row is U (Kolbot ranges and skills.txt, not exercised live) except
// the Paladin Zeal/Holy Fire melee loop (V, docs/classes/smoke-paladin.md).

//go:embed classdata/*.json
var classFS embed.FS

// Hand says which mouse button uses the skill. Hotkeys always select the RIGHT skill; the left skill is chosen in
// the left popup (bindleft.go).
type Hand int

const (
	HandRight Hand = iota
	HandLeft
)

func (h Hand) String() string { return [...]string{"right", "left"}[h] }

type skillJSON struct {
	Name         string               `json:"name"`
	Kind         string               `json:"kind"`
	Range        int                  `json:"range"`
	Hand         string               `json:"hand"`
	Hold         bool                 `json:"hold"`         // the button is held on the target (Zeal's chain, Whirlwind)
	RangeByLevel *delivery.RangeScale `json:"rangeByLevel"` // reach grows with the skill level
	// Blocked: known broken on the d2d build or not castable by the bot (capability table, card blockedtier).
	Blocked bool `json:"blocked"`
}

// AuraPref is one entry of an aura ladder. Elem is the damage type the aura adds: it is skipped against targets
// immune to it (Holy Fire vs fire immune falls back to Might).
type AuraPref struct {
	Name string `json:"name"`
	Elem string `json:"elem"`
	// RestLifePct > 0 makes this a resting aura (Prayer): wanted only while resting with life below this percent and
	// no monster adjacent; in a fight it is the last resort when no other aura is known.
	RestLifePct int `json:"restLifePct"`
	// FightLifePct > 0 also wants the aura IN a fight, once life is below this percent and the belt holds MaxPotions or
	// fewer healing potions (Prayer heals and the merc heals under it): the potions that would carry the fight are gone.
	// Once on it stays until life is fightAuraHysteresis points above, so the pick does not flip each tick.
	FightLifePct int `json:"fightLifePct"`
	MaxPotions   int `json:"maxPotions"`
	// NeedsCrowd marks an area aura that only pays against a pack (Holy Fire, 1.75 dps per monster at level 4 against
	// Might's +40 percent on every swing): wanted only with combat.holyFireMinMonsters hostiles close.
	NeedsCrowd bool `json:"needsCrowd"`
	// RestManaPct > 0 also wants a resting aura while resting with mana below this percent (Redemption: Kolbot checks
	// life or mana under 50 percent after a clear). MinCorpses > 0 wants at least that many corpses near the hero
	// (Redemption needs bodies to feed on). Both only apply to a resting aura.
	RestManaPct int `json:"restManaPct,omitempty"`
	MinCorpses  int `json:"minCorpses,omitempty"`
	// Travel marks the aura worn while walking between fights (Vigor: faster run, Kolbot Config.Vigor): wanted only with
	// no target, not resting and no fight in the last auraHold. The next fight tick puts the fighting aura back.
	Travel bool `json:"travel,omitempty"`
	// WhenPoisoned wants the aura (Cleansing) while the hero is poisoned and no target is near.
	WhenPoisoned bool `json:"whenPoisoned,omitempty"`
}

// Band is a level band of a profile: the first band that is reached and whose Requires skill is known wins.
type Band struct {
	MinLevel int        `json:"minLevel"`
	Requires string     `json:"requires"`
	Attack   []string   `json:"attack"`
	Aura     []AuraPref `json:"aura"`
	// When holds the conditions of attack entries written as {"skill", "when"} (card slotwhen), by skill name; an entry
	// written as a plain name has none and is offered against every target as before.
	When map[string]delivery.AttackWhen `json:"-"`
}

// MeleeParams are the knobs of a melee profile (positioning and the left-hand loop).
type MeleeParams struct {
	Reach           int `json:"reach"`           // approach to this many subtiles before attacking
	HoldMs          int `json:"holdMs"`          // how long the left button is held per attack tick (hold skills)
	RetreatLifePct  int `json:"retreatLifePct"`  // step back at or below this life percent
	Surround        int `json:"surround"`        // this many monsters within 3 subtiles count as surrounded
	SurroundLifePct int `json:"surroundLifePct"` // back out of a surround only below this life percent
	// BackOff selects when the low-life retreat step is issued: "" = whenever a hostile is within 8 (the old rule),
	// "contact" = not while a hostile is within ContactDist (the step cannot break contact with followers).
	BackOff     string  `json:"backOff,omitempty"`
	ContactDist float64 `json:"contactDist,omitempty"` // subtiles; 0 = 3.5
	ManaReserve int     `json:"manaReserve"`           // extra mana needed to switch TO a mana-costing left skill (hysteresis)
}

// EconomyParams: KeepPrimary stops the economy from replacing the first affordable, ready attack of the band with a
// cheaper lower-ranked one; BelowClvl limits that to character levels under it (0 = every level).
type EconomyParams struct {
	KeepPrimary bool `json:"keepPrimary"`
	BelowClvl   int  `json:"belowClvl,omitempty"`
}

// keepsPrimary says whether the economy must leave the primary attack alone at this character level.
func (p *Profile) keepsPrimary(clvl int) bool {
	e := p.Economy
	return e != nil && e.KeepPrimary && (e.BelowClvl == 0 || clvl < e.BelowClvl)
}

// Profile is the combat profile of a class (and Sorceress build).
type Profile struct {
	Class string `json:"class"`
	Build string `json:"build"`
	// Default marks the profile an empty or class-only id resolves to (at most one per class, validateDefaults);
	// a class without a marked profile answers with its profile that has no build name.
	Default bool       `json:"default,omitempty"`
	Bands   []Band     `json:"bands"`
	Aura    []AuraPref `json:"aura"`
	// Avoid names attack skills the profile never ranks even when learned (a skill known broken on the d2d build in
	// use, docs/capabilities.md); the bands stay as the game plays them, so removing the entry restores the order.
	Avoid []string `json:"avoid"`
	// LifePrice names attack skills that cost life (Sacrifice: 8 percent of the damage dealt). They are offered only
	// while the life, potion and merc rules of Fighter.lifePriceOK allow it (combat.sacrificeMin*).
	LifePrice []string   `json:"lifePrice"`
	Buffs     [][]string `json:"buffs"`
	// BuffLevels gate buff group members by the skill's effective level (buffbylevel.go); empty = list order alone.
	BuffLevels []BuffLevelRow    `json:"buffLevels,omitempty"`
	Layout     map[string]string `json:"layout"`
	Melee      *MeleeParams      `json:"melee"`
	// Economy tunes how the mana economy (resource.AttackChoice: cheapest cast below economyManaPct) treats the band;
	// nil is today's economy.
	Economy *EconomyParams `json:"economy,omitempty"`
	// Commit is the target commitment block (commit.go); nil keeps the old ranking.
	Commit *CommitParams `json:"commit,omitempty"`
	// Necro is the summon, curse and golem data of a Necromancer profile (card necro4): required on every
	// necromancer profile, rejected on any other class (validateNecro).
	Necro *NecroParams `json:"necro"`
	// Upkeep is the in-fight upkeep budget of the upkeep driver (upkeep.go); nil takes the defaults.
	Upkeep *UpkeepParams `json:"upkeep,omitempty"`
	// Marks are the mark driver's rows (mark.go); a Necromancer profile without them reads its curse rules.
	Marks []MarkRule `json:"marks,omitempty"`
	// Minions is the minion driver's groups (minions.go); nil on a Necromancer derives them from the necro block.
	Minions *MinionParams `json:"minions,omitempty"`
	// Stance is the army stance (stance.go); nil keeps the hero where the fight puts it.
	Stance *ArmyStance `json:"stance,omitempty"`
	// Moves are the move rows (move.go): Teleport hops, Charge and Leap Attack gap closers.
	Moves []MoveRule `json:"moves,omitempty"`
	// HammerSpots are the standing spots of an area skill around its target (hammerspot.go); empty = none.
	HammerSpots []SpotRule `json:"hammerSpots,omitempty"`
	// EscapeCC are the crowd control rows cast once before a crowd-pinned town portal (escapecc.go); empty = none.
	EscapeCC []EscapeCCRule `json:"escapeCC,omitempty"`
	// Presses are the press rows of held skills (press.go); a held skill without a row uses Melee.HoldMs.
	Presses []PressRule `json:"presses,omitempty"`
	// Aims are the point aim rows (aim.go); a point skill without a row is cast at its target's cell.
	Aims []AimRule `json:"aims,omitempty"`
	// Traps is the trap driver's ladder (trap.go): the trap skills it lays, in tie-break order for equal levels. A
	// trap is never a band attack (the driver lays it, the band fills the time between); empty = the driver is idle.
	Traps []string `json:"traps,omitempty"`
	// CorpseAims are the corpse aim rows (aimcorpse.go); a corpse skill without a row takes the corpse its caller always did.
	CorpseAims []CorpseAim `json:"corpseAims,omitempty"`
	// Recasts are the recast rows (recast.go): the shortest time between two casts of an attack skill; no row = the
	// cooldown of skills.txt only.
	Recasts []RecastRule `json:"recasts,omitempty"`
	// SkillRows are the per-skill rows (skillrows.go): target filter, no-walk, hold-off from exploders, worn-item check, buff margin.
	SkillRows []SkillRow `json:"skillRows,omitempty"`
	// Safety overrides the crowd numbers of the survival ladder for this profile (safetyrule.go); nil = the knobs alone.
	Safety *SafetyRule `json:"safety,omitempty"`
	// Slots are the opener, crowd and fallback rows (rotation.go, card slotwhen); a profile without a row plays none of them.
	Slots []SlotRow `json:"slots,omitempty"`
	// Drink overrides the life and mana potion lines for this profile (drinkrule.go); nil = the knobs alone.
	Drink *DrinkRule `json:"drink,omitempty"`
}

// NecroParams is the upkeep data of a Necromancer profile; combat/necro.go holds no skill name.
type NecroParams struct {
	// Golems in preference order; the first learned and affordable one is raised when no golem stands. Both
	// spellings of a skill are listed where the catalog name is U (skills.txt "FireGolem", display "Fire Golem").
	Golems []string `json:"golems"`
	// Summons in raise order. Kind picks the census column and the corpse (revive takes the strongest corpse);
	// Max caps the wanted count (the wish is min(skill level, Max); the real cap is found by evidence).
	Summons []SummonRule `json:"summons"`
	// Curses in priority order; the first whose When holds for the target and that is learned, bound and
	// affordable is cast. A rule with no When is recognised as a curse (never cast at the own feet) but not cast.
	Curses []CurseRule `json:"curses"`
	// Explosion names the corpse-detonating skill ("" = none). It runs only when no summon wants the corpse.
	Explosion string `json:"explosion"`
	// Rules are the reach and memory numbers of the upkeep (corpse and curse distances, curse cast memory). A zero field
	// reads the package default, so a profile only lists what it changes; Source says where each number comes from
	// (V live, S read, U guess), required whenever a field is set.
	Rules NecroRules `json:"rules"`
}

// NecroRules are the numbers the upkeep used to carry as constants. Today's values are the defaults (necro.go).
type NecroRules struct {
	SummonReach  int    `json:"summonReach"`  // subtiles within which a raise needs no walk
	CorpseSearch int    `json:"corpseSearch"` // KeepSummons walks to a corpse at most this far
	CurseRange   int    `json:"curseRange"`   // farthest curse target
	CurseLifeSec int    `json:"curseLifeSec"` // cast memory when the curse state is not readable
	CurseCover   int    `json:"curseCover"`   // a unit this close to a recent cast counts as cursed
	Source       string `json:"source"`
}

func rule(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

func (n *NecroParams) summonReach() float64 { return float64(rule(n.Rules.SummonReach, summonReach)) }
func (n *NecroParams) corpseSearch() float64 {
	return float64(rule(n.Rules.CorpseSearch, corpseSearch))
}
func (n *NecroParams) curseRange() float64 { return float64(rule(n.Rules.CurseRange, curseRange)) }
func (n *NecroParams) curseCover() float64 { return float64(rule(n.Rules.CurseCover, curseCover)) }
func (n *NecroParams) curseLife() time.Duration {
	return time.Duration(rule(n.Rules.CurseLifeSec, curseLifeSec)) * time.Second
}

// SummonRule is one upkeep entry.
type SummonRule struct {
	Name string `json:"name"`
	Kind string `json:"kind"` // skeleton, mage or revive
	Max  int    `json:"max"`
	// Curve is how the wanted count follows the skill level: "" = one per level up to Max; "step3" = one per level
	// below level 4, then level/3 + 2 (S: Kolbot's count of Raise Skeleton and Raise Skeletal Mage, SkillData.js:402
	// and 480). Max stays the upper bound.
	Curve string `json:"curve,omitempty"`
	// Source says where Max comes from: V (read live), S (read in data or code) or U (a guess). Required.
	Source string `json:"source"`
}

// CurseRule is one curse. State is the monster state number the curse sets (0: not known, the cast memory stands
// in). When: "magicResist" (target resists magic strongly and physical not), "eliteOrBoss", "any" or "" (never).
type CurseRule struct {
	Name  string `json:"name"`
	State int    `json:"state"`
	When  string `json:"when"`
}

// validateNecro checks the necro blocks at load time: an error names the profile and the field.
func validateNecro(ps []Profile) error {
	for _, p := range ps {
		n := p.Necro
		if p.Class != "necromancer" {
			if n != nil {
				return fmt.Errorf("profile %q: necro block on class %q", p.ProfileID(), p.Class)
			}
			continue
		}
		if n == nil {
			return fmt.Errorf("profile %q: necromancer profile without a necro block", p.ProfileID())
		}
		if len(n.Golems) == 0 /* explosion may be empty */ || len(n.Summons) == 0 || len(n.Curses) == 0 {
			return fmt.Errorf("profile %q: necro golems, summons and curses must not be empty", p.ProfileID())
		}
		for _, s := range n.Summons {
			if s.Name == "" || s.Max < 1 || !validCurve(s.Curve) || (s.Kind != "skeleton" && s.Kind != "mage" && s.Kind != "revive") {
				return fmt.Errorf("profile %q: bad summon rule %+v", p.ProfileID(), s)
			}
			if !validSource(s.Source) {
				return fmt.Errorf("profile %q: summon %q: max %d has no source tag (start with V, S or U)", p.ProfileID(), s.Name, s.Max)
			}
		}
		if r := n.Rules; (r.SummonReach|r.CorpseSearch|r.CurseRange|r.CurseLifeSec|r.CurseCover) != 0 && !validSource(r.Source) {
			return fmt.Errorf("profile %q: necro rules set without a source tag (start with V, S or U)", p.ProfileID())
		}
		for _, c := range n.Curses {
			switch c.When {
			case "", "any", "eliteOrBoss", "magicResist":
			default:
				return fmt.Errorf("profile %q: curse %q has unknown when %q", p.ProfileID(), c.Name, c.When)
			}
			if c.Name == "" {
				return fmt.Errorf("profile %q: curse rule without a name", p.ProfileID())
			}
		}
	}
	return nil
}

// validSource: a number of the necro block names how it is known, first word V, S or U.
func validSource(s string) bool {
	return strings.HasPrefix(s, "V ") || strings.HasPrefix(s, "S ") || strings.HasPrefix(s, "U ") || s == "V" || s == "S" || s == "U"
}

// necroParams is the necro block of the profile in use; an error names the class or profile that has none.
func (f *Fighter) necroParams(p *d2.Player) (*NecroParams, error) {
	pr, err := SelectProfileChecked(p, f.cat, f.Build)
	if err != nil {
		return nil, err
	}
	if pr.Necro == nil {
		return nil, fmt.Errorf("combat: profile %q has no necro block (class %d)", pr.ProfileID(), int(p.Class))
	}
	return pr.Necro, nil
}

// curseSet is every curse name of the block (recognised, whether cast or not).
func (n *NecroParams) curseSet() map[string]bool {
	m := map[string]bool{}
	for _, c := range n.Curses {
		m[c.Name] = true
	}
	return m
}

// curseState is the state number of a curse (0: unknown).
func (n *NecroParams) curseState(name string) int {
	for _, c := range n.Curses {
		if c.Name == name {
			return c.State
		}
	}
	return 0
}

type classData struct {
	skills   map[string]skillMeta
	profiles []Profile
	names    map[string]bool // every skill name some profile mentions
	unbound  map[string]bool // default hand skills that need no hotkey (classdata/basic.json)
	blocked  map[string]bool // skills no list plays (Blocked)
}

var (
	classOnce sync.Once
	classDB   classData
)

func loadClassData() *classData {
	classOnce.Do(func() {
		var sk struct{ Skills []skillJSON }
		var pr struct{ Profiles []Profile }
		for name, v := range map[string]any{"classdata/skills.json": &sk, "classdata/profiles.json": &pr} {
			b, err := classFS.ReadFile(name)
			if err == nil {
				err = json.Unmarshal(b, v)
			}
			if err != nil {
				panic(fmt.Sprintf("combat: %s: %v", name, err))
			}
		}
		var bs struct{ Unbound []string }
		b, err := classFS.ReadFile("classdata/basic.json")
		if err == nil {
			err = json.Unmarshal(b, &bs)
		}
		if err != nil {
			panic(fmt.Sprintf("combat: classdata/basic.json: %v", err))
		}
		classDB.unbound = map[string]bool{}
		for _, n := range bs.Unbound {
			classDB.unbound[n] = true
		}
		classDB.skills = map[string]skillMeta{}
		classDB.blocked = map[string]bool{}
		for _, s := range sk.Skills {
			if s.Blocked {
				classDB.blocked[s.Name] = true
			}
			classDB.skills[s.Name] = skillMeta{Kind: kindOf(s.Kind), Range: s.Range, Hand: handOf(s.Hand), Hold: s.Hold, RangeByLevel: s.RangeByLevel}
		}
		if err := validateSafety(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateDefaults(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateDrink(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateBuffLevels(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateMarks(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateNecro(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateMinions(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateStance(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateMoves(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateSpots(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateEscapeCC(pr.Profiles); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validatePresses(pr.Profiles, classDB.skills); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateAims(pr.Profiles, classDB.skills); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateCorpseAims(pr.Profiles, classDB.skills); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateSkillRows(pr.Profiles, classDB.skills); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateSlots(pr.Profiles, classDB.skills); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		if err := validateRecasts(pr.Profiles, classDB.skills); err != nil {
			panic("combat: classdata/profiles.json: " + err.Error())
		}
		classDB.profiles = pr.Profiles
		classDB.names = map[string]bool{}
		for _, p := range pr.Profiles {
			for _, b := range p.Bands {
				for _, n := range b.Attack {
					classDB.names[n] = true
				}
				for _, a := range b.Aura {
					classDB.names[a.Name] = true
				}
			}
			for _, a := range p.Aura {
				classDB.names[a.Name] = true
			}
			for _, g := range p.Buffs {
				for _, n := range g {
					classDB.names[n] = true
				}
			}
			for n := range p.Layout {
				classDB.names[n] = true
			}
			for _, r := range p.Marks {
				classDB.names[r.Name] = true
			}
			for _, r := range p.Moves {
				classDB.names[r.Name] = true
			}
		}
	})
	return &classDB
}

func kindOf(s string) SkillKind {
	switch strings.ToLower(s) {
	case "bolt":
		return KindBolt
	case "ground":
		return KindGround
	case "self":
		return KindSelf
	case "buff":
		return KindBuff
	case "melee":
		return KindMelee
	case "aura":
		return KindAura
	case "summon":
		return KindSummon
	case "charged":
		return KindCharged
	}
	panic("combat: unknown skill kind " + s)
}

func handOf(s string) Hand {
	if strings.EqualFold(s, "left") {
		return HandLeft
	}
	return HandRight
}

// defaultMeleeRange is the reach of a melee skill whose range the table does not give (subtiles; UNVERIFIED).
const defaultMeleeRange = 7

// deriveMeta classifies a skill from skills.txt alone, for skills a profile names but skills.json lacks.
func deriveMeta(s *data.Skill) (skillMeta, bool) {
	switch {
	case s.Passive:
		return skillMeta{}, false
	case s.Aura:
		return skillMeta{Kind: KindAura}, true
	case s.Summon != "":
		return skillMeta{Kind: KindSummon}, true
	}
	hand := HandRight
	if s.LeftSkill {
		hand = HandLeft
	}
	switch strings.ToLower(s.Range) {
	case "h2h":
		return skillMeta{Kind: KindMelee, Range: defaultMeleeRange, Hand: hand}, true
	case "rng", "both":
		if s.Missile != "" {
			return skillMeta{Kind: KindBolt, Range: 20, Hand: hand}, true
		}
		return skillMeta{Kind: KindGround, Range: 20, Hand: hand}, true
	}
	return skillMeta{Kind: KindBuff}, true
}

func classKey(c d2.Class) string { return strings.ToLower(c.String()) }

// ProfileID is the full id of a profile: "paladin", "sorceress/lightning".
func (p *Profile) ProfileID() string {
	if p.Build == "" {
		return p.Class
	}
	return p.Class + "/" + p.Build
}

// LookupProfile finds the profile of a class by build id. id is "" (the class default), a bare build name
// ("lightning"), or a full id ("sorceress/lightning"). A class whose only profile has no build name also answers
// "blizzard" and "lightning", the two ids every caller used to pass whatever the class. An unknown class or id is an error, never the Sorceress.
func LookupProfile(c d2.Class, id Build) (*Profile, error) {
	db := loadClassData()
	key := classKey(c)
	want := strings.TrimPrefix(string(id), key+"/")
	if want == key {
		want = ""
	}
	known := false
	var unnamed *Profile // the profile without a build name: the legacy answer for "blizzard" and "lightning"
	for i := range db.profiles {
		p := &db.profiles[i]
		if p.Class != key {
			continue
		}
		known = true
		if want == "" && p.Default {
			return p, nil
		}
		if p.Build == "" && unnamed == nil {
			unnamed = p
		}
		if want != "" && p.Build == want {
			return p, nil
		}
	}
	if !known {
		return nil, fmt.Errorf("combat: no profile for class %q", key)
	}
	if unnamed != nil && (want == "" || want == string(BuildBlizzard) || want == string(BuildLightning) || id == Build(key)) {
		return unnamed, nil
	}
	return nil, fmt.Errorf("combat: class %q has no profile %q", key, id)
}

// ProfileFor is LookupProfile for callers that pass a known class and id (tests, the Sorceress helpers). It
// panics on an unknown one: the production paths call LookupProfile and handle the error.
func ProfileFor(c d2.Class, b Build) *Profile {
	p, err := LookupProfile(c, b)
	if err != nil {
		panic(err)
	}
	return p
}

// Profiles lists every profile (tests, docs).
func Profiles() []Profile { return loadClassData().profiles }

// band picks the active band.
func (p *Profile) band(clvl int, known func(string) bool) *Band {
	for i := range p.Bands {
		b := &p.Bands[i]
		if clvl >= b.MinLevel && (b.Requires == "" || known(b.Requires)) {
			return b
		}
	}
	return nil
}

// Blocked reports whether the capability table blocks the skill (card blockedtier): no profile list plays it, the
// way an Avoid entry drops it, and a move row refuses it.
func Blocked(skill string) bool { return loadClassData().blocked[skill] }

// skips says whether a profile list leaves the skill out silently: on the profile's Avoid list or blocked.
func (p *Profile) skips(n string) bool { return slices.Contains(p.Avoid, n) || Blocked(n) }

// AttackNames is the preference list of attack skill names at a character level.
func (p *Profile) AttackNames(clvl int, known func(string) bool) []string {
	b := p.band(clvl, known)
	if b == nil {
		return nil
	}
	out := make([]string, 0, len(b.Attack))
	for _, n := range b.Attack {
		if !p.skips(n) {
			out = append(out, n)
		}
	}
	return out
}

// AuraLadder is the aura preference list of the active band (the profile's list when the band has none).
func (p *Profile) AuraLadder(clvl int, known func(string) bool) []AuraPref {
	if b := p.band(clvl, known); b != nil && len(b.Aura) > 0 {
		return b.Aura
	}
	return p.Aura
}

// MeleeClass reports whether the profile fights in melee with the left hand.
func (p *Profile) MeleeClass() bool { return p != nil && p.Melee != nil }

// classOfSkills guesses the class code from the character's skills (skills.txt charclass), "" without evidence.
func classOfSkills(p *d2.Player, cat Catalog) string {
	n := map[string]int{}
	for _, sk := range p.Skills {
		if def := cat.Skill(sk.ID); def != nil && def.Class != "" && sk.Effective() > 0 {
			n[def.Class]++
		}
	}
	best, bc := "", 0
	for c, k := range n {
		if k > bc {
			best, bc = c, k
		}
	}
	return best
}

var classByCode = map[string]d2.Class{"ama": d2.Amazon, "sor": d2.Sorceress, "nec": d2.Necromancer, "pal": d2.Paladin,
	"bar": d2.Barbarian, "dru": d2.Druid, "ass": d2.Assassin}

// SelectProfile picks the profile for a character: the class the skills belong to when skills.txt says so (a
// misread class byte must not send a Paladin into the Sorceress loop), else the Player.Class one; if that profile
// uses none of the character's skills, the profile that uses the most of them (ties: the Sorceress).
// SelectProfileChecked is the strict form: an unknown class or profile id is an error (the profile is nil then).
func SelectProfileChecked(p *d2.Player, cat Catalog, b Build) (*Profile, error) {
	class := p.Class
	if c, ok := classByCode[classOfSkills(p, cat)]; ok {
		class = c
	}
	pr, err := LookupProfile(class, b)
	if err != nil {
		return nil, err
	}
	known := KnownSkills(p, cat, nil)
	score := func(pr *Profile) int {
		n := 0
		for name := range known {
			if name != "Attack" && profileUses(pr, name) {
				n++
			}
		}
		return n
	}
	if score(pr) > 0 {
		return pr, nil
	}
	best, bs := pr, 0
	for _, c := range []d2.Class{d2.Sorceress, d2.Paladin, d2.Amazon, d2.Necromancer, d2.Barbarian, d2.Druid, d2.Assassin} {
		cand, err := LookupProfile(c, b)
		if err != nil {
			cand, err = LookupProfile(c, "") // the id belongs to another class: that class's default
		}
		if err != nil {
			continue
		}
		if s := score(cand); s > bs {
			best, bs = cand, s
		}
	}
	return best, nil
}

var loggedSelectErr sync.Map

// SelectProfile is SelectProfileChecked with one retry: a profile id the class does not have is logged loudly (once
// per message) and the character gets the default profile of ITS OWN class. A class with no profile at all is an
// error that names the class; there is no fallback to another class (builds are data, AGENTS.md).
func SelectProfile(p *d2.Player, cat Catalog, b Build) (*Profile, error) {
	pr, err := SelectProfileChecked(p, cat, b)
	if err == nil {
		return pr, nil
	}
	if _, seen := loggedSelectErr.LoadOrStore(err.Error(), true); !seen { // once per message: this runs every tick
		slog.Error("combat: profile selection failed", "err", err, "class", p.Class.String(), "build", string(b))
	}
	if b != "" {
		if pr, err2 := SelectProfileChecked(p, cat, ""); err2 == nil {
			return pr, nil
		}
	}
	return nil, fmt.Errorf("no combat profile for class %s (id %d), build %q: %w", p.Class, int(p.Class), string(b), err)
}

func profileUses(p *Profile, name string) bool {
	for _, b := range p.Bands {
		for _, n := range b.Attack {
			if n == name {
				return true
			}
		}
	}
	for _, g := range p.Buffs {
		for _, n := range g {
			if n == name {
				return true
			}
		}
	}
	for _, a := range p.Aura {
		if a.Name == name {
			return true
		}
	}
	_, ok := p.Layout[name]
	return ok
}

// NeedsNoHotkey reports whether a skill is a default hand skill (the plain weapon swing) that the game gives every
// hero without a skill row to bind; the hotkey map leaves it out (data: classdata/basic.json).
func NeedsNoHotkey(name string) bool { return loadClassData().unbound[name] }

// validateDefaults rejects a class with two profiles marked default.
func validateDefaults(ps []Profile) error {
	seen := map[string]string{}
	for _, p := range ps {
		if !p.Default {
			continue
		}
		if prev, dup := seen[p.Class]; dup {
			return fmt.Errorf("class %q has two default profiles: %q and %q", p.Class, prev, p.Build)
		}
		seen[p.Class] = p.Build
	}
	return nil
}
