package combat

import (
	"sync"
	"sync/atomic"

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
}

var loggedLoadoutErr sync.Map

// rotationFor is the one place the Fighter asks for its rotation (upkeep groups, attack order, aura ladder). With no
// loadout wired, or on an error, it is the profile's Rotation, unchanged.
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
	return r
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
