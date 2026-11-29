package env

// AgencyTuning holds the knobs of the stat and skill agency work (docs/agency.md, ADR 0020). Owner: the agencyp1a card.
type AgencyTuning struct {
	// AutoAlloc is the automatic skill allocator: 0 off (default), 1 on. A hero whose build is locked (POST /api/hero/build)
	// then gets each new stat and skill point from that build's rows. docs/autoalloc.md.
	AutoAlloc int
}

func DefaultAgencyTuning() AgencyTuning { return AgencyTuning{} }

func agencyKnobs() []Knob {
	return []Knob{
		{Key: "agency.autoAlloc", Label: "Automatic Allocate Skills", Unit: "0/1", Default: 0, Min: 0, Max: 1, NoHandicap: true,
			Desc: "0 (default): off, points are banked for the player. 1: a hero whose build is locked (chosen on the Points page) puts every new stat and skill point where that build's table says, at a calm moment, by verb. A skill the hero cannot use yet is skipped with a visible reason and the point stays banked (docs/autoalloc.md)."},
	}
}
