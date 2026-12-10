package bot

import (
	"fmt"
	"log/slog"
	"strings"

	modevarsdata "d2lod-bot/data/modevars"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/modevars"
)

// Mode is the character's play mode, the key of the mode-keyed variables (ADR 0035). It is resolved once per
// character and read by the data lookups that come with the hardcore rows; code never branches on it, except the
// death consequence branches (death.go, goldsweep.go).
type Mode string

const (
	Softcore Mode = "softcore"
	Hardcore Mode = "hardcore"
)

// ModeInfo is the resolved mode and where it came from.
type ModeInfo struct {
	Mode   Mode
	Source string // "game" (the hardcore bit of the character), "config" (operator override) or "default"
	// Mismatch is set when the operator override says hardcore and the game says softcore (the override wins).
	Mismatch bool
}

func (m Mode) valid() bool { return m == Softcore || m == Hardcore }

// ModeFromConfig is the mode known before a character is read: the operator field, else softcore.
func ModeFromConfig(c Config) ModeInfo {
	if c.Hardcore {
		return ModeInfo{Mode: Hardcore, Source: "config"}
	}
	return ModeInfo{Mode: Softcore, Source: "default"}
}

// ResolveMode reads the game's own hardcore bit from the player (d2d dump `hardcore`). The operator field
// Config.Hardcore stays an override: when set it wins. Without the bit (stock d2d, state-verb fallback) the config
// answer stands.
func ResolveMode(c Config, p *d2.Player) ModeInfo {
	mi := ModeFromConfig(c)
	if p == nil || !p.HardcoreKnown {
		return mi
	}
	if c.Hardcore {
		mi.Mismatch = !p.Hardcore
		return mi
	}
	if p.Hardcore {
		return ModeInfo{Mode: Hardcore, Source: "game"}
	}
	return ModeInfo{Mode: Softcore, Source: "game"}
}

// BuildTuningFor is BuildTuning for a resolved mode without overlay rows (softcore: the knob defaults are the rows).
func (c Config) BuildTuningFor(m Mode) (env.Tuning, []string, error) {
	return c.BuildTuningWith(m, nil, "")
}

// BuildTuningWith applies the mode overlay (nil for softcore) of the character's class (lowercase classdata name)
// between the profile and the explicit overrides. An overlay whose mode differs from m is an error.
func (c Config) BuildTuningWith(m Mode, ov *modevars.Overlay, class string) (env.Tuning, []string, error) {
	if !m.valid() {
		return env.Tuning{}, nil, fmt.Errorf("bot config: unknown mode %q", m)
	}
	if ov != nil && ov.Mode != string(m) {
		return env.Tuning{}, nil, fmt.Errorf("bot config: overlay for mode %q used with mode %q", ov.Mode, m)
	}
	return c.buildTuning(ov.Values(class))
}

// classNames are the lowercase class names the overlay files may key by.
func classNames() []string {
	var out []string
	for c := d2.Amazon; c <= d2.Assassin; c++ {
		out = append(out, strings.ToLower(c.String()))
	}
	return out
}

// StartOverlay is the mode known at process start (the operator field, else softcore) and its overlay: the embedded
// data/modevars file for hardcore, nil for softcore. The class of the character is not known yet, so only the shared
// rows apply here; class rows follow with the character (Tuner.SetMode). The registry of knobs must be complete
// (env.RegisterKnobs(resource.Knobs)) before this call, the file is validated against it.
func StartOverlay(c Config) (ModeInfo, *modevars.Overlay, error) {
	mi := ModeFromConfig(c)
	if mi.Mode != Hardcore {
		return mi, nil, nil
	}
	ov, err := modevars.Parse(modevarsdata.Hardcore, string(Hardcore), classNames())
	return mi, ov, err
}

// ModeLine is the start log line: the mode, where it came from and the overlay values applied.
func ModeLine(mi ModeInfo, ov *modevars.Overlay, class string) string {
	if ov == nil {
		return fmt.Sprintf("mode %s (%s): no overlay, knob defaults", mi.Mode, mi.Source)
	}
	return fmt.Sprintf("mode %s (%s): %s; %s", mi.Mode, mi.Source, ov.Summary(class), ov.Describe(class))
}

// Mode is the resolved mode of the character on the game (zero until the first in-game snapshot).
func (r *Runner) Mode() ModeInfo {
	if p := r.mode.Load(); p != nil {
		return *p
	}
	return ModeFromConfig(r.cfg)
}

// noteMode resolves the mode once per character name and logs it.
func (r *Runner) noteMode(snap *d2.Snapshot) {
	if snap == nil || snap.Player == nil || snap.Player.Name == "" {
		return
	}
	p := snap.Player
	if cur := r.mode.Load(); cur != nil && r.modeFor == p.Name && (cur.Source == "game" || !p.HardcoreKnown) {
		return
	}
	mi := ResolveMode(r.cfg, p)
	r.mode.Store(&mi)
	r.modeFor = p.Name
	r.e.Log.Info("mode", "mode", string(mi.Mode), "source", mi.Source, "mismatch", mi.Mismatch)
	if hc, ok := r.d.Fighter.(interface{ SetHardcore(bool) }); ok {
		hc.SetHardcore(mi.Mode == Hardcore)
	}
	if f := r.modeApply.Load(); f != nil {
		if err := (*f)(mi, p.Class); err != nil {
			r.e.Log.Error("mode rows not applied", "err", err)
		}
	}
	if mi.Mismatch {
		r.e.Log.Warn("mode: operator config says hardcore, the game says softcore; the override wins")
	}
}

// ModeApply is called by the runner each time the mode of the loaded character is resolved (the game's own bit,
// else the operator field) with the character's class.
type ModeApply func(mi ModeInfo, class d2.Class) error

// SetModeApply installs the character-load hook (NewModeApply). Nil: the start overlay stays as it is.
func (r *Runner) SetModeApply(f ModeApply) { r.modeApply.Store(&f) }

// ClassKey is the lowercase class name the overlay files key by; a class outside the table is an error naming it.
func ClassKey(c d2.Class) (string, error) {
	k := strings.ToLower(c.String())
	for _, n := range classNames() {
		if n == k {
			return k, nil
		}
	}
	return "", fmt.Errorf("mode rows: unknown character class %s", c)
}

// NewModeApply re-applies the mode overlay to the tuner once the character is known: the shared rows plus the rows
// of the character's class (hardcore), nothing for softcore. Same tables as StartOverlay; an unknown class is an
// error and leaves the start overlay in place.
func NewModeApply(tuner *Tuner, log *slog.Logger) ModeApply {
	return newModeApply(tuner, log, modevarsdata.Hardcore)
}

func newModeApply(tuner *Tuner, log *slog.Logger, hardcore []byte) ModeApply {
	return func(mi ModeInfo, c d2.Class) error {
		class, err := ClassKey(c)
		if err != nil {
			return err
		}
		var ov *modevars.Overlay
		if mi.Mode == Hardcore {
			if ov, err = modevars.Parse(hardcore, string(Hardcore), classNames()); err != nil {
				return err
			}
		}
		if err := tuner.SetMode(mi.Mode, ov.Values(class)); err != nil {
			return err
		}
		log.Info(ModeLine(mi, ov, class), "class", class)
		return nil
	}
}
