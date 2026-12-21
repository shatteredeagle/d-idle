package env

// RespecTuning is the price model of a respec (docs/autoalloc.md section 3). The numbers are PLACEHOLDERS, chosen only
// so the preview on the Points page and the tuning screen looks sane; the real numbers are deliberately not decided yet
// (user, 2026-11-21: only the knobs matter now).
//
//	price = clamp(MinGold, MaxGold, BaseGold + PerLevel x clvl) x (1 + PerRespecPct/100 x paid respecs of this hero)
//
// The first FirstFree respecs of a hero cost nothing (the cheap first one); the escalation counts paid respecs only.
type RespecTuning struct {
	BaseGold     int
	PerLevel     int
	PerRespecPct int
	FirstFree    int
	MinGold      int
	MaxGold      int
	// Driver 1: the free Akara respec chore runs on the d2d backend (the real Akara dialog; the fork verb as the typed fallback).
	// 0 (default): the chore is not wired and nothing is ever clicked (card respecdriver, irreversible hero effect).
	Driver int
	// PlanSwitch 1: the Plan page may change plan by a respec of the player's order (free Akara token first, else gold).
	// 0 (default): the page and POST /api/respec refuse and today's behaviour stays (card planrespecgo).
	PlanSwitch int
}

func DefaultRespecTuning() RespecTuning {
	return RespecTuning{BaseGold: 500, PerLevel: 250, PerRespecPct: 50, FirstFree: 0, MinGold: 1000, MaxGold: 100000}
}

func respecKnobs() []Knob {
	const tag = " PLACEHOLDER number: the model matters, the value is not decided (docs/autoalloc.md)."
	k := func(key, label, unit, desc string, def, max float64) Knob {
		return Knob{Key: "respec." + key, Label: label, Unit: unit, Desc: desc + tag, Default: def, Min: 0, Max: max, NoHandicap: true}
	}
	return []Knob{
		{Key: "respec.driver", Label: "Free Akara respec driver", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "[dark-launch] 1: the free Akara respec (docs/design/respec-2026-11-30.md, docs/respec-driver.md) runs on the d2d backend for a hero with a locked build whose plan data has an enabled respec row: it walks to Akara, picks Reset Stat/Skill Points, confirms Yes, reads the points back, and re-spends toward the target table; the fork verb `debug respec` is only the typed fallback. Irreversible (one token per difficulty). 0 (default): the chore is not wired and nothing is clicked. Card respecdriver, ledger row data/darklaunch/respec.driver.json."},
		{Key: "respec.planSwitch", Label: "Plan page respec", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1: the Plan page can change plan by a respec the player orders (POST /api/respec): the open free Akara respec of the difficulty is spent first, else a paid gold respec from the stash. Irreversible (a token or gold). 0 (default): the button stays closed and a locked plan only changes as today. On in the d.idle app preset (free Akara token only; 2026-12-08), 0 in the lab. Card planrespecgo, ledger row data/darklaunch/respec.planSwitch.json (retired 2026-12-20)."},
		k("baseGold", "Respec base price", "gold", "Fixed part of the price of a respec (all skill and stat points refunded). price = clamp(minGold, maxGold, baseGold + perLevel x level) x (1 + perRespecPct/100 x paid respecs).", 500, 1000000),
		k("perLevel", "Respec price per level", "gold", "Gold added per character level before the escalation.", 250, 100000),
		k("perRespecPct", "Respec escalation", "%", "Percent added to the price for every respec this hero already paid for.", 50, 1000),
		k("firstFree", "Free respecs", "count", "How many of a hero's first respecs cost nothing (they do not count for the escalation). 0 = every respec is paid.", 0, 10),
		k("minGold", "Respec price floor", "gold", "The price before the escalation is at least this.", 1000, 1000000),
		k("maxGold", "Respec price cap", "gold", "The price before the escalation is at most this (0 = no cap).", 100000, 10000000),
	}
}
