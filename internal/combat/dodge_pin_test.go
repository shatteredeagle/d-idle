package combat

import (
	"testing"

	"d2lod-bot/internal/d2"
)

// Pin for card sorcdodge (lab prep run 2026-12-17, evid.missile-dodge Sorceress/11 RED, Paladin/11 GREEN). Today's
// classification, fixed so a later change is a decision and not a side effect:
//   - class 7 is missiles.txt `spike1` (Blood Moor Quill Rat spikes; named in docs/probes/darklaunch-ready-combat-2026-12-03.md
//     from the lab evidence lines, S here, the id-to-name row itself is not re-read offline). Its name has no firewall,
//     hydra, chaos or lightning substring, so it is MissileOther by design and noteMissilesUnmet logs seen-other-kind.
//   - class 320 (the Paladin run, seen-far) must be a dangerous kind; which row it is, is U (no tables offline).
//     The Gloam rows (willowisplightningbolt, chainlightning; V mpqcat monstats.txt per the scenario note) are lightning.
//
// Not a claim that spike1 should stay "other"; it only fixes what the table does today.
func TestMissileKindPinSpikeVsLightning(t *testing.T) {
	names := map[int]string{7: "spike1", 320: "chainlightning"} // 320: stand-in for a lightning-kind row (U)
	for _, c := range []struct {
		class int
		want  d2.MissileKind
	}{
		{7, d2.MissileOther},
		{320, d2.MissileLightning},
	} {
		if got := d2.MissileKindByName(names[c.class]); got != c.want {
			t.Errorf("class %d (%s): kind %v, want %v", c.class, names[c.class], got, c.want)
		}
	}
	if d2.MissileKindByName("willowisplightningbolt") != d2.MissileLightning {
		t.Error("Gloam bolt must stay lightning")
	}
}
