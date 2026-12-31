package env

import "testing"

// Card portalms (owner decision 2026-12-25): the cast guard's exposure is cast plus walk, 2 s each (the lab read of 101
// logs put cast to town at a median of about 2 s; the old 3000 each was an upper bound nobody measured). The knob table
// and the struct default say the same, so the guard of every class reads 4 s.
func TestPortalGuardExposureDefaultsAre2sEach(t *testing.T) {
	for _, key := range []string{"bot.portalCastMs", "bot.portalWalkMs"} {
		found := false
		for _, k := range botKnobs() {
			if k.Key == key {
				found = true
				if k.Default != 2000 {
					t.Errorf("%s default %v, want 2000", key, k.Default)
				}
			}
		}
		if !found {
			t.Errorf("%s knob missing", key)
		}
	}
	b := DefaultBotTuning()
	if b.PortalCastMs != 2000 || b.PortalWalkMs != 2000 {
		t.Errorf("struct defaults cast %d walk %d, want 2000 and 2000", b.PortalCastMs, b.PortalWalkMs)
	}
}
