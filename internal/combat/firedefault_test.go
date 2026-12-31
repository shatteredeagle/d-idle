package combat

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// The Sorceress default is the fire profile (owner decision A6, 2026-12-24); the data row carries "default".
func TestSorceressDefaultIsFire(t *testing.T) {
	for _, id := range []Build{"", "sorceress"} {
		p, err := LookupProfile(d2.Sorceress, id)
		if err != nil || p.ProfileID() != "sorceress/fire" {
			t.Fatalf("Sorceress %q = %v, %v; want sorceress/fire", id, p, err)
		}
	}
}

func TestExplicitBuildsUnchanged(t *testing.T) {
	for _, c := range []struct {
		class d2.Class
		id    Build
		want  string
	}{
		{d2.Sorceress, "blizzard", "sorceress/blizzard"},
		{d2.Sorceress, "lightning", "sorceress/lightning"},
		{d2.Sorceress, "nova", "sorceress/nova"},
		{d2.Sorceress, "nosuchbuild", ""},
		{d2.Paladin, "", "paladin"},
		{d2.Paladin, "hammerdin", "paladin/hammerdin"},
		{d2.Paladin, "blizzard", "paladin"},
	} {
		p, err := LookupProfile(c.class, c.id)
		if c.want == "" {
			if err == nil || !strings.Contains(err.Error(), "nosuchbuild") {
				t.Errorf("%v %q: want an error naming the build, got %v, %v", c.class, c.id, p, err)
			}
			continue
		}
		if err != nil || p.ProfileID() != c.want {
			t.Errorf("%v %q = %v, %v; want %s", c.class, c.id, p, err, c.want)
		}
	}
}

func TestOneDefaultPerClass(t *testing.T) {
	if err := validateDefaults([]Profile{{Class: "sorceress", Build: "a", Default: true}, {Class: "sorceress", Build: "b", Default: true}}); err == nil {
		t.Fatal("two defaults in one class accepted")
	}
}
