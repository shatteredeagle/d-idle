package bot

import "time"

// watchdog is the absence watchdog of the invariant monitor (card whymvp1): rows that fire on something that did NOT happen
// or that happened in the wrong place, which the facts-per-tick rows above cannot see. Thresholds are the rows' own
// (Secs, Count); the facts carry quest ids and boss names read from the board data, so no row names a class or boss.
// Caller holds m.mu. hit is the tick's hit function.
func (m *invMon) watchdog(f invFacts, hit func(name, format string, a ...any)) {
	r := invRowOf("boss-gate-unevaluated")
	seen := map[string]bool{}
	for _, q := range f.bossReady {
		seen[q] = true
		if m.readySince == nil {
			m.readySince = map[string]time.Time{}
		}
		since, ok := m.readySince[q]
		if !ok {
			since = f.now
			m.readySince[q] = since
		}
		ref := since
		if ev := m.gateEval[q]; ev.After(ref) {
			ref = ev
		}
		if d := f.now.Sub(ref); d >= r.dur() {
			hit(r.Name, "quest=%s ready for=%ds no gate evaluation since=%s", q, int(f.now.Sub(since).Seconds()), evalAge(m.gateEval[q], f.now))
		}
	}
	for q := range m.readySince {
		if !seen[q] {
			delete(m.readySince, q)
		}
	}

	for _, k := range f.bossKills {
		if !k.InChunk {
			hit("boss-killed-outside-chunk", "boss=%q quest=%s no live run was working a chunk of it", k.Boss, k.Quest)
		}
	}

	r = invRowOf("gate-flapping")
	for q, tog := range m.gateTog {
		for len(tog) > 0 && f.now.Sub(tog[0]) > r.dur() {
			tog = tog[1:]
		}
		m.gateTog[q] = tog
		if len(tog) >= r.Count {
			hit(r.Name, "quest=%s toggles=%d window=%ds", q, len(tog), r.Secs)
		}
	}
}

func evalAge(t, now time.Time) string {
	if t.IsZero() {
		return "never"
	}
	return now.Sub(t).Round(time.Second).String()
}
