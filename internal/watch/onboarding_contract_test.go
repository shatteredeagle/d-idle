package watch

import (
	"encoding/json"
	"testing"
	"time"
)

// TestContractShapeOnboarding pins the shape of GET /api/onboarding (card onboardgolden). The idle reply is the floor; the
// loaded one adds the optional fields (art while extracting, an away stretch, a ticked step).
func TestContractShapeOnboarding(t *testing.T) {
	get := func(c OnboardingConfig) []byte {
		t.Helper()
		o, err := NewOnboarding(c)
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(o.View())
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	now := func() time.Time { return time.Unix(1e9, 0) }
	idle := get(OnboardingConfig{Hero: func() string { return "Ana" }, Now: now})
	o, err := NewOnboarding(OnboardingConfig{Now: now})
	if err != nil || len(o.texts.Steps) == 0 {
		t.Fatalf("no steps: %v", err)
	}
	loaded := get(OnboardingConfig{
		Hero:     func() string { return "Ana" },
		Signals:  func() map[string]bool { return map[string]bool{o.texts.Steps[0].ID: true} },
		Away:     func() (time.Duration, bool) { return 2 * AwayAfter, true },
		Art:      func() (string, int, int) { return "extracting", 3, 10 },
		Chickens: func() int { return 2 },
		Now:      now,
	})
	checkShapeUnion(t, "app-onboarding", idle, loaded)
}
