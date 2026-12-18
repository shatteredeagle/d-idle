package main

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/agency"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/leveler"
	"d2lod-bot/internal/plandata"
	"d2lod-bot/internal/points"
	"d2lod-bot/internal/power"
)

// The automatic allocator on the real bot (docs/autoalloc.md): the build list for the picker, the planner that says what
// a locked build wants next, and the loop that asks the desk to spend one point at a time. The desk does the spending
// by the same verbs and the same legality checks as the Points page.

type allocWire struct {
	db    *data.DB
	caps  *agency.Caps
	kinds map[string]string
	log   *slog.Logger
	mu    sync.Mutex
	seen  map[string]bool // blocker lines already logged
}

func newAllocWire(db *data.DB, log *slog.Logger) *allocWire {
	if db == nil {
		return nil
	}
	caps, err := agency.LoadCaps()
	if err != nil {
		log.Warn("auto-alloc: no capability table, the picker shows no tiers", "err", err)
		return &allocWire{db: db, log: log}
	}
	caps.Overlay(db.SkillByName)
	w := &allocWire{db: db, caps: caps, log: log}
	if p, err := power.Load(); err == nil {
		w.kinds = p.SkillKinds
	}
	return w
}

// tier is the capability tier of a skill by name ("" when unknown or without a table).
func (w *allocWire) tier(name string) (tier, why string, attack bool) {
	if w.caps == nil {
		return "", "", false
	}
	c, ok := w.caps.Lookup(name, w.kinds)
	if !ok {
		return agency.Unsupported, "no capability row: the fighter has no rule for it", false
	}
	return c.Tier, c.Note, c.Role == agency.RoleAttack || c.Role == agency.RoleSummon
}

// builds lists every build file with its class, preview (every row of the table, quest-point rows tagged) and what it needs. A build is experimental when any skill of its
// first levels has an ATTACK or summon skill with no engine support (unsupported). Every other skill that is not supported (utility,
// movement, merely unproven) is listed in Needs as a warning but does not make the build experimental: nearly every build
// would be (the tier is computed from capabilities.json, docs/agency.md).
func (w *allocWire) builds() []points.BuildInfo {
	var out []points.BuildInfo
	cat, _ := plandata.Catalog() // the build catalogue names and describes a table; a table it does not own keeps its file name
	for _, name := range leveler.TableNames() {
		b, err := leveler.LoadBuild(name, "")
		if err != nil {
			continue
		}
		bi := points.BuildInfo{Name: name, Label: strings.ReplaceAll(name, "_", " "), Class: b.Class, Tier: points.BuildSupported}
		if cat != nil {
			if cb, err := cat.BuildForTable(name); err == nil && strings.EqualFold(cb.Class, b.Class) {
				bi.Note = cb.Name + ": " + cb.Identity
			}
		}
		if b.Unproven {
			// An unmeasured table is experimental whatever its skills' tiers say (data key "unproven").
			bi.Tier = points.BuildExperimental
			bi.Note = strings.TrimSpace("Experimental, not measured in a real run. " + bi.Note)
		}
		seen := map[string]bool{}
		for _, r := range b.Rows {
			pr := points.PreviewRow{Clvl: r.Clvl}
			for a, n := range r.Attr {
				if n > 0 {
					if pr.Stats == nil {
						pr.Stats = map[string]int{}
					}
					pr.Stats[leveler.StatKey(a)] = n
				}
			}
			for _, s := range r.Skills {
				t, why, atk := w.tier(s.Skill)
				pr.Skills = append(pr.Skills, points.PreviewSkill{Skill: s.Skill, Points: s.Points, Tier: t, Quest: s.Quest})
				if t != "" && t != agency.Supported && !seen[s.Skill] {
					seen[s.Skill] = true
					bi.Needs = append(bi.Needs, points.Need{Skill: s.Skill, Tier: t, Reason: why})
					if t == agency.Unsupported && atk {
						bi.Tier = points.BuildExperimental
					}
				}
			}
			bi.Preview = append(bi.Preview, pr)
		}
		out = append(out, bi)
	}
	return out
}

// next is the build's remaining steps for the hero, skills first then stats, each group in table order. Skill points are
// the scarce ones (a level gives one, a stat batch five) and they bring the army, so a hero with a pile of unspent stats
// never waits minutes of calm moments for its first skill (user report 2026-11-23, necromancer at clvl 4).
func (w *allocWire) next(build, active string, p *d2.Player) ([]points.Step, error) {
	b, err := w.table(build, active, p)
	if err != nil {
		return nil, err
	}
	have := leveler.HaveFor(w.db, p, nil)
	// same floor the leveler's own path applies; without it the app hero stays at Str 10
	if have.Floor, err = leveler.ClassFloor(p); err != nil {
		return nil, err
	}
	acts, why := b.PlanWhy(have, leveler.DBRule(w.db, leveler.ClassCode(w.db, p.Class.String())), nil)
	w.logBlockers(build, p.Level, why)
	var out []points.Step
	for _, a := range acts {
		if a.Kind == leveler.KindStat {
			out = append(out, points.Step{Kind: "stat", Stat: leveler.StatKey(a.Attr), Name: a.String()})
			continue
		}
		sk := w.db.SkillByName(a.Skill)
		if sk == nil {
			continue
		}
		out = append(out, points.Step{Kind: "skill", Skill: sk.ID, Name: a.Skill, Prereq: a.Prereq})
	}
	return skillsFirst(out), nil
}

// logBlockers writes one line per planned skill the table cannot buy now, naming the blocker, once per build, skill and
// reason (the allocator asks every few seconds).
func (w *allocWire) logBlockers(build string, clvl int, why map[string]string) {
	if w.log == nil || len(why) == 0 {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.seen == nil {
		w.seen = map[string]bool{}
	}
	for skill, reason := range why {
		k := build + "\x00" + skill + "\x00" + reason
		if w.seen[k] {
			continue
		}
		w.seen[k] = true
		w.log.Info("auto-alloc: "+skill+" blocked: "+reason, "build", build, "clvl", clvl, "skill", skill)
	}
}

// table loads the build and resolves the hero's respec target through leveler.ResolveActive, the same call the leveler's
// own table pick makes.
func (w *allocWire) table(build, active string, p *d2.Player) (*leveler.Build, error) {
	b, err := leveler.LoadBuild(build, "")
	if err != nil {
		return nil, err
	}
	return leveler.ResolveActive(b, active, p.Class.String(), func(n string) (*leveler.Build, error) { return leveler.LoadBuild(n, "") })
}

func (w *allocWire) offBuild(build, active string, p *d2.Player) []string {
	b, err := w.table(build, active, p)
	if err != nil {
		return nil
	}
	owned := leveler.OwnedSkills(w.db, p)
	for n := range owned {
		if sk := w.db.SkillByName(n); sk == nil || sk.Page == 0 {
			delete(owned, n)
		}
	}
	return b.OffBuild(owned)
}

// fillAutoAlloc adds the allocator's functions to the desk config.
func fillAutoAlloc(cfg *points.Config, db *data.DB, e *env.Env, log *slog.Logger) {
	w := newAllocWire(db, log)
	if w == nil {
		return
	}
	cfg.Builds, cfg.Next, cfg.OffBuild = w.builds, w.next, w.offBuild
	cfg.DefaultPlan = configuredDefaultPlan(func() string {
		if p := allocBuild.Load(); p != nil {
			return *p
		}
		return ""
	})
	cfg.Respec = func() points.RespecParams {
		t := env.DefaultRespecTuning()
		if e.Tune != nil {
			t = e.Tune.Respec
		}
		return points.RespecParams{BaseGold: t.BaseGold, PerLevel: t.PerLevel, PerRespecPct: t.PerRespecPct, FirstFree: t.FirstFree, MinGold: t.MinGold, MaxGold: t.MaxGold}
	}
	cfg.Logf = func(msg string, kv ...any) { log.Info(msg, kv...) }
}

// allocBuild is the operator's configured leveler table (config levelerBuild, what a scenario's trigger.build writes);
// the backend wiring sets it with setAllocBuild right after it loads the bot config, before wirePoints.
var allocBuild atomic.Pointer[string]

func setAllocBuild(name string) { allocBuild.Store(&name) }

// configuredDefaultPlan is the desk's DefaultPlan: the configured levelerBuild when one is set, else the class default.
// The desk only asks when no plan is locked, so a plan chosen through RecordPlan or POST /api/hero/build still wins
// (points.Store.LockDefault leaves a locked hero alone).
func configuredDefaultPlan(cfgBuild func() string) func(string, int) (string, error) {
	return func(class string, level int) (string, error) {
		name := leveler.ResolveBuild(cfgBuild(), strings.ToLower(class))
		if name == "" {
			return classDefaultPlan(class, level)
		}
		// A configured table that does not load or belongs to another class is an error, never the class default: the
		// run would otherwise spend by a table the operator did not ask for.
		b, err := leveler.LoadBuild(name, "")
		if err != nil {
			return "", fmt.Errorf("configured levelerBuild %q for class %s: %w", name, class, err)
		}
		if !strings.EqualFold(b.Class, class) {
			return "", fmt.Errorf("configured levelerBuild %q belongs to class %s, the hero is class %s", name, b.Class, class)
		}
		return name, nil
	}
}

// classDefaultPlan is the plan table of the class's default build (build-catalog.json "classDefault"); an unknown class
// is an error that names it, never another class's plan.
func classDefaultPlan(class string, _ int) (string, error) {
	cat, err := plandata.Catalog()
	if err != nil {
		return "", err
	}
	b, err := cat.DefaultForClass(class)
	if err != nil {
		return "", err
	}
	return b.DefaultVariant, nil
}

// gameWatcher is the lockstep clock's Watch (d2denv.LateClock, d2dinput.Pacer): fn runs on the goroutine that steps the
// game. On a wall clock it returns nil.
type gameWatcher interface {
	Watch(every time.Duration, fn func()) (stop func())
}

// runAutoAlloc asks the desk for one point every few seconds while a build is locked and Auto-spend is on. The desk checks
// the calm moment, the game's rules and the read-back; this loop only paces it. Under lockstep the pace is virtual time
// (Pacer.Watch): a wall ticker lands at a different tick each run, so two same-seed runs diverged at the first point
// spend (docs/probes/sr-p5-t6-divergence.md). On a wall clock or the original game it is the ticker. The returned stop
// ends either; the ticker also ends with ctx.
func runAutoAlloc(ctx context.Context, clock any, d *points.Desk, every time.Duration) (stop func()) {
	once := func() {
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		d.AutoAllocOnce(cctx)
		cancel()
	}
	if w, ok := clock.(gameWatcher); ok {
		if unwatch := w.Watch(every, func() {
			if ctx.Err() == nil {
				once()
			}
		}); unwatch != nil {
			return unwatch
		}
	}
	t := time.NewTicker(every)
	done := make(chan struct{})
	var closeOnce sync.Once
	go func() {
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-t.C:
				once()
			}
		}
	}()
	return func() { closeOnce.Do(func() { close(done) }) }
}

// skillsFirst keeps each group's order and puts the skill steps before the stat steps.
func skillsFirst(steps []points.Step) []points.Step {
	var skills, stats []points.Step
	for _, st := range steps {
		if st.Kind == "skill" {
			skills = append(skills, st)
		} else {
			stats = append(stats, st)
		}
	}
	return append(skills, stats...)
}
