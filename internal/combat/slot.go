package combat

import (
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/delivery"
	"d2lod-bot/internal/loadout"
)

// LoadoutFunc writes the rotation of the hero's loadout (card loadoutexec, design 4.1): the second writer of the
// type the Fighter reads, beside the profile adapter. pr is the profile the hero's build selects (the example);
// known is the hero's skill set. An error makes the Fighter play the profile (logged once per message).
type LoadoutFunc func(p *d2.Player, pr *Profile, known func(string) bool) (delivery.Rotation, loadout.Origin, error)

type loadoutState struct {
	experimental atomic.Bool  // the last rotation came from an own or Auto loadout: the breaker may demote (expect.go)
	origin       atomic.Value // loadout.Origin of the last rotation, for the one change line

	mu      sync.Mutex
	demoted map[string]time.Time // skill -> end of its back-off, published for the loadout page (DemotedSkills)
	words   wordState            // the loadout words in play (words.go)
}

func (s *loadoutState) noteDemoted(skill string, until time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.demoted == nil {
		s.demoted = map[string]time.Time{}
	}
	s.demoted[skill] = until
}

// DemotedSkills lists, sorted, the skills the expectation breaker has set aside right now (card loadoutwire: the
// loadout page shows a plain note for each). Empty unless the breaker acts (mode 2). Safe from another goroutine.
func (f *Fighter) DemotedSkills() []string {
	if f.expectMode() != expectDemote {
		return nil
	}
	now := f.now()
	f.ld.mu.Lock()
	defer f.ld.mu.Unlock()
	var out []string
	for n, t := range f.ld.demoted {
		if now.Before(t) {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

// LoadoutExample is what the loadout page needs from the Fighter for a hero: the profile its build selects (the class
// example) and the skills it can use by name. A hero without a profile is the selection error, never another class.
func (f *Fighter) LoadoutExample(p *d2.Player) (*Profile, map[string]SkillSpec, error) {
	pr, err := SelectProfile(p, f.cat, f.Build) // the selection the Fighter plays by (profileFor)
	if err != nil {
		return nil, nil, err
	}
	return pr, KnownSkills(p, f.cat, nil), nil
}

// BasicAttack is the name of the plain attack, the fixed last row of every loadout that every hero has.
func BasicAttack() string { return meleeSpec().Name }

// SideLoops reports whether part of the profile's play runs in a side loop that does not read loadout slots yet
// (summons, curses, corpses, traps: design section 2). Such a class shows its example read-only.
func (p *Profile) SideLoops() bool {
	return p.Necro != nil || p.Minions != nil || len(p.Marks) > 0 || len(p.Traps) > 0
}

var loggedLoadoutErr sync.Map

// rotationFor is the one place the Fighter asks for its rotation (upkeep groups, attack order, aura ladder). With no
// loadout wired, or on an error, it is the profile's Rotation, unchanged. An own slot with words is in it only while
// its words hold (words.go).
func (f *Fighter) rotationFor(p *d2.Player, pr *Profile, known func(string) bool) delivery.Rotation {
	if f.Loadout == nil || pr == noProfile {
		f.ld.experimental.Store(false)
		return pr.Rotation(p.Level, known)
	}
	r, origin, err := f.Loadout(p, pr, known)
	if err != nil {
		if _, seen := loggedLoadoutErr.LoadOrStore(err.Error(), true); !seen {
			f.log().Error("combat loadout failed, playing the example", "err", err, "profile", pr.ProfileID())
		}
		f.ld.experimental.Store(false)
		return pr.Rotation(p.Level, known)
	}
	f.ld.experimental.Store(origin.Experimental())
	if prev, _ := f.ld.origin.Swap(origin).(loadout.Origin); prev != origin {
		f.log().Info("combat loadout", "origin", string(origin), "profile", pr.ProfileID(), "slots", len(r.Slots))
	}
	return f.narrowWords(p, r)
}

// NewLoadout builds the Fighter's LoadoutFunc from a file source (the per-hero store; nil file = follow the example),
// the capability table and an optional Auto source (the planner, nil when not wired). Libraries are built once per
// profile. The class of the hero is the selected profile's class, never another one.
func NewLoadout(file func(class string) (*loadout.File, error), caps *loadout.Caps, auto func(p *d2.Player, class string) (*loadout.Preset, error)) LoadoutFunc {
	var mu sync.Mutex
	libs := map[*Profile]*loadout.Library{}
	return func(p *d2.Player, pr *Profile, known func(string) bool) (delivery.Rotation, loadout.Origin, error) {
		f, err := file(pr.Class)
		if err != nil {
			return delivery.Rotation{}, "", err
		}
		if f == nil {
			f = loadout.Example(pr.Class)
		}
		mu.Lock()
		lib, ok := libs[pr]
		if !ok {
			lib, err = ClassLibrary(pr, nil)
			if err != nil {
				mu.Unlock()
				return delivery.Rotation{}, "", err
			}
			libs[pr] = lib
		}
		mu.Unlock()
		if auto != nil {
			l := *lib
			l.Auto = func() (*loadout.Preset, error) { return auto(p, pr.Class) }
			lib = &l
		}
		c, err := loadout.Compile(f, pr.Class, caps, lib, p.Level, known)
		if err != nil {
			return delivery.Rotation{}, "", err
		}
		return c.Rotation, c.Origin, nil
	}
}
