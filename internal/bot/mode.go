package bot

import (
	"fmt"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/env"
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

// BuildTuningFor is BuildTuning for a resolved mode. No mode rows exist yet (card hcrows), so every mode builds the
// same Tuning; the mode overlay is applied here, between the profile and the explicit overrides, once rows exist.
func (c Config) BuildTuningFor(m Mode) (env.Tuning, []string, error) {
	if !m.valid() {
		return env.Tuning{}, nil, fmt.Errorf("bot config: unknown mode %q", m)
	}
	return c.BuildTuning()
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
	if mi.Mismatch {
		r.e.Log.Warn("mode: operator config says hardcore, the game says softcore; the override wins")
	}
}
