package bot

import "d2lod-bot/internal/supply"

// bossCancelInputs are the supply and life readings at the moment a boss run is cancelled from outside (card doorfinish): log
// only, so the lab can tell a drink-life or trip-due cancel from an empty belt column. Empty without a snapshot.
func (r *Runner) bossCancelInputs() []any {
	s := r.latest()
	if s == nil || s.Player == nil {
		return nil
	}
	kv := []any{"lifePct", s.Player.LifePct(), "antidotes", r.antidotes(s)}
	if c, known := r.supplyCount(s); known {
		kv = append(kv,
			"healing", c.Belt[supply.HP]+c.Pack[supply.HP], "rejuv", c.Belt[supply.RV]+c.Pack[supply.RV],
			"beltHealing", c.Belt[supply.HP], "beltRejuv", c.Belt[supply.RV], "beltMana", c.Belt[supply.MP])
	}
	return kv
}
