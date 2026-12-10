package bot

import (
	"fmt"
	"log/slog"
	"sort"
	"sync"

	"d2lod-bot/internal/api"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/store"
)

// Tuner is the live, editable view of an instance's env.Tuning behind GET/PUT /knobs. An edit rebuilds the tuning
// from defaults + profile + overrides and replaces *Tune in place; behaviors that copy a group (t := e.Tune.Bot) pick it
// up at their next read. UNVERIFIED: behaviors read the shared struct without a lock, so a write can race a read; each
// field is a word-sized value, so the worst case is one tick with the old or new number.
type Tuner struct {
	tune *env.Tuning
	file *store.File[tunerState] // nil: not persisted

	mu        sync.Mutex
	custom    *Profile
	profile   string
	overrides map[string]float64
	base      map[string]float64 // cfg.Tuning (app preset + config file): the layer a saved edit sits on and a reset falls back to
	dash      map[string]bool    // overrides set by an edit (the dashboard) or loaded from the saved file; the rest came from the config
	post      []func(*env.Tuning)
	auto      AutoPost           // earned automations: applied after post, never over a key in dash
	mode      Mode               // the mode the overlay belongs to ("" until SetMode)
	overlay   map[string]float64 // the mode overlay rows of the character's class; applied between profile and overrides
}

type tunerState struct {
	Profile   string             `json:"profile,omitempty"`
	Overrides map[string]float64 `json:"overrides,omitempty"`
}

// NewTuner wraps tune (the pointer in env.Env.Tune) with the profile and overrides it was built from (Config).
// path, if set, persists later edits (store.File) and restores them now.
//
// post, if given, runs on every tuning the Tuner builds (a saved file at start, every later edit) and on tune now: it
// carries command-line switches that a rebuilt tuning must not drop (--ladder).
func NewTuner(tune *env.Tuning, cfg Config, path string, post ...func(*env.Tuning)) (*Tuner, error) {
	return newTuner(slog.Default(), tune, cfg, path, post...)
}

// AutoPost lays earned-automation knobs on a tuning. playerSet reports whether the player (a dashboard edit or the saved
// tuning.json) set a key: the automation must leave that key alone (owner decision 2026-12-10, a dashboard edit wins).
type AutoPost func(t *env.Tuning, playerSet func(key string) bool)

// NewTunerAuto is NewTuner with an automation layer. It runs after every post hook, on every tuning the Tuner builds.
func NewTunerAuto(tune *env.Tuning, cfg Config, path string, auto AutoPost, post ...func(*env.Tuning)) (*Tuner, error) {
	return newTunerAuto(slog.Default(), tune, cfg, path, auto, post...)
}

func newTuner(log *slog.Logger, tune *env.Tuning, cfg Config, path string, post ...func(*env.Tuning)) (*Tuner, error) {
	return newTunerAuto(log, tune, cfg, path, nil, post...)
}

func newTunerAuto(log *slog.Logger, tune *env.Tuning, cfg Config, path string, auto AutoPost, post ...func(*env.Tuning)) (*Tuner, error) {
	t := &Tuner{tune: tune, custom: cfg.Custom, profile: cfg.Profile, overrides: map[string]float64{}, dash: map[string]bool{}, post: post, auto: auto}
	t.apply(tune, nil)
	if cfg.Custom != nil {
		t.profile = t.customName()
	}
	if t.profile == "" {
		t.profile = "optimal"
	}
	t.base = map[string]float64{}
	for k, v := range cfg.Tuning {
		t.overrides[k] = v
		t.base[k] = v
	}
	if path != "" {
		t.file = &store.File[tunerState]{Path: path, Version: 1}
		st, info, err := t.file.Load()
		if err != nil {
			return nil, err
		}
		if info.Quarantined != "" || info.Warning != "" {
			// one loud line: a bad tuning file silently drops every flip knob unless the backup restores them
			log.Warn("tuning file damaged", "path", path, "restoredFromBackup", info.FromBackup, "knobsRestored", len(st.Overrides),
				"quarantined", info.Quarantined, "detail", info.Warning)
		}
		if info.Exists {
			if st.Profile != "" {
				t.profile = st.Profile
			}
			// the saved edits sit ON TOP of the preset/config base: a file written before a preset knob existed (or by
			// an edit of one unrelated knob) must not drop the rest of the preset. A saved 0 still wins.
			var changed []string
			for k, v := range st.Overrides {
				if bv, ok := t.base[k]; ok && bv != v {
					changed = append(changed, k)
				}
				t.overrides[k] = v
				t.dash[k] = true
			}
			if len(changed) > 0 {
				sort.Strings(changed)
				log.Info("saved tuning overrides preset/config knobs", "path", path, "keys", changed)
			}
			if err := t.rebuild(); err != nil { // a saved edit that no longer resolves must not stop the bot
				return nil, fmt.Errorf("saved tuning %s: %w", path, err)
			}
		}
	}
	return t, nil
}

func (t *Tuner) customName() string {
	if t.custom != nil && t.custom.Name != "" {
		return t.custom.Name
	}
	return "custom"
}

func (t *Tuner) resolve(name string) (Profile, error) {
	if t.custom != nil && name == t.customName() {
		p := *t.custom
		p.Name = name
		return p, nil
	}
	return ProfileByName(name)
}

func (t *Tuner) build(profile string, over map[string]float64, dash map[string]bool) (env.Tuning, error) {
	nt := env.DefaultTuning()
	p, err := t.resolve(profile)
	if err != nil {
		return nt, err
	}
	p.Apply(&nt)
	if err := ApplyOverrides(&nt, t.overlay); err != nil {
		return nt, fmt.Errorf("mode overlay: %w", err)
	}
	if err := ApplyOverrides(&nt, over); err != nil {
		return nt, err
	}
	t.apply(&nt, dash)
	return nt, nil
}

func (t *Tuner) apply(nt *env.Tuning, dash map[string]bool) {
	for _, f := range t.post {
		if f != nil {
			f(nt)
		}
	}
	if t.auto != nil {
		t.auto(nt, func(k string) bool { return dash[k] })
	}
}

// rebuild applies profile and overrides to the live tuning. Callers hold mu (or are the constructor).
func (t *Tuner) rebuild() error {
	nt, err := t.build(t.profile, t.overrides, t.dash)
	if err != nil {
		return err
	}
	*t.tune = nt
	return nil
}

// SetMode records the mode and its overlay rows (ov.Values(class), nil for softcore) so that every later rebuild
// (a dashboard edit, the saved file) keeps them between the profile and the overrides, and GET /knobs can name the
// source of each value.
func (t *Tuner) SetMode(m Mode, ov map[string]float64) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.mode, t.overlay = m, ov
	return t.rebuild()
}

// source names where a knob's live value comes from: default, profile, overlay (the hardcore overlay), override
// (the config's tuning map or a dashboard edit). Callers hold mu.
func (t *Tuner) source(k env.Knob) string {
	if _, set := t.overrides[k.Key]; set {
		return "override"
	}
	if _, set := t.overlay[k.Key]; set {
		return "overlay"
	}
	if p, err := t.resolve(t.profile); err == nil {
		def, pr := env.DefaultTuning(), env.DefaultTuning()
		p.Apply(&pr)
		dv, e1 := GetKnob(&def, k)
		pv, e2 := GetKnob(&pr, k)
		if e1 == nil && e2 == nil && dv != pv {
			return "profile"
		}
	}
	return "default"
}

// Snapshot implements api.Tuning.
func (t *Tuner) Snapshot() api.TuneBody {
	t.mu.Lock()
	defer t.mu.Unlock()
	b := api.TuneBody{Knobs: env.Knobs(), Values: map[string]float64{}, Profile: t.profile, Upgrades: []api.Upgrade{}, ReadOnly: false,
		Mode: string(t.mode), Sources: map[string]string{}}
	for _, k := range b.Knobs {
		if v, err := GetKnob(t.tune, k); err == nil {
			b.Values[k.Key] = v
			b.Sources[k.Key] = t.source(k)
		}
	}
	profs := Profiles()
	if t.custom != nil {
		c := *t.custom
		c.Name = t.customName()
		profs = append(profs, c)
	}
	for _, p := range profs {
		b.Profiles = append(b.Profiles, api.Profile{Name: p.Name, Label: p.Name, Desc: p.Desc})
	}
	return b
}

// Edit implements api.Tuning. The edit is all or nothing: unknown knobs or profiles change nothing.
func (t *Tuner) Edit(e api.TuneEdit) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	profile := t.profile
	if e.Profile != nil {
		profile = *e.Profile
	}
	over := make(map[string]float64, len(t.overrides)+len(e.Overrides))
	for k, v := range t.overrides {
		over[k] = v
	}
	dash := make(map[string]bool, len(t.dash)+len(e.Overrides))
	for k, v := range t.dash {
		dash[k] = v
	}
	keys := make([]string, 0, len(e.Overrides))
	for k := range e.Overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if v := e.Overrides[k]; v == nil {
			delete(dash, k)
			if bv, ok := t.base[k]; ok {
				over[k] = bv // reset falls back to the preset/config value, not the code default
			} else {
				delete(over, k)
			}
		} else {
			over[k] = *v
			dash[k] = true
		}
	}
	nt, err := t.build(profile, over, dash)
	if err != nil {
		return fmt.Errorf("%w: %v", api.ErrInvalidTune, err)
	}
	t.profile, t.overrides, t.dash = profile, over, dash
	*t.tune = nt
	if t.file != nil {
		saved := make(map[string]float64, len(dash))
		for k := range dash {
			saved[k] = over[k]
		}
		return t.file.Save(tunerState{Profile: profile, Overrides: saved})
	}
	return nil
}

// Value is the live value of one knob and where it comes from: "dashboard" (an edit, kept in tuning.json), "config"
// (the config file's tuning map), "overlay" (the mode overlay), "profile" or "default".
func (t *Tuner) Value(key string) (v float64, source string, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, k := range env.Knobs() {
		if k.Key != key {
			continue
		}
		if v, err = GetKnob(t.tune, k); err != nil {
			return 0, "", err
		}
		source = t.source(k)
		if source == "override" {
			source = "config"
			if t.dash[key] {
				source = "dashboard"
			}
		}
		return v, source, nil
	}
	return 0, "", fmt.Errorf("unknown knob %q", key)
}

// Unlock implements api.Tuning. There is no upgrade data yet (docs/plan has the design, nothing backs it), so the
// list is empty and every unlock is refused.
func (t *Tuner) Unlock(id string) error { return api.ErrNoUpgrades }
