// Package effcfg resolves the EFFECTIVE configuration of a run: the d2d argv, the engine capabilities that argv must
// produce, every tuning knob after layering, the plan source, the environment that changes behaviour and the engine pin,
// as one JSON with a short hash (docs/process/effective-config.md). It observes the layers; it does not merge them into one
// system. Nothing here starts a process, reads the network or touches a game.
package effcfg

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"d2lod-bot/internal/apppreset"
	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/bot"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/resource"
	"d2lod-bot/internal/scenario"
)

const Schema = 1

// Modes of Resolve.
const (
	ModeApp      = "app"      // the packaged app: ladder preset, d.idle overlay on, the bundle's d2d flags
	ModeLab      = "lab"      // the Proving Ground default: code defaults, measured-run policy, lockstep
	ModeScenario = "scenario" // one row of tools/provingground/scenarios
)

// Layer names recorded as the source of a knob value.
const (
	SrcDefault  = "default"
	SrcPlayer   = "app-player-preset"
	SrcDIdle    = "app-didle-preset"
	SrcConfig   = "config-file"
	SrcDash     = "dashboard"
	SrcRow      = "scenario-row"
	SrcEnvKnobs = "env D2SCEN_KNOBS"
	SrcMeasured = "measured-run policy (D2BOT_RUN)"
	SrcPreset   = "run preset (bot.presetGear)"
)

// Input says what to resolve. Zero Getenv reads the process environment.
type Input struct {
	Mode       string
	Row        string // scenario id for ModeScenario
	Class      string // class name for a scenario's setup ("" = the row's first matrix class; none is an error)
	Repo       string // repository root (release/fork-pins.json, the scenario dir); "" = the working directory
	StateDir   string // optional instance state dir: its tuning.json (dashboard edits) is layered over the preset and config, as the bot does
	ConfigFile string // optional bot config JSON (its "tuning" and "profile" are layered); "" = none
	Getenv     func(string) string
	// Scenarios are the loaded rows (ModeScenario); the CLI loads them from Repo.
	Scenarios []scenario.Scenario
}

// KnobValue is one knob after layering.
type KnobValue struct {
	Value  float64 `json:"value"`
	Source string  `json:"source"`
}

// Engine is what d2d is started with and what it must then report in `caps`.
type Engine struct {
	Pin          Pin      `json:"pin"`
	Argv         []string `json:"argv"`                    // the flags d2d gets (the bot's own --managed arguments excluded)
	SetupArgv    []string `json:"setup_argv,omitempty"`    // scenario rows only: the SETUP d2d of the runner
	CapsExpected []string `json:"caps_expected,omitempty"` // capabilities the features of this mode need (sorted)
}

// Pin is release/fork-pins.json: the engine the bundle and the lab run.
type Pin struct {
	Repo   string `json:"repo"`
	Tag    string `json:"tag"`
	Commit string `json:"commit"`
}

// Plan says where the hero's plan comes from.
type Plan struct {
	Source     string `json:"source"`
	Build      string `json:"build,omitempty"`
	TablesHash string `json:"tables_hash"` // hash of the embedded plan data (internal/plandata)
}

// Unlock is one earned automation in the app config (data/unlocks/automations.json): the app starts with it locked, and
// Knobs are what the bot lays for a hero that has earned it (internal/automation). The knob table of the dump shows them at
// their locked value.
type Unlock struct {
	ID              string             `json:"id"`
	LockedByDefault bool               `json:"locked_by_default"`
	Unlock          string             `json:"unlock"`
	Knobs           map[string]float64 `json:"knobs"`
}

// Config is the whole resolved configuration. Hash covers everything but itself.
type Config struct {
	Schema   int                  `json:"schema"`
	Mode     string               `json:"mode"`
	Row      string               `json:"row,omitempty"`
	Overlay  bool                 `json:"overlay"` // d.idle mode: the app's table fragments are on
	Engine   Engine               `json:"engine"`
	Knobs    map[string]KnobValue `json:"knobs"`
	Env      map[string]string    `json:"env"`
	Plan     Plan                 `json:"plan"`
	Unlocks  []Unlock             `json:"unlocks,omitempty"` // app mode: the earned automations, locked until a hero or the account earns them
	Warnings []string             `json:"warnings,omitempty"`
	Hash     string               `json:"hash"`
}

// BehaviourEnv are the variables that change what a run does; Env records each as the run would see it.
var BehaviourEnv = []string{"D2BOT_RUN", "D2D_MEASURED_RUN", "D2_OVERLAY_DIR", "D2BOT_GEAR", "D2SCEN_KNOBS", "D2BOT_CONFIG"}

// Resolve builds the effective configuration for in.
func Resolve(in Input) (Config, error) {
	getenv := in.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	repo := in.Repo
	if repo == "" {
		repo = "."
	}
	c := Config{Schema: Schema, Mode: in.Mode, Row: in.Row, Env: map[string]string{}}
	pin, err := ReadPin(repo)
	if err != nil {
		return c, err
	}
	c.Engine.Pin = pin
	th, err := tablesHash()
	if err != nil {
		return c, err
	}
	c.Plan.TablesHash = th

	var layers []layer
	measured := false
	var runLayers []layer // lab and scenario: the row and env knobs, applied after the config file (see below)
	switch in.Mode {
	case ModeApp:
		c.Overlay = true
		c.Engine.Argv = AppArgv()
		layers = append(layers, layer{SrcPlayer, apppreset.PlayerTuning}, layer{SrcDIdle, apppreset.DIdleTuning})
		c.Plan.Source = "class default plan unless the player chose one (internal/points autoalloc)"
		cat, err := automation.Shipped()
		if err != nil {
			return c, err
		}
		for _, a := range cat.Automations {
			c.Unlocks = append(c.Unlocks, Unlock{ID: a.ID, LockedByDefault: true, Unlock: a.UnlockText, Knobs: a.Knobs})
		}
		for _, n := range BehaviourEnv {
			c.Env[n] = ""
		}
		for _, n := range []string{"D2BOT_RUN", "D2D_MEASURED_RUN"} {
			if getenv(n) != "" {
				c.Warnings = append(c.Warnings, n+" is set in this environment; the bundle launcher strips it (cmd/didlebundle StaleMeasured), so it is not part of the app config")
			}
		}
		c.Env["D2_OVERLAY_DIR"] = "set by the launcher (bundle overlay dir); d2bot --overlay-dir"
	case ModeLab, ModeScenario:
		var needs []string
		var rowKnobs map[string]any
		vault := false
		c.Plan.Source = "the row's goals and build; class default when the build is empty"
		if in.Mode == ModeScenario {
			s, ok := findRow(in.Scenarios, in.Row)
			if !ok {
				return c, fmt.Errorf("effcfg: no scenario row %q", in.Row)
			}
			class := in.Class
			if class == "" && len(s.Matrix.Classes) > 0 {
				class = s.Matrix.Classes[0] // the fast tier's class
			}
			if class == "" {
				return c, fmt.Errorf("effcfg: row %s: no class (none given and the row's matrix lists none); there is no default class", s.ID)
			}
			su, err := scenario.BuildSetup(s, class, 1)
			if err != nil {
				return c, fmt.Errorf("effcfg: row %s: %w", s.ID, err)
			}
			needs, vault, rowKnobs = s.Needs, su.VaultVerbs, su.Tuning
			c.Plan.Build = s.Trigger.Build
			c.Engine.SetupArgv = scenario.SetupD2DArgs(needs, vault)
			c.Engine.CapsExpected = scenarioCaps(needs)
		}
		c.Engine.Argv = scenario.BotD2DArgs(needs, vault)
		// The runner sets D2BOT_RUN on every measured run; gearpolicy.go then lays gear and points decisions under the row
		// unless bot.presetGear says otherwise (D2BOT_GEAR=bot forces them). Laid below, once the config layers are known.
		measured = true
		m := map[string]float64{}
		for k, v := range rowKnobs {
			f, ok := knobNum(v)
			if !ok {
				return c, fmt.Errorf("effcfg: row %s: knob %s has a non-numeric value %v", in.Row, k, v)
			}
			m[k] = f
		}
		if len(m) > 0 {
			runLayers = append(runLayers, layer{SrcRow, m})
		}
		e := map[string]float64{}
		for k, v := range scenario.EnvKnobs(nil, getenv("D2SCEN_KNOBS")) {
			e[k] = v.(float64)
		}
		if len(e) > 0 {
			runLayers = append(runLayers, layer{SrcEnvKnobs, e})
		}
		for _, n := range BehaviourEnv {
			c.Env[n] = getenv(n)
		}
		c.Env["D2BOT_RUN"] = firstNonEmpty(getenv("D2BOT_RUN"), "<set by the runner for every measured run>")
	default:
		return c, fmt.Errorf("effcfg: unknown mode %q (want app, lab or scenario)", in.Mode)
	}

	if in.ConfigFile != "" {
		b, err := os.ReadFile(in.ConfigFile)
		if err != nil {
			return c, fmt.Errorf("effcfg: config file: %w", err)
		}
		cfg, err := bot.ParseConfig(b)
		if err != nil {
			return c, fmt.Errorf("effcfg: config file %s: %w", in.ConfigFile, err)
		}
		if cfg.Profile != "" || cfg.Custom != nil {
			c.Warnings = append(c.Warnings, "the config file names a handicap profile; its knob rows are applied by the bot and are not shown here")
		}
		layers = append(layers, layer{SrcConfig, cfg.Tuning})
	}
	// The runner hands the row's knobs (and D2SCEN_KNOBS) to the bot as the saved tuning.json, which layers over the config
	// file; the measured-run policy is laid under the config file (cmd/d2bot withGearPolicy). TestMergeSitesAgree binds this.
	baseLayers := layers
	layers = append(append([]layer(nil), layers...), runLayers...)

	if in.StateDir != "" {
		saved, err := readSavedTuning(filepath.Join(in.StateDir, "tuning.json"))
		if err != nil {
			return c, err
		}
		layers = append(layers, layer{SrcDash, saved})
	}

	layers = gearLayers(baseLayers, layers, measured, measured && getenv("D2BOT_GEAR") == "bot")
	knobs, err := applyLayers(layers)
	if err != nil {
		return c, err
	}
	c.Knobs = knobs
	if in.Mode == ModeApp {
		c.Engine.CapsExpected = nil // filled from release/features.json by Check; the dump lists what its features need
	}
	c.Hash = c.hash()
	return c, nil
}

// gearLayers adds the gear policy of cmd/d2bot (withGearPolicy, applyRunPresets). withGearPolicy sees the config-level
// preset (base: the layers before the row, env knobs and dashboard) and lays gear and points decisions = bot below
// everything when the preset says measured (0 follows the run marker); applyRunPresets then reads the final preset and,
// for 1 (app) in a measured run, takes both keys back to 0 on top. forced is D2BOT_GEAR=bot.
func gearLayers(base, all []layer, measured, forced bool) []layer {
	if !env.PresetApp(presetGear(base), measured) || forced {
		bot := map[string]float64{apppreset.GearDecisionsKey: 1, apppreset.PointsDecisionsKey: 1}
		all = append([]layer{{SrcMeasured, bot}}, all...)
	}
	if measured && !forced && presetGear(all) == 1 {
		all = append(all, layer{SrcPreset, map[string]float64{apppreset.GearDecisionsKey: 0, apppreset.PointsDecisionsKey: 0}})
	}
	return all
}

// presetGear is bot.presetGear after layers; a layer that does not parse is left to the final applyLayers to report.
func presetGear(layers []layer) int {
	k, err := applyLayers(layers)
	if err != nil {
		return 0
	}
	return int(k["bot.presetGear"].Value)
}

// AppArgv is the d2d argument list of the packaged app, in the order d2bot builds it (d2bot d2dConfig): the toggles, the
// overlay dir, --ladder-runewords when the knob is on, then the bundle's own flags.
func AppArgv() []string {
	a := []string{"--toggle", apppreset.Toggles, "--overlay-dir", "<bundle>/overlay"}
	if apppreset.DIdleTuning["items.ladderRunewords"] != 0 {
		a = append(a, "--ladder-runewords")
	}
	return append(a, strings.Fields(apppreset.D2DArgs)...)
}

func scenarioCaps(needs []string) []string {
	var out []string
	for _, n := range needs {
		for _, p := range []string{"item.", "ground.", "vault.", "read."} {
			if strings.HasPrefix(n, p) {
				out = append(out, n)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

func findRow(all []scenario.Scenario, id string) (scenario.Scenario, bool) {
	for _, s := range all {
		if s.ID == id {
			return s, true
		}
	}
	return scenario.Scenario{}, false
}

func knobNum(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	}
	return 0, false
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

type layer struct {
	src string
	m   map[string]float64
}

var registerMu sync.Mutex

// ensureResourceKnobs registers the resource knobs (internal/resource imports env, so env cannot) unless the process has
// already done it: cmd/d2bot registers them in init and a second registration would list every one of them twice.
func ensureResourceKnobs() {
	registerMu.Lock()
	defer registerMu.Unlock()
	for _, k := range env.Knobs() {
		if k.Key == apppreset.GearDecisionsKey {
			return
		}
	}
	env.RegisterKnobs(resource.Knobs)
}

// applyLayers applies the layers in order over the code defaults and records, per knob, its final value and the last
// layer that set it. An unknown knob key is an error (the bot refuses it too); retired keys are ignored as the bot does.
func applyLayers(layers []layer) (map[string]KnobValue, error) {
	ensureResourceKnobs()
	t := env.DefaultTuning()
	src := map[string]string{}
	for _, l := range layers {
		if err := bot.ApplyOverrides(&t, l.m); err != nil {
			return nil, fmt.Errorf("effcfg: layer %s: %w", l.src, err)
		}
		for k := range l.m {
			src[k] = l.src
		}
	}
	out := map[string]KnobValue{}
	for _, k := range env.Knobs() {
		if _, dup := out[k.Key]; dup {
			continue
		}
		v, err := bot.GetKnob(&t, k)
		if err != nil {
			return nil, fmt.Errorf("effcfg: %w", err)
		}
		s := src[k.Key]
		if s == "" {
			s = SrcDefault
		}
		out[k.Key] = KnobValue{Value: v, Source: s}
	}
	return out, nil
}

// ReadPin reads release/fork-pins.json under repo.
func ReadPin(repo string) (Pin, error) {
	b, err := os.ReadFile(filepath.Join(repo, "release", "fork-pins.json"))
	if err != nil {
		return Pin{}, fmt.Errorf("effcfg: engine pin: %w", err)
	}
	var p Pin
	if err := json.Unmarshal(b, &p); err != nil {
		return Pin{}, fmt.Errorf("effcfg: engine pin: %w", err)
	}
	if p.Commit == "" || p.Tag == "" {
		return Pin{}, fmt.Errorf("effcfg: release/fork-pins.json has no tag or commit")
	}
	return p, nil
}

func tablesHash() (string, error) {
	h := sha256.New()
	var names []string
	err := fs.WalkDir(plandata.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, p)
		}
		return err
	})
	if err != nil {
		return "", fmt.Errorf("effcfg: plan data: %w", err)
	}
	if len(names) == 0 {
		return "", fmt.Errorf("effcfg: the embedded plan data is empty")
	}
	sort.Strings(names)
	for _, n := range names {
		b, err := fs.ReadFile(plandata.FS, n)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s %d\n", n, len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))[:12], nil
}

func (c Config) hash() string {
	c.Hash = ""
	c.Warnings = nil        // environment-dependent notes (D2BOT_RUN, ...) are not part of the config identity
	b, _ := json.Marshal(c) // maps marshal sorted: deterministic
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])[:12]
}

// Verify reports whether c.Hash matches its content (a dump that was edited or truncated fails).
func (c Config) Verify() bool { return c.Hash != "" && c.Hash == c.hash() }

// Overrides lists the knobs a layer other than the code default set, key sorted: the part of a dump that is small enough
// to compare against a golden file and does not change when an unrelated knob's default does.
func (c Config) Overrides() map[string]KnobValue {
	out := map[string]KnobValue{}
	for k, v := range c.Knobs {
		if v.Source != SrcDefault {
			out[k] = v
		}
	}
	return out
}

// readSavedTuning reads the overrides of a saved tuning.json ({"version":N,"data":{"overrides":{...}}}, the bot's
// store.File format). A missing file is no layer.
func readSavedTuning(path string) (map[string]float64, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("effcfg: %w", err)
	}
	var f struct {
		Data struct {
			Overrides map[string]float64 `json:"overrides"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("effcfg: %s: %w", path, err)
	}
	return f.Data.Overrides, nil
}
