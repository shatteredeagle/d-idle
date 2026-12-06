package merc

import "d2lod-bot/internal/env"

// Knobs is the policy configuration, the merc.* tuning group (docs/knobs.md).
type Knobs struct {
	ReviveMaxPerHour  int
	ReviveGoldMult    int
	StopDeathsPerHour int
	StopGoldMult      int
	HireGoldMult      int
	FreeRogueOnly     bool
	ReplaceAtAct2     bool
	SwapGainPct       int
	ReqStrDex         bool
	PotionLifePct     int
	KitReservePct     int
	GoldFarmMaxLevel  int

	KitReservePctFullKit, GoldFarmBudgetMin, GoldFarmCooldownMin int

	// The revive reserve in gold by player clvl band (see ReviveReserve); the hire keeps KitReservePct.
	ReviveReserveLow, ReviveReserveHigh, ReviveReserveClvl int

	// RehireRatio: see ShouldHire; 0 = never rehire.
	RehireRatio int

	// EarlyHireLevel: see ShouldHire; 0 = off (card mercwhen).
	EarlyHireLevel int
}

// KnobsFrom converts the env tuning group.
func KnobsFrom(t env.MercTuning) Knobs {
	return Knobs{t.ReviveMaxPerHour, t.ReviveGoldMult, t.StopDeathsPerHour, t.StopGoldMult, t.HireGoldMult,
		t.FreeRogueOnly != 0, t.ReplaceAtAct2 != 0, t.SwapGainPct, t.ReqStrDex != 0, t.PotionLifePct, t.KitReservePct, t.GoldFarmMaxLevel,
		t.KitReservePctFullKit, t.GoldFarmBudgetMin, t.GoldFarmCooldownMin, t.ReviveReserveLow, t.ReviveReserveHigh, t.ReviveReserveClvl, t.RehireRatio, t.EarlyHireLevel}
}

// DefaultKnobs are the defaults of env.DefaultMercTuning.
func DefaultKnobs() Knobs { return KnobsFrom(env.DefaultMercTuning()) }
