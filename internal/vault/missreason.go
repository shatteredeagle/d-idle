package vault

// MissWhy is Miss with a reason on the `miss` line (card tabwire: "nowhere", no tab could take the drop; design
// docs/design/vault-tabs-2026-11-28.md 4.4). Replay counts it as any miss; an older binary ignores the field.
func (s *Store) MissWhy(it Item, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := Item{Name: it.Name, Code: it.Code, Quality: it.Quality, Ilvl: it.Ilvl, Value: it.Value, Found: it.Found}
	if m.Value == 0 {
		m.Value = s.opt.Values.Of(&it)
	}
	return s.commit(&event{Ev: "miss", Item: &m, Reason: reason})
}
