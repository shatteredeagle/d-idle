package env

// InvdeskTuning holds the inventory-desk knobs (docs/design/item-verbs.md). Owner: the itemverbs card.
type InvdeskTuning struct {
	// MaxSets is how many gear sets the player may keep per hero (docs/gearsets.md). Owner: the gearsets card.
	MaxSets int
}

func DefaultInvdeskTuning() InvdeskTuning { return InvdeskTuning{MaxSets: 8} }

func invdeskKnobs() []Knob {
	return []Knob{
		{Key: "invdesk.maxSets", Label: "Gear sets per hero", Unit: "sets", Default: 8, Min: 1, Max: 20, NoHandicap: true,
			Desc: "How many named gear sets the player may save per hero on the inventory page (docs/gearsets.md). A set is applied only when the player clicks Apply; the bot never chooses one."},
	}
}
