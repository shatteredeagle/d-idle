package points

import (
	"fmt"
	"sort"
	"strings"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/plandata"
)

// The road (card planroad, build pages redesign 2026-12-07, problems 5, 7, 11): where the hero stands on its plan table,
// in plain words, for the plan band of every build page. The desk reads the table's rows (BuildInfo.Preview) and the
// hero; nothing here names a class, a skill or a table: skill names come from the rows, labels from the catalogue.
// A point the next row cannot take yet is HELD (owner rule 2026-12-07): it shows as held, it is never skipped, and a
// quest point that arrives late (Den of Evil) is not drift: it is just the next unspent point.

// Status codes of the plan band, with their words in RoadWords.
const (
	StatusOnPlan  = "on_plan"
	StatusHeld    = "held"
	StatusPaused  = "paused"
	StatusBlocked = "blocked"
	StatusOffPlan = "off_plan"
)

// Row states of the road.
const (
	RowDone    = "done"
	RowCurrent = "current" // the first row not finished: where the hero is
	RowHeld    = "held"
	RowAhead   = "ahead"
)

// RoadStatus is the one state of the hero against its plan, in words (never a table id).
type RoadStatus struct {
	Code   string `json:"code"`
	Label  string `json:"label"`
	Reason string `json:"reason"`
}

// RoadMeter is the position on the table: the hero's level, the row it is on (1-based, 0 before the first) and how many
// rows are done of how many.
type RoadMeter struct {
	Level int    `json:"level"`
	Row   int    `json:"row"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
	Text  string `json:"text"`
}

// RoadRow is one row of the table in player words.
type RoadRow struct {
	Clvl   int      `json:"clvl"`
	State  string   `json:"state"`
	Skills []string `json:"skills,omitempty"` // "Might +1"
	Stats  []string `json:"stats,omitempty"`  // "Strength +5"
	Text   string   `json:"text"`
}

// RoadNext is what the next point buys and at which level. Held is true when the point is in hand but cannot go in yet.
type RoadNext struct {
	Clvl   int      `json:"clvl"`
	Skills []string `json:"skills,omitempty"`
	Stats  []string `json:"stats,omitempty"`
	Held   bool     `json:"held"`
	Text   string   `json:"text"`
}

// RoadHandoff says who spends: "bot" while Auto-spend is on, "you" when it is off. AtLevel is the level where the bot
// moves on to the plan's next table (0 when it does not).
type RoadHandoff struct {
	Who     string `json:"who"`
	Label   string `json:"label"`
	AtLevel int    `json:"atLevel,omitempty"`
}

// RoadGold is the respec price against the gold balance and the state of its button: "ready", "short" (cannot pay yet),
// "soon" (the respec is not available yet), "blocked" (the plan switch is on but not possible now, Text says why) or "none" (nothing to respec: no plan is locked).
type RoadGold struct {
	Price      int    `json:"price"`
	Have       int    `json:"have"`
	Affordable bool   `json:"affordable"`
	Button     string `json:"button"`
	Text       string `json:"text"`
}

// RoadSwitch is the ONE Auto-spend switch (replaces Autopilot on Points and Auto-spend on Build). Rev is the revision a
// toggle must name (POST /api/hero/build/autospend or /api/hero/points/autopilot, which write the same value).
type RoadSwitch struct {
	On    bool   `json:"on"`
	Rev   int    `json:"rev"`
	Label string `json:"label"`
	Text  string `json:"text"`
}

// Road is the plan band's data.
type Road struct {
	Plan    string      `json:"plan,omitempty"` // the plan's name in words
	Status  RoadStatus  `json:"status"`
	Meter   RoadMeter   `json:"meter"`
	Next    *RoadNext   `json:"next,omitempty"`
	Rows    []RoadRow   `json:"road"`
	Handoff RoadHandoff `json:"handoff"`
	Gold    RoadGold    `json:"gold"`
	// Default is true while the plan was picked by the app for a hero with none; the page says so and choosing is free.
	Default   bool       `json:"default,omitempty"`
	AutoSpend RoadSwitch `json:"autoSpend"`
	// Waiting is the "waiting for you" line; it is empty while Auto-spend is on (ADR 0034) and says what to do when off.
	Waiting string `json:"waiting,omitempty"`
}

// RoadWords maps the codes and table ids the old fields carry to the words a player reads, so a page never prints a raw
// id. Keys: status codes, "table:<id>" for every plan table of the hero's class, "build:<id>" for every catalogue build.
type RoadWords map[string]string

var statusWords = map[string][2]string{
	StatusOnPlan:  {"On plan", "The bot is spending your points from the plan."},
	StatusHeld:    {"Held point", "A point is waiting until the plan can take it."},
	StatusPaused:  {"Paused", "Auto-spend is off, so points stay unspent until you place them."},
	StatusBlocked: {"Blocked", "The bot cannot spend points right now."},
	StatusOffPlan: {"Off plan", "The hero is not following a plan."},
}

var statWords = map[string]string{"str": "Strength", "dex": "Dexterity", "vit": "Vitality", "ene": "Energy"}

func statWord(k string) string {
	if w, ok := statWords[k]; ok {
		return w
	}
	return k
}

// rowWords turns a preview row into skill and stat phrases (stats in a fixed order).
func rowWords(r PreviewRow) (skills, stats []string) {
	for _, s := range r.Skills {
		skills = append(skills, fmt.Sprintf("%s +%d", s.Skill, max(s.Points, 1)))
	}
	keys := make([]string, 0, len(r.Stats))
	for k := range r.Stats {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		stats = append(stats, fmt.Sprintf("%s +%d", statWord(k), r.Stats[k]))
	}
	return
}

func joinWords(a, b []string) string {
	return strings.Join(append(append([]string{}, a...), b...), ", ")
}

// RoadIn is everything BuildRoad reads; it is pure so a test runs it for any class.
type RoadIn struct {
	Rows      []PreviewRow
	Level     int
	SkillPts  int // unspent
	StatPts   int
	Held      []Held
	AutoOn    bool
	Locked    bool
	Blocked   string // non-empty: the reason in words
	OffPlan   bool   // the hero owns skills the plan does not call for
	PlanName  string
	HandoffAt int
	Gold      int
	// Switch is the player's plan switch (switch.go); nil keeps the gold line as it was.
	Switch *SwitchView
	Price  int
	Respec bool // the respec is available
	Rev    int
	// Default: the lock is the class default (Settings.Source), so changing plan is a free choice, not a respec.
	Default bool
}

// BuildRoad is the road of one hero. Position is by level and unspent points: a row is due when its level is reached; the
// last SkillPts skill points (StatPts stat points) of the due rows are the ones not spent yet, so a point a quest gave
// late is simply the next unspent one, and a held point keeps its row current until it goes in.
func BuildRoad(in RoadIn) Road {
	rd := Road{Plan: in.PlanName, Rows: []RoadRow{}}
	n := len(in.Rows)
	pending := make([]bool, n)
	left := max(in.SkillPts, 0)
	for i := n - 1; i >= 0 && left > 0; i-- {
		if in.Rows[i].Clvl > in.Level {
			continue
		}
		for j := len(in.Rows[i].Skills) - 1; j >= 0 && left > 0; j-- {
			left -= max(in.Rows[i].Skills[j].Points, 1)
			pending[i] = true
		}
	}
	left = max(in.StatPts, 0)
	for i := n - 1; i >= 0 && left > 0; i-- {
		if in.Rows[i].Clvl > in.Level {
			continue
		}
		for _, v := range in.Rows[i].Stats {
			left -= v
			pending[i] = true
		}
	}
	heldSkill := map[string]bool{}
	for _, h := range in.Held {
		heldSkill[h.Skill] = true
	}
	cur := -1
	done := 0
	for i, r := range in.Rows {
		sk, st := rowWords(r)
		row := RoadRow{Clvl: r.Clvl, Skills: sk, Stats: st, State: RowAhead}
		switch {
		case r.Clvl > in.Level:
		case pending[i]:
			row.State = RowCurrent
			for _, s := range r.Skills {
				if heldSkill[s.Skill] {
					row.State = RowHeld
				}
			}
		default:
			row.State = RowDone
			done++
		}
		if row.State != RowDone && row.State != RowAhead && cur < 0 {
			cur = i
		}
		row.Text = fmt.Sprintf("Level %d: %s", r.Clvl, joinWords(sk, st))
		rd.Rows = append(rd.Rows, row)
	}
	nextIdx := cur
	if nextIdx < 0 {
		for i, r := range in.Rows {
			if r.Clvl > in.Level {
				nextIdx = i
				break
			}
		}
	}
	if cur < 0 && nextIdx >= 0 {
		rd.Rows[nextIdx].State = RowAhead
	} else if cur >= 0 {
		rd.Rows[cur].State = max2(rd.Rows[cur].State, RowCurrent)
	}
	if nextIdx >= 0 {
		r, rr := in.Rows[nextIdx], rd.Rows[nextIdx]
		nx := &RoadNext{Clvl: r.Clvl, Skills: rr.Skills, Stats: rr.Stats, Held: rr.State == RowHeld}
		switch {
		case nx.Held:
			nx.Text = fmt.Sprintf("Held: %s waits until the plan can take it (level %d row).", joinWords(rr.Skills, rr.Stats), r.Clvl)
		case rr.State == RowCurrent:
			nx.Text = fmt.Sprintf("Next point: %s (level %d row).", joinWords(rr.Skills, rr.Stats), r.Clvl)
		default:
			nx.Text = fmt.Sprintf("Next point at level %d: %s.", r.Clvl, joinWords(rr.Skills, rr.Stats))
		}
		rd.Next = nx
	}
	rd.Meter = RoadMeter{Level: in.Level, Row: nextIdx + 1, Done: done, Total: n}
	if nextIdx < 0 {
		rd.Meter.Row = n
	}
	switch {
	case n == 0:
		rd.Meter.Text = "No plan rows to follow."
	case done == n:
		rd.Meter.Text = fmt.Sprintf("Level %d: all %d rows of the plan are done.", in.Level, n)
	default:
		rd.Meter.Text = fmt.Sprintf("Level %d: %d of %d rows done.", in.Level, done, n)
	}

	code := StatusOnPlan
	reason := ""
	switch {
	case !in.Locked:
		code = StatusOffPlan
	case !in.AutoOn:
		code = StatusPaused
	case in.Blocked != "":
		code, reason = StatusBlocked, in.Blocked
	case n == 0:
		code, reason = StatusBlocked, "The plan has no rows to follow yet."
	case len(in.Held) > 0:
		code = StatusHeld
	case in.OffPlan:
		code, reason = StatusOffPlan, "The hero has skills the plan does not call for."
	}
	w := statusWords[code]
	if reason == "" {
		reason = w[1]
	}
	if code == StatusHeld && rd.Next != nil && rd.Next.Held {
		reason = rd.Next.Text
	}
	rd.Status = RoadStatus{Code: code, Label: w[0], Reason: reason}

	if in.AutoOn {
		rd.Handoff = RoadHandoff{Who: "bot", Label: "The bot spends your points.", AtLevel: in.HandoffAt}
	} else {
		rd.Handoff = RoadHandoff{Who: "you", Label: "You spend your points; the bot waits.", AtLevel: in.HandoffAt}
	}
	if in.HandoffAt > 0 {
		rd.Handoff.Label += fmt.Sprintf(" At level %d it moves on to the next part of the plan.", in.HandoffAt)
	}

	g := RoadGold{Price: in.Price, Have: in.Gold, Affordable: in.Gold >= in.Price}
	switch {
	case !in.Locked:
		g.Button, g.Text = "none", "No plan is chosen, so there is nothing to respec."
	case in.Default:
		g.Button, g.Text = "none", "Using the default plan: change anytime."
	case in.Switch != nil && in.Switch.On && in.Switch.Legal:
		g.Button, g.Text = "ready", "Changing plan means a respec. "+in.Switch.Sentence
	case in.Switch != nil && in.Switch.On:
		g.Button, g.Text = "blocked", "Changing plan means a respec. "+in.Switch.Why
	case !in.Respec:
		g.Button = "soon"
		g.Text = fmt.Sprintf("Changing plan means a respec: %d gold. You have %d gold. The respec is not available yet.", in.Price, in.Gold)
	case !g.Affordable:
		g.Button = "short"
		g.Text = fmt.Sprintf("Changing plan means a respec: %d gold. You have %d gold, %d short.", in.Price, in.Gold, in.Price-in.Gold)
	default:
		g.Button = "ready"
		g.Text = fmt.Sprintf("Changing plan means a respec: %d gold. You have %d gold.", in.Price, in.Gold)
	}
	if in.Price == 0 && in.Locked && in.Respec {
		g.Text = "Changing plan means a respec, and it is free right now."
	}
	rd.Gold = g
	rd.Default = in.Default

	sw := RoadSwitch{On: in.AutoOn, Rev: in.Rev, Label: "Let the bot spend my points"}
	if in.AutoOn {
		sw.Text = "On: the bot places every point as it comes."
	} else {
		sw.Text = "Off: points stay unspent until you place them."
		rd.Waiting = "Points are waiting for you to place them. Turn on Auto-spend to let the bot do it."
	}
	rd.AutoSpend = sw
	return rd
}

// max2 keeps a state when it already is the more specific one (held beats current).
func max2(have, want string) string {
	if have == RowHeld {
		return have
	}
	return want
}

// Road is the hero's road on its locked plan; ok is false before the hero is in a game.
func (d *Desk) Road(v *BuildView) (Road, bool) {
	var p *d2.Player
	if d.c.Player != nil {
		p = d.c.Player()
	}
	if p == nil {
		return Road{}, false
	}
	s := d.store.Get()
	in := RoadIn{Level: p.Level, SkillPts: p.SkillPoints, StatPts: p.StatPoints, Held: v.Held, AutoOn: s.AutoOn(), Locked: s.Locked && s.Build != "",
		OffPlan: len(v.OffBuild) > 0, Gold: p.Gold, Price: v.Respec.Price, Respec: v.Respec.Available, Rev: s.Rev, Switch: v.Respec.Switch, Default: s.Locked && s.Source == "default"}
	cb := catalogBuild(s.Build)
	if cb != nil {
		in.PlanName = cb.Name
	}
	if in.Locked {
		_, active := tableOf(s)
		table := followed(s)
		if active != "" {
			table = active
		}
		found := false
		for _, b := range v.Builds {
			if b.Name == table {
				in.Rows, found = b.Preview, true
			}
		}
		for _, vr := range v.Builds {
			if vr.Name == s.Build && !found {
				in.Rows, found = vr.Preview, true
			}
		}
		switch {
		case v.NoPlan != "":
			in.Blocked = "This plan needs skills the bot cannot play well yet."
		case !found:
			in.Blocked = "The plan table is not loaded."
		default:
			d.auto.mu.Lock()
			w := d.auto.waiting
			d.auto.mu.Unlock()
			if w != "" && w != PausedWaiting && !strings.Contains(w, "fight is on") {
				in.Blocked = "The bot cannot reach the game to spend points yet."
			}
		}
		if cb != nil {
			cur := fromLevelOf(cb, table)
			for _, vd := range cb.Variants {
				if vd.FromLevel > cur && tierOf(v.Builds, vd.Table) == BuildSupported && (in.HandoffAt == 0 || vd.FromLevel < in.HandoffAt) {
					in.HandoffAt = vd.FromLevel
				}
			}
		}
	}
	return BuildRoad(in), true
}

// Words is the player-word map of the hero's class: every plan table and catalogue build with its label.
func (d *Desk) Words(class string) RoadWords {
	w := RoadWords{}
	for k, sw := range statusWords {
		w["status:"+k] = sw[0]
	}
	cat, err := plandata.Catalog()
	if err != nil {
		return w
	}
	bs, err := cat.ForClass(class)
	if err != nil {
		return w
	}
	for _, b := range bs {
		w["build:"+b.ID] = b.Name
		for _, vd := range b.Variants {
			w["table:"+vd.Table] = vd.Label
		}
	}
	return w
}
