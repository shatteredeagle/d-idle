package main

import (
	"slices"
	"sync"

	"d2lod-bot/internal/delivery"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/unlock"
	"d2lod-bot/internal/watch"
)

// The Loadout tab's panels on the fixture (cards loadoutpreview, loadoutadvisor, loadoutsurvival): the preview runs the
// real loadout.Preview over the fixture hero's tray, the advisor and survival desks keep their state in memory. Modes
// panels (Paladin, Apply not yet earned), panelsapply (the same, Apply earned) and panelssorc (Sorceress with Lightning
// and Chain Lightning blocked). The click flow is panelsFlowJS (/__loadout?lo=panels).

// Preview is the fixture's preview: the edited list and the stored one in the same situation, plus the notes.
func (d *fxLoadout) Preview(b []byte, preset string, tw map[string]string) (watch.LoadoutPreviewView, error) {
	d.mu.Lock()
	saved := d.file()
	d.mu.Unlock()
	f, err := loadout.Decode(b)
	if err != nil {
		return watch.LoadoutPreviewView{}, &loadout.Error{Problems: []loadout.Problem{{Code: "bad_file", Slot: -1, Text: err.Error()}}}
	}
	t, err := loadout.ShippedPreview()
	if err != nil {
		return watch.LoadoutPreviewView{}, err
	}
	s, ch, err := t.Situation(preset, tw)
	if err != nil {
		return watch.LoadoutPreviewView{}, &watch.PanelError{Code: "situation", Text: err.Error()}
	}
	lib := &loadout.Library{Class: d.class, Example: fxPreset(d.class, d.example)}
	has := func(n string) bool { _, ok := d.tray[n]; return ok }
	r, err := loadout.Preview(t, f, d.class, fxLoadoutCaps, lib, d.level, has, s)
	if err != nil {
		return watch.LoadoutPreviewView{}, &watch.PanelError{Code: "preview", Text: err.Error()}
	}
	v := watch.LoadoutPreviewView{Schema: watch.LoadoutPreviewSchema, Preset: preset, Tweaks: ch, Lanes: r.Lanes,
		Cast: r.Pick(loadout.LaneCast), Aura: r.Pick(loadout.LaneAura), Approach: r.Lanes[0].Approach, Notes: []loadout.Advice{}}
	if sr, err := loadout.Preview(t, saved, d.class, fxLoadoutCaps, lib, d.level, has, s); err == nil {
		v.SavedCast, v.SavedAura = sr.Pick(loadout.LaneCast), sr.Pick(loadout.LaneAura)
	}
	v.Same = v.Cast == v.SavedCast && v.Aura == v.SavedAura
	if at, err := loadout.ShippedAdvisor(); err == nil {
		if n := loadout.Advise(at, f, d.class, fxLoadoutCaps, has); n != nil {
			v.Notes = n
		}
	}
	return v, nil
}

// fxPreset is the example as a one-stage preset (attack role for the casts, aura for the auras), enough for a preview
// of a followed list.
func fxPreset(class string, rows []fxLoadoutRow) *loadout.Preset {
	p := &loadout.Preset{ID: class, Class: class, Stages: []loadout.Stage{{}}}
	for _, r := range rows {
		u, _ := fxLoadoutCaps.Use(r.skill)
		if u.Role == "" {
			continue
		}
		p.Stages[0].Slots = append(p.Stages[0].Slots, delivery.Slot{Skill: r.skill, Role: u.Role})
	}
	return p
}

type fxAdvisor struct {
	mu sync.Mutex
	v  watch.LoadoutAdvisorView
}

func (a *fxAdvisor) Advisor() (watch.LoadoutAdvisorView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.copy(), nil
}

func (a *fxAdvisor) copy() watch.LoadoutAdvisorView {
	v := a.v
	v.Dismissed = slices.Clone(a.v.Dismissed)
	if v.Dismissed == nil {
		v.Dismissed = []string{}
	}
	return v
}

func (a *fxAdvisor) SetAdvisor(c watch.LoadoutAdvisorChange) (watch.LoadoutAdvisorView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	switch {
	case c.Show != nil:
		a.v.Show = *c.Show
	case c.Restore:
		a.v.Dismissed = nil
	case c.Dismiss != "":
		a.v.Dismissed = append(a.v.Dismissed, c.Dismiss)
	default:
		return a.copy(), &watch.PanelError{Code: "body", Text: "send show, dismiss or restore"}
	}
	return a.copy(), nil
}

type fxSurvival struct {
	mu  sync.Mutex
	rev int
	c   loadout.SurvivalChoice
}

func (s *fxSurvival) view() watch.LoadoutSurvivalView {
	t, _ := loadout.ShippedSurvival()
	rev := ""
	if s.rev > 0 {
		rev = "s" + string(rune('0'+s.rev%10))
	}
	return watch.LoadoutSurvivalView{Schema: watch.LoadoutSurvivalSchema, Rev: rev, Choice: s.c, Table: watch.SurvivalWordsOf(t)}
}

func (s *fxSurvival) Survival() (watch.LoadoutSurvivalView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.view(), nil
}

func (s *fxSurvival) PutSurvival(rev string, c loadout.SurvivalChoice) (watch.LoadoutSurvivalView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rev != s.view().Rev {
		return watch.LoadoutSurvivalView{}, watch.LoadoutConflict{Rev: s.view().Rev}
	}
	t, _ := loadout.ShippedSurvival()
	c, err := t.Check(c)
	if err != nil {
		return watch.LoadoutSurvivalView{}, err
	}
	s.c = c
	s.rev++
	return s.view(), nil
}

// bindFxPanels binds the in-memory advisor and survival desks (survival starts on the given dial word).
func bindFxPanels(a *watch.LoadoutAPI, show, apply, amounts bool, dial string) *fxAdvisor {
	t, err := loadout.ShippedSurvival()
	if err != nil {
		panic(err)
	}
	adv := &fxAdvisor{v: watch.LoadoutAdvisorView{Schema: watch.LoadoutAdvisorSchema, Show: show, Apply: apply, Amounts: amounts}}
	if !amounts {
		adv.v.AmountsTeaser = "Save a loadout of your own five times."
	}
	if !apply {
		adv.v.Caption, adv.v.Teaser = "Not yet earned", "Save a loadout of your own three times."
	}
	a.BindPanels(adv, &fxSurvival{c: t.ChoiceFor(dial)})
	return adv
}

// fxPanelsModes are the panel modes: a Paladin with an own list the advisor has notes on, and a Sorceress naming the
// two blocked skills.
func fxPanelsModes(m map[string]*watch.LoadoutAPI) {
	pal := func(apply bool) *watch.LoadoutAPI {
		d := &fxLoadout{class: "paladin", level: 18, example: []fxLoadoutRow{{skill: "Zeal"}, {skill: "Might"}},
			cur: &loadout.File{Schema: loadout.Schema, Class: "paladin", Slots: []loadout.Slot{
				{Skill: "Zeal"}, {Skill: "Holy Bolt"}, {Skill: "Might"}, {Skill: "Holy Fire"}, {Skill: "Prayer"}}},
			tray: map[string]int{"Attack": 1, "Zeal": 6, "Holy Bolt": 4, "Might": 3, "Holy Fire": 4, "Prayer": 2, "Charge": 1, "Smite": 1}}
		a := watch.NewLoadoutAPI()
		a.Bind(d)
		bindFxPanels(a, true, apply, false, "aggressive")
		return a
	}
	m["panels"], m["panelsapply"] = pal(false), pal(true)
	sorc := &fxLoadout{class: "sorceress", level: 20, example: []fxLoadoutRow{{skill: "Frozen Armor"}, {skill: "Ice Bolt"}},
		cur:  &loadout.File{Schema: loadout.Schema, Class: "sorceress", Slots: []loadout.Slot{{Skill: "Frozen Armor"}, {Skill: "Frost Nova"}, {Skill: "Ice Bolt"}}},
		tray: map[string]int{"Attack": 1, "Frozen Armor": 3, "Frost Nova": 4, "Ice Bolt": 8, "Lightning": 1, "Chain Lightning": 1}}
	a := watch.NewLoadoutAPI()
	a.Bind(sorc)
	adv := bindFxPanels(a, true, false, false, "balanced")
	adv.v.Price, adv.v.Have = 800, 300 // the locked Apply for sale: the page says the price and the balance (card uifighting)
	m["panelssorc"] = a
}

// fxLanesModes are the lane layout modes (card loadoutlanes): lanes (a Paladin's own list, amounts not yet earned),
// lanesopen (the same with the amounts earned) and lanessorc (a Sorceress with two blocked skills). Each has the real
// word account over a stash of 3,000 gold: tough is owned (the first word is free); hurt, groups, mana, close and far
// are revealed (hurt 1,500 and groups 1,000 are affordable); opening is not yet earned.
func fxLanesModes(m map[string]*watch.LoadoutAPI) {
	events := []unlock.Event{{Type: unlock.EvCodexFirst, Sub: "champion", Name: "Bishibosh"}, {Type: unlock.EvLevel, N: 12},
		{Type: unlock.EvSeen, Name: "near_death_survived"}, {Type: unlock.EvQuestStage, Name: "den_of_evil", N: 2}}
	pal := func(amounts bool) *watch.LoadoutAPI {
		d := &fxLoadout{class: "paladin", level: 18, amounts: amounts, example: []fxLoadoutRow{{skill: "Zeal"}, {skill: "Might"}},
			cur: &loadout.File{Schema: loadout.Schema, Class: "paladin", Slots: []loadout.Slot{
				{Skill: "Zeal", When: []loadout.Word{{Word: "tough"}}}, {Skill: "Might"}, {Skill: "Holy Bolt"}, {Skill: "Holy Fire"}, {Skill: "Smite"}}},
			tray: map[string]int{"Attack": 1, "Zeal": 6, "Holy Bolt": 4, "Might": 3, "Holy Fire": 4, "Prayer": 2, "Charge": 1, "Smite": 1}}
		a := fxWordsAPI(d, events)
		bindFxPanels(a, true, false, amounts, "balanced")
		return a
	}
	m["lanes"], m["lanesopen"] = pal(false), pal(true)
	sd := &fxLoadout{class: "sorceress", level: 20, example: []fxLoadoutRow{{skill: "Frozen Armor"}, {skill: "Ice Bolt"}},
		cur:  &loadout.File{Schema: loadout.Schema, Class: "sorceress", Slots: []loadout.Slot{{Skill: "Frozen Armor"}, {Skill: "Frost Nova"}, {Skill: "Ice Bolt"}, {Skill: "Charged Bolt"}}},
		tray: map[string]int{"Attack": 1, "Frozen Armor": 3, "Frost Nova": 4, "Ice Bolt": 8, "Charged Bolt": 3, "Lightning": 1, "Chain Lightning": 1}}
	a := fxWordsAPI(sd, events)
	bindFxPanels(a, true, false, false, "balanced")
	m["lanessorc"] = a
}
