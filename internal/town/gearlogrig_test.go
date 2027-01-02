package town_test

import (
	"testing"

	"d2lod-bot/internal/gear/geartest"
)

func kvMapX(kv []any) map[string]any {
	m := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i].(string)] = kv[i+1]
	}
	return m
}

// The rig's starting character reads end to end: skills by name, supplies counted (needs the game tables, skips without).
func TestBossStartFieldsRig(t *testing.T) {
	geartest.Need(t)
	r := newRig(t)
	s, err := r.W.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	m := kvMapX(r.T.BossStartFields(s))
	for _, k := range []string{"skills", "tp", "tome", "antidotes"} {
		if _, ok := m[k]; !ok {
			t.Errorf("missing %s in %v", k, m)
		}
	}
}
