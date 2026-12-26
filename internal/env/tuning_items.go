package env

// ItemsTuning holds the item-rule switches (ADR 0024). Owner: the town and loot planners.
type ItemsTuning struct {
	// LadderRunewords: 1 tells the planner the engine accepts the ladder-only runewords (the Runes.txt "server" rows:
	// Spirit, Insight, ...). Default 1 since 2026-12-16 (owner go); d2dConfig adds --ladder-runewords from it. Gates,
	// soaks and fidelity runs that need vanilla set 0.
	LadderRunewords int
	// Advisor: 1 shows runeword and cube advice lines on the Return screen (roadmap R14). Advice only, no item is moved.
	Advisor int
	// OneHand2h: 1 lets a 1or2handed weapon base stand in as a one-hander in the pair kit of a class the data allows
	// (internal/gear/onehand2h.json: Barbarian). 0 = every two-hand base is skipped, today.
	OneHand2h int
}

func DefaultItemsTuning() ItemsTuning { return ItemsTuning{LadderRunewords: 1} }

func itemsKnobs() []Knob {
	return []Knob{
		{Key: "items.ladderRunewords", Label: "Ladder-only runewords", Unit: "bool", Default: 1, Min: 0, Max: 1, NoHandicap: true,
			Desc: "1 (default since 2026-12-16, owner go): the planner may socket the ladder-only runewords (Spirit, Insight and the rest of the Runes.txt server rows) and the Return screen shows 'ladder runewords: on'. Set it only together with the fork flag --ladder-runewords (ADR 0024, d.idle mode); read at start. 0 (vanilla): they stay unavailable, as in a gate or fidelity run that sets it."},
		{Key: "items.advisor", Label: "Runeword and cube advice", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "[dark-launch] 1: the Return screen shows up to 3 advice lines from what you own (pack, stash, vault): 'you have the runes for Lore; socket base ...', a cube upgrade path, or the one rune you lack. Lines only: it never moves, sockets or cubes an item. Ladder-only runewords follow items.ladderRunewords. 0 (default): no advice section."},
		{Key: "items.oneHand2h", Label: "1or2handed weapon as one-hander", Unit: "bool", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "[dark-launch] 1: gear.SecondWeaponFor counts a weapons.txt 1or2handed base (two-hand sword, giant sword, bastard sword, claymore, flamberge, gladius and their exceptional and elite versions, 18 rows) as a one-hander, in the main hand and as the second weapon, for a class whose pair skill (Double Swing, Frenzy) the data allows (internal/gear/onehand2h.json: Barbarian; V run decomp80 pairing gate). True two-handers stay skipped. Advice and kit planning only unless the bot decides gear (resource.gearDecisions). U: per-hand damage of such a base worn one-handed (decomp q4 answer 5). Needs gear tables extracted after the column was added (d2tables --force); older caches change nothing. 0 = skip every two-hand base, today."},
	}
}
