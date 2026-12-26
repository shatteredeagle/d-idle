package combat

import (
	"strconv"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear"
)

// Weapon kinds and the placeholder strings of WeaponState (the minute line prints them verbatim).
const (
	WeaponUnknown  = "UNKNOWN" // item data absent: never a guess
	WeaponNone     = "none"    // main hand empty
	WeaponLauncher = "launcher"
	WeaponThrower  = "thrower"
	WeaponMelee    = "melee"
	AmmoNA         = "n/a" // the weapon needs no ammo
)

// WeaponState is the worn weapon and its ammo for the observer's minute line.
type WeaponState struct {
	Kind      string // WeaponUnknown, WeaponNone, WeaponLauncher, WeaponThrower or WeaponMelee
	Type      string // itemtypes code of the main hand ("bow", "swor", "jave"); "" when unknown or empty
	Ammo      int    // quiver (launcher) or stack (thrower) count; 0 when AmmoKnown is false
	AmmoKnown bool   // true only for a launcher or thrower whose item data was read
}

// AmmoText is the minute-line form of the ammo: the count, AmmoNA (melee or empty hand) or WeaponUnknown.
func (w WeaponState) AmmoText() string {
	switch {
	case w.Kind == WeaponUnknown:
		return WeaponUnknown
	case w.AmmoKnown:
		return strconv.Itoa(w.Ammo)
	}
	return AmmoNA
}

// WeaponStateOf classifies the worn gear. known false (item table or inventory unreadable) yields UNKNOWN for both
// fields. A base missing from the gear table is UNKNOWN too, not melee. A launcher whose off hand is not its own
// quiver counts 0 ammo (that is the "launcher without quiver" problem, so it must be visible).
func WeaponStateOf(e gear.Equipped, known bool) WeaponState {
	if !known {
		return WeaponState{Kind: WeaponUnknown}
	}
	if e.Weapon == "" {
		return WeaponState{Kind: WeaponNone}
	}
	typ := e.WeaponType()
	if typ == "" {
		return WeaponState{Kind: WeaponUnknown}
	}
	switch {
	case e.Launcher():
		w := WeaponState{Kind: WeaponLauncher, Type: typ, AmmoKnown: true}
		if _, code, ok := gear.AmmoFor(e.Weapon); ok && e.Offhand == code {
			w.Ammo = e.OffhandQty
		}
		return w
	case e.Thrower():
		return WeaponState{Kind: WeaponThrower, Type: typ, Ammo: e.WeaponQty, AmmoKnown: true}
	}
	return WeaponState{Kind: WeaponMelee, Type: typ}
}

// WeaponState reads the equipped gear and classifies it (see WeaponStateOf). Safe with a nil snapshot.
func (f *Fighter) WeaponState(snap *d2.Snapshot) WeaponState {
	e, ok := f.EquippedGear(snap)
	return WeaponStateOf(e, ok)
}
