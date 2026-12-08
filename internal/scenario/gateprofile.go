package scenario

import (
	"reflect"
	"strings"
)

// SetupGate (SETUP-GATE) is the ledger tag of a run whose setup is a declared fixed gate-state profile (Pre.GateProfile):
// the gear tier plus level, purse, merc, quest words, waypoints and belt, all written before the start, identical every
// run, nothing written after. It sits between SETUP-EQUIPPED (kit only, label Verified) and CHEATED. Owner decision
// 2026-12-08: the label is "Verified from gate", reported apart from strict Verified (docs/process/run-labels.md section 6).
const (
	SetupGate = "SETUP-GATE"
	// GateProfileTagPrefix starts the setup tag that records the profile name: gate_profile=<name>.
	GateProfileTagPrefix = "gate_profile="
)

// GateProfileOf returns the declared gate profile a ledger record's tags name ("" when none).
func GateProfileOf(tags []string) string {
	for _, t := range tags {
		if v, ok := strings.CutPrefix(t, GateProfileTagPrefix); ok {
			return v
		}
	}
	return ""
}

// gateFieldsOnly reports whether the Pre sets nothing beyond the gate-state fields and the gear tier: it zeroes the
// allowed fields on a copy and asks whether anything is left (items, skills, stats, hand binds, summons, a field start, a
// position, difficulty, vault, ether, life percent and the like all leave something).
func (p Pre) gateFieldsOnly() bool {
	q := p
	q.Start, q.Level, q.GearTier, q.KitExtra, q.HeroProfile, q.GateProfile = "", 0, "", nil, "", ""
	q.Gold, q.Stash, q.Waypoints, q.Quests, q.Belt, q.Merc, q.MercLevel = 0, 0, nil, nil, nil, nil, 0
	q.Board, q.BoardAlso, q.FullLife = nil, nil, false
	if p.Start != "" && p.Start != StartTown {
		return false
	}
	switch p.Difficulty {
	case "", "normal":
		q.Difficulty = ""
	}
	return reflect.ValueOf(q).IsZero()
}
