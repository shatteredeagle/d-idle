package town

// Card potionact (SoloLeveling idea, TASK-1908): vendor potion stock rises with the act, so a hero with a later act open buys
// potions there instead of in the town it happens to stand in. TODAY (read 2026-12-05, V by reading internal/town/chores.go and
// shop.go): every chore buys in the town the hero stands in (ActOfLevel(s.Player.Area)); nothing walks to another act's town for
// potions. The chooser below is the pure half; the walk (waypoint to the act's town and back) is a later card. Before Andariel
// is dead only Act 1 is open, so this changes nothing for the Andariel gate cell.

// PotionActFor picks the town to buy potions in: the newest act up to unlocked (1..5) whose shop NPC is reachable. reachable
// reports whether the act's shop can be walked to now (fake town in tests, the waypoint and quest state live); nil means all.
// It returns 0 when no act qualifies (the caller keeps its current town). Acts without a Shop entry are skipped.
func PotionActFor(unlocked int, reachable func(act int) bool) int {
	unlocked = min(unlocked, len(Acts))
	for act := unlocked; act >= 1; act-- {
		if len(Acts[act-1].Shop) == 0 {
			continue
		}
		if reachable != nil && !reachable(act) {
			continue
		}
		return act
	}
	return 0
}
