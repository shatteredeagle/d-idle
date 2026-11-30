package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/decide"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/goals"
	"d2lod-bot/internal/loadout"
	"d2lod-bot/internal/unlock"
	"d2lod-bot/internal/watch"
)

// The Loadout tab's panels on the real bot (cards loadoutpreview, loadoutadvisor, loadoutsurvival; docs/loadout.md):
// the preview runs loadout.Preview over the edited list for the hero in the game; the advisor keeps the account's
// setting (off by default) and each hero's dismissed notes, counts the hero's own-list saves and opens the earned
// Apply (unlock row loadout_apply, seen event loadout_saves_3); survival sets the stance row of the policy sheet and
// the three slider knobs through the tuner, never in a measured run.

const (
	advisorApplyUnlock = "loadout_apply"
	advisorSavesEvent  = "loadout_saves_3"
	advisorSavesNeeded = 3
	// Choosing a word's amount is its own unlock (card loadoutamounts): the fifth save of an own list.
	amountsUnlock      = "loadout_amounts"
	amountsSavesEvent  = "loadout_saves_5"
	amountsSavesNeeded = 5
	advisorLocked      = "Not yet earned"
)

// Preview is POST /api/loadout/preview: the edited list and the saved one in the same situation, and the notes.
func (w *loadoutWire) Preview(body []byte, preset string, tweaks map[string]string) (watch.LoadoutPreviewView, error) {
	p, err := w.player()
	if err != nil {
		return watch.LoadoutPreviewView{}, err
	}
	pr, known, err := w.example(p)
	if err != nil {
		return watch.LoadoutPreviewView{}, err
	}
	f, err := loadout.Decode(body)
	if err != nil {
		return watch.LoadoutPreviewView{}, &loadout.Error{Problems: []loadout.Problem{{Code: "bad_file", Slot: -1, Text: err.Error()}}}
	}
	lib, err := w.library(p, pr)
	if err != nil {
		return watch.LoadoutPreviewView{}, err
	}
	saved := loadout.Example(pr.Class)
	if st, err := w.store(); err == nil {
		if g, ok, err := st.Load(pr.Class); err == nil && ok {
			saved = g
		}
	}
	has := func(n string) bool { _, ok := known[n]; return ok || n == combat.BasicAttack() }
	return previewView(f, saved, pr.Class, w.caps, lib, p.Level, has, preset, tweaks)
}

// previewView is the preview answer for a hero (shared by the bot and its tests).
func previewView(f, saved *loadout.File, class string, caps *loadout.Caps, lib *loadout.Library, level int, has func(string) bool, preset string, tweaks map[string]string) (watch.LoadoutPreviewView, error) {
	t, err := loadout.ShippedPreview()
	if err != nil {
		return watch.LoadoutPreviewView{}, err
	}
	if f.Class != class {
		return watch.LoadoutPreviewView{}, &watch.PanelError{Code: loadout.CodeClassMismatch, Text: fmt.Sprintf("the list is for %q, the hero is %q", f.Class, class)}
	}
	s, ch, err := t.Situation(preset, tweaks)
	if err != nil {
		return watch.LoadoutPreviewView{}, &watch.PanelError{Code: "situation", Text: err.Error()}
	}
	r, err := loadout.Preview(t, f, class, caps, lib, level, has, s)
	if err != nil {
		return watch.LoadoutPreviewView{}, &watch.PanelError{Code: "preview", Text: err.Error()}
	}
	v := watch.LoadoutPreviewView{Schema: watch.LoadoutPreviewSchema, Preset: preset, Tweaks: ch, Lanes: r.Lanes,
		Cast: r.Pick(loadout.LaneCast), Aura: r.Pick(loadout.LaneAura), Notes: []loadout.Advice{}}
	v.Approach = len(r.Lanes) > 0 && r.Lanes[0].Approach
	if sr, err := loadout.Preview(t, saved, class, caps, lib, level, has, s); err == nil {
		v.SavedCast, v.SavedAura = sr.Pick(loadout.LaneCast), sr.Pick(loadout.LaneAura)
	}
	v.Same = v.Cast == v.SavedCast && v.Aura == v.SavedAura
	if at, err := loadout.ShippedAdvisor(); err == nil {
		if n := loadout.Advise(at, f, class, caps, has); n != nil {
			v.Notes = n
		}
	}
	return v, nil
}

// ---- advisor ----

// advisorFile is the account's advisor state beside the profile's other files.
type advisorFile struct {
	Show   bool                     `json:"show"`
	Heroes map[string]advisorHeroes `json:"heroes,omitempty"`
}

type advisorHeroes struct {
	Dismissed []string `json:"dismissed,omitempty"`
	Saves     int      `json:"saves,omitempty"`
}

// unlockSource is what the advisor needs of the unlock ladder.
type unlockSource interface {
	Allowed(id string) bool
	Seen(what string)
	Teaser(id string) string
}

type advisorWire struct {
	path    string
	hero    func() string
	unlocks unlockSource // nil: Apply is never earned
	log     *slog.Logger
	mu      sync.Mutex
}

func (a *advisorWire) load() (advisorFile, error) {
	var f advisorFile
	b, err := os.ReadFile(a.path)
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return advisorFile{}, fmt.Errorf("loadout advisor: %s: %w", a.path, err)
	}
	return f, nil
}

func (a *advisorWire) save(f advisorFile) error {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.path), 0o755); err != nil {
		return err
	}
	tmp := a.path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, a.path)
}

// Advisor is GET /api/loadout/advisor.
func (a *advisorWire) Advisor() (watch.LoadoutAdvisorView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	f, err := a.load()
	if err != nil {
		return watch.LoadoutAdvisorView{}, err
	}
	return a.view(f), nil
}

func (a *advisorWire) view(f advisorFile) watch.LoadoutAdvisorView {
	v := watch.LoadoutAdvisorView{Schema: watch.LoadoutAdvisorSchema, Show: f.Show, Dismissed: []string{}}
	if h := a.hero(); h != "" {
		v.Dismissed = append(v.Dismissed, f.Heroes[h].Dismissed...)
	}
	if a.unlocks != nil && a.unlocks.Allowed(advisorApplyUnlock) {
		v.Apply = true
	} else {
		v.Caption = advisorLocked
		if a.unlocks != nil {
			v.Teaser = a.unlocks.Teaser(advisorApplyUnlock)
		}
	}
	v.Amounts = a.amountsOpen()
	if !v.Amounts && a.unlocks != nil {
		v.AmountsTeaser = a.unlocks.Teaser(amountsUnlock)
	}
	return v
}

// amountsOpen reports whether the hero may choose a word's amount (unlock row loadout_amounts).
func (a *advisorWire) amountsOpen() bool {
	return a.unlocks != nil && a.unlocks.Allowed(amountsUnlock)
}

// SetAdvisor is PUT /api/loadout/advisor: the setting is the account's, a dismissal the hero's.
func (a *advisorWire) SetAdvisor(c watch.LoadoutAdvisorChange) (watch.LoadoutAdvisorView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	f, err := a.load()
	if err != nil {
		return watch.LoadoutAdvisorView{}, err
	}
	hero := a.hero()
	if (c.Dismiss != "" || c.Restore) && hero == "" {
		return watch.LoadoutAdvisorView{}, watch.ErrLoadoutNotReady
	}
	if c.Dismiss != "" && (len(c.Dismiss) > 120 || strings.ContainsAny(c.Dismiss, "\n\r")) {
		return watch.LoadoutAdvisorView{}, &watch.PanelError{Code: "note", Text: "that is not a note id"}
	}
	if f.Heroes == nil {
		f.Heroes = map[string]advisorHeroes{}
	}
	h := f.Heroes[hero]
	switch {
	case c.Show != nil:
		f.Show = *c.Show
	case c.Restore:
		h.Dismissed = nil
	case c.Dismiss != "":
		if !slices.Contains(h.Dismissed, c.Dismiss) {
			h.Dismissed = append(h.Dismissed, c.Dismiss)
		}
	default:
		return watch.LoadoutAdvisorView{}, &watch.PanelError{Code: "body", Text: "send show, dismiss or restore"}
	}
	if hero != "" {
		f.Heroes[hero] = h
	}
	if err := a.save(f); err != nil {
		return watch.LoadoutAdvisorView{}, err
	}
	a.log.Info("loadout advisor saved", "hero", hero, "show", f.Show, "dismissed", len(h.Dismissed))
	return a.view(f), nil
}

// ownSaved counts a save of an own list for the hero; the third opens the earned Apply.
func (a *advisorWire) ownSaved() {
	a.mu.Lock()
	defer a.mu.Unlock()
	hero := a.hero()
	f, err := a.load()
	if err != nil || hero == "" {
		return
	}
	if f.Heroes == nil {
		f.Heroes = map[string]advisorHeroes{}
	}
	h := f.Heroes[hero]
	h.Saves++
	f.Heroes[hero] = h
	if err := a.save(f); err != nil {
		a.log.Warn("loadout advisor: save count not kept", "err", err)
	}
	if h.Saves >= advisorSavesNeeded && a.unlocks != nil {
		a.unlocks.Seen(advisorSavesEvent)
	}
	if h.Saves >= amountsSavesNeeded && a.unlocks != nil {
		a.unlocks.Seen(amountsSavesEvent)
	}
}

// countingDesk counts own-list saves for the advisor; everything else is the loadout desk's.
type countingDesk struct {
	watch.LoadoutDesk
	onOwn       func()
	amountsOpen func() bool // nil: amounts are never earned
}

func (d countingDesk) Put(rev string, b []byte) (watch.LoadoutView, error) {
	if d.amountsOpen == nil || !d.amountsOpen() {
		if f, err := loadout.Decode(b); err == nil {
			if w, err := loadout.ShippedWords(); err == nil {
				if err := loadout.CheckAmounts(w, f); err != nil {
					return watch.LoadoutView{}, err
				}
			}
		}
	}
	v, err := d.LoadoutDesk.Put(rev, b)
	if err == nil && v.Follow == loadout.FollowOwn && d.onOwn != nil {
		d.onOwn()
	}
	return v, err
}

func (d countingDesk) Preview(b []byte, preset string, tw map[string]string) (watch.LoadoutPreviewView, error) {
	p, ok := d.LoadoutDesk.(watch.LoadoutPreviewDesk)
	if !ok {
		return watch.LoadoutPreviewView{}, watch.ErrLoadoutOff
	}
	return p.Preview(b, preset, tw)
}

// ---- survival ----

// stanceSheet is what survival needs of the policy sheet.
type stanceSheet interface {
	Set(row, opt string) (watch.PolicyChange, bool, error)
	View() (watch.PolicyView, error)
}

type survivalWire struct {
	dir      string
	hero     func() string
	class    func() string
	sheet    stanceSheet
	knobs    watch.KnobSetter
	measured func() bool
	table    *loadout.SurvivalTable
	row      *decide.PolicyRow // the stance row
	defaults map[string]float64
	log      *slog.Logger
	mu       sync.Mutex
}

const stanceRow = "stance"

func newSurvivalWire(dir string, hero, class func() string, sheet stanceSheet, knobs watch.KnobSetter, log *slog.Logger) (*survivalWire, error) {
	t, err := loadout.ShippedSurvival()
	if err != nil {
		return nil, err
	}
	cat, err := decide.Shipped()
	if err != nil {
		return nil, err
	}
	pol, err := decide.ShippedPolicy(cat)
	if err != nil {
		return nil, err
	}
	row, err := pol.Row(stanceRow)
	if err != nil {
		return nil, err
	}
	for _, d := range t.Dials {
		if _, err := row.Option(d.Stance); err != nil {
			return nil, fmt.Errorf("loadout survival: dial %q: %w", d.ID, err)
		}
	}
	defs := map[string]float64{}
	for _, k := range env.Knobs() {
		defs[k.Key] = k.Default
	}
	return &survivalWire{dir: dir, hero: hero, class: class, sheet: sheet, knobs: knobs, measured: measuredRun, table: t, row: row, defaults: defs, log: log}, nil
}

func (s *survivalWire) stance(class string) loadout.StanceFunc {
	return func(id string) (map[string]float64, error) {
		o, err := s.row.Option(id)
		if err != nil {
			return nil, err
		}
		return o.KnobsFor(class)
	}
}

func (s *survivalWire) store() (*loadout.SurvivalStore, error) {
	h := s.hero()
	if h == "" {
		return nil, watch.ErrLoadoutNotReady
	}
	return loadout.SurvivalStoreFor(s.dir, h)
}

// current is the stored choice, or the dial of the stance row's option when the hero has none.
func (s *survivalWire) current() (loadout.SurvivalChoice, string, error) {
	st, err := s.store()
	if err != nil {
		return loadout.SurvivalChoice{}, "", err
	}
	c, rev, err := st.Load()
	if err != nil {
		return loadout.SurvivalChoice{}, "", err
	}
	if c != nil {
		return *c, rev, nil
	}
	dial := "balanced"
	if v, err := s.sheet.View(); err == nil {
		for _, r := range v.Rows {
			if r.ID == stanceRow {
				if d := s.table.DialOfStance(r.Current); d != "" {
					dial = d
				}
			}
		}
	}
	return s.table.ChoiceFor(dial), "", nil
}

// Survival is GET /api/loadout/survival.
func (s *survivalWire) Survival() (watch.LoadoutSurvivalView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, rev, err := s.current()
	if err != nil {
		return watch.LoadoutSurvivalView{}, err
	}
	return watch.LoadoutSurvivalView{Schema: watch.LoadoutSurvivalSchema, Rev: rev, Choice: c, Table: watch.SurvivalWordsOf(s.table)}, nil
}

// PutSurvival is PUT /api/loadout/survival: the stance row first (the policy sheet's own path and log line), then the
// three knobs, then the hero's file. A failure before the file leaves the file as it was.
func (s *survivalWire) PutSurvival(rev string, in loadout.SurvivalChoice) (watch.LoadoutSurvivalView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.measured() {
		return watch.LoadoutSurvivalView{}, watch.ErrLoadoutMeasured
	}
	class := strings.ToLower(s.class())
	if class == "" {
		return watch.LoadoutSurvivalView{}, watch.ErrLoadoutNotReady
	}
	st, err := s.store()
	if err != nil {
		return watch.LoadoutSurvivalView{}, err
	}
	if _, cur, err := st.Load(); err != nil {
		return watch.LoadoutSurvivalView{}, err
	} else if cur != rev {
		return watch.LoadoutSurvivalView{}, watch.LoadoutConflict{Rev: cur}
	}
	c, err := s.table.Check(in)
	if err != nil {
		return watch.LoadoutSurvivalView{}, err
	}
	if err := s.apply(c, class); err != nil {
		return watch.LoadoutSurvivalView{}, err
	}
	if err := st.Save(c); err != nil {
		return watch.LoadoutSurvivalView{}, fmt.Errorf("loadout survival: save: %w", err)
	}
	s.log.Info("loadout survival saved", "hero", s.hero(), "dial", c.Dial, "base", c.Base, "stops", fmt.Sprint(c.Stops))
	c2, rev2, err := s.current()
	if err != nil {
		return watch.LoadoutSurvivalView{}, err
	}
	return watch.LoadoutSurvivalView{Schema: watch.LoadoutSurvivalSchema, Rev: rev2, Choice: c2, Table: watch.SurvivalWordsOf(s.table)}, nil
}

func (s *survivalWire) apply(c loadout.SurvivalChoice, class string) error {
	d, _ := s.table.Dial(c.Base)
	if _, _, err := s.sheet.Set(stanceRow, d.Stance); err != nil {
		return fmt.Errorf("loadout survival: stance: %w", err)
	}
	edits, err := s.table.KnobEdits(c, s.stance(class), s.defaults)
	if err != nil {
		return err
	}
	if s.knobs == nil {
		return errors.New("loadout survival: no knob path on this bot")
	}
	return s.knobs(edits)
}

// reapply puts a stored custom choice back on top of the stance the policy sheet reapplied (class known, restart).
func (s *survivalWire) reapply() {
	if s.measured() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.store()
	if err != nil {
		return
	}
	c, _, err := st.Load()
	class := strings.ToLower(s.class())
	if err != nil || c == nil || c.Dial != loadout.DialCustom || class == "" {
		return
	}
	edits, err := s.table.KnobEdits(*c, s.stance(class), s.defaults)
	if err == nil && s.knobs != nil {
		err = s.knobs(edits)
	}
	if err != nil {
		s.log.Warn("loadout survival: custom choice not reapplied", "err", err)
	}
}

// ---- binding ----

// unlocksOf adapts the watch screen's unlock ladder for the advisor.
type unlocksOf struct{ u *watch.Unlocks }

func (x unlocksOf) Allowed(id string) bool { return x.u.Engine != nil && x.u.Engine.Allowed(id) }
func (x unlocksOf) Seen(what string)       { x.u.Seen(what) }
func (x unlocksOf) Teaser(id string) string {
	l, err := unlock.Shipped()
	if err != nil {
		return ""
	}
	if e, err := l.Entry(id); err == nil {
		return e.Reveal.Teaser
	}
	return ""
}

// bindLoadoutPanels binds the advisor and survival desks to the loadout API, counts own saves, and puts a custom
// survival choice back whenever the class is (re)settled. Missing parts leave their panel off.
func bindLoadoutPanels(f *watch.Fun, hub *watch.Hub, stateDir, profile string, hero, class func() string, knobs watch.KnobSetter, log *slog.Logger) {
	if f == nil || f.Loadout == nil || stateDir == "" {
		return
	}
	adv := &advisorWire{path: filepath.Join(stateDir, "loadout-advisor-"+profile+".json"), hero: hero, log: log}
	if f.Unlocks != nil {
		adv.unlocks = unlocksOf{f.Unlocks}
	}
	if d := f.Loadout.Desk(); d != nil {
		f.Loadout.Bind(countingDesk{LoadoutDesk: d, onOwn: adv.ownSaved, amountsOpen: adv.amountsOpen})
	}
	var surv watch.LoadoutSurvivalDesk
	if f.Policy != nil && knobs != nil {
		s, err := newSurvivalWire(stateDir, hero, class, f.Policy, knobs, log)
		if err != nil {
			log.Warn("loadout survival: off", "err", err)
		} else {
			surv = s
			s.reapply()
			if hub != nil {
				hub.OnClass(s.reapply)
			}
		}
	}
	f.Loadout.BindPanels(adv, surv)
}

// heroClass is the class of the hero in the game now ("" before one).
func heroClass(status func() goals.Status) func() string {
	return func() string {
		if status == nil {
			return ""
		}
		return status().Character.Class
	}
}
