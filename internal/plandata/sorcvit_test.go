package plandata_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"d2lod-bot/internal/leveler"
)

// maxLife is the offline model of the hero's max life at clvl from the class base and the build's stat rows only
// (item bonuses ignored, every row's points spent as the table says). Quarter units as in charstats: lifePerLevel 4 is
// 1 per level, lifePerVit 8 is 2 per point. V: the sorc-b probe's own lines (max life 51 at clvl 12, 55 after row 12's
// two vitality points) fit this model for the old table (docs/probes/sorc-b-slow-2026-12-08.md).
func maxLife(t *testing.T, build string, baseLife, lifePerLevel, lifePerVit, clvl int) int {
	t.Helper()
	b, err := leveler.LoadBuild(build, "")
	if err != nil {
		t.Fatal(err)
	}
	vit := 0
	for _, r := range b.Rows {
		if r.Clvl <= clvl {
			vit += r.Attr[2]
		}
	}
	return baseLife + ((clvl-1)*lifePerLevel+vit*lifePerVit)/4
}

// Card sorcvit (card sorcfaith: now the OUR-variant file sorceress_leveling_vitfirst): the table reaches the admission road's caster life floor (100, internal/plandata
// admission.json underground_passage) by clvl 8 and about 190 by clvl 15. Second build: the SoloLeveling Paladin table is
// untouched (its life pinned at the same levels).
func TestSololevelingSorceressLifeMilestones(t *testing.T) {
	const sorc = "sorceress_leveling_vitfirst"
	if got := maxLife(t, sorc, 40, 4, 8, 8); got < 100 {
		t.Errorf("sorceress max life at clvl 8 = %d, want >= 100", got)
	}
	if got := maxLife(t, sorc, 40, 4, 8, 15); got < 190 {
		t.Errorf("sorceress max life at clvl 15 = %d, want >= 190", got)
	}
	b, err := leveler.LoadBuild(sorc, "")
	if err != nil {
		t.Fatal(err)
	}
	var tot [4]int
	for _, r := range b.Rows {
		sum := 0
		for i, v := range r.Attr {
			tot[i] += v
			sum += v
		}
		if want := 5; sum != want {
			t.Errorf("clvl %d spends %d stat points, want %d", r.Clvl, sum, want)
		}
	}
	// stat totals at clvl 30 equal the SoloLeveling ones: strength 38, dexterity 0, vitality 92, energy 15
	if tot != [4]int{38, 0, 92, 15} {
		t.Errorf("stat totals %v", tot)
	}

	const pal = "sololeveling_paladin_hammerdin"
	pb, err := leveler.LoadBuild(pal, "")
	if err != nil {
		t.Fatal(err)
	}
	vit8, vit15 := 0, 0
	for _, r := range pb.Rows {
		if r.Clvl <= 8 {
			vit8 += r.Attr[2]
		}
		if r.Clvl <= 15 {
			vit15 += r.Attr[2]
		}
	}
	if vit8 != 35 || vit15 != 58 {
		t.Errorf("paladin vitality points by clvl 8/15 = %d/%d, want %d/%d (table must not change)", vit8, vit15, 35, 58)
	}
}

// Card sorcfaith: build-sololeveling_sorceress_leveling.json is the faithful SoloLeveling transcription (card slotest),
// byte for byte as before card sorcvit; our own vitality-first variant lives in its own file. Change the hash only
// when SoloLeveling's build itself is re-transcribed.
func TestFaithfulSoloLevelingSorceressUnchanged(t *testing.T) {
	js, err := os.ReadFile("build-sololeveling_sorceress_leveling.json")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(js)
	const want = "8b5bd1ee9ccec14794da94f42dbbc96526e74a2e86834c204f3760f961186b6e"
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Errorf("faithful table sha256 %s, want %s", got, want)
	}
	if !strings.Contains(string(js), "SoloLeveling prior-art repository") {
		t.Error("faithful table lost its SoloLeveling provenance note")
	}
	b, err := leveler.LoadBuild("sololeveling_sorceress_leveling", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := b.Rows[0].Attr; got[2] != 0 {
		t.Errorf("first row attrs %v: SoloLeveling order is energy and strength first, no vitality", got)
	}
	v, err := os.ReadFile("build-sorceress_leveling_vitfirst.json")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(v), "OUR variant") {
		t.Error("variant lost its OPT-IN VARIANT note")
	}
}
