package scenario

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeCorpus writes one set with a stand-in file (plain bytes, not a real save) under a temp corpus.
func fakeCorpus(t *testing.T, key, prov string) (corpus string, body []byte) {
	t.Helper()
	corpus = t.TempDir()
	dir := filepath.Join(corpus, key)
	if err := os.MkdirAll(filepath.Join(dir, "save"), 0o755); err != nil {
		t.Fatal(err)
	}
	body = []byte("fake hero bytes, not a save")
	if err := os.WriteFile(filepath.Join(dir, "save", "Hero.bin"), body, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	set := HeroSet{Version: HeroSetVersion, Key: key, Class: "Paladin", Hero: "Hero", Provenance: prov,
		Run: "job/pg.run/Paladin/1", RunSetup: SetupEarned,
		Files: []HeroSetFile{{Name: "save/Hero.bin", SHA256: hex.EncodeToString(sum[:])}}}
	b, _ := json.Marshal(set)
	if err := os.WriteFile(filepath.Join(dir, "set.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	return corpus, body
}

func TestStageHeroSetMissingKeyNamesKeyAndPath(t *testing.T) {
	corpus := t.TempDir()
	_, err := StageHeroSet(corpus, "pal-clvl-23", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "pal-clvl-23") || !strings.Contains(err.Error(), filepath.Join(corpus, "pal-clvl-23", "set.json")) {
		t.Fatalf("error %v does not name the key and the path", err)
	}
	t.Setenv(HeroCorpusEnv, "")
	if _, err := CorpusFromEnv(); err == nil || !strings.Contains(err.Error(), HeroCorpusEnv) {
		t.Fatalf("unset corpus: %v", err)
	}
}

func TestStageHeroSetCopiesNotOriginal(t *testing.T) {
	corpus, body := fakeCorpus(t, "pal-clvl-23", ProvPlayedClone)
	dest := filepath.Join(t.TempDir(), "data")
	st, err := StageHeroSet(corpus, "pal-clvl-23", dest)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "save", "Hero.bin"))
	if err != nil || string(got) != string(body) {
		t.Fatalf("copy: %v %q", err, got)
	}
	// changing the copy leaves the original alone
	if err := os.WriteFile(filepath.Join(dest, "save", "Hero.bin"), []byte("played on"), 0o600); err != nil {
		t.Fatal(err)
	}
	orig, _ := os.ReadFile(filepath.Join(corpus, "pal-clvl-23", "save", "Hero.bin"))
	if string(orig) != string(body) {
		t.Fatal("the original changed")
	}
	if st.Hero != "Hero" || len(st.SHA256) != 64 {
		t.Fatalf("staged %+v", st)
	}
	// the corpus entry is never a destination
	if _, err := StageHeroSet(corpus, "pal-clvl-23", filepath.Join(corpus, "pal-clvl-23", "work")); err == nil {
		t.Fatal("a destination inside the original was accepted")
	}
	// a corpus file that changed after set.json was written is refused and nothing is copied
	if err := os.WriteFile(filepath.Join(corpus, "pal-clvl-23", "save", "Hero.bin"), []byte("edited"), 0o600); err != nil {
		t.Fatal(err)
	}
	d2 := t.TempDir()
	if _, err := StageHeroSet(corpus, "pal-clvl-23", d2); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("hash mismatch: %v", err)
	}
	if es, _ := os.ReadDir(d2); len(es) != 0 {
		t.Fatal("a refused set left files behind")
	}
}

func TestProvenanceTagInRecord(t *testing.T) {
	for prov, want := range map[string]string{ProvPlayedClone: SetupEarned, ProvLabPlayed: SetupEarned, ProvCreated: SetupCheated, "CHEATED": SetupCheated, "IMPOSSIBLE": SetupImpossible} {
		corpus, _ := fakeCorpus(t, "k1", prov)
		st, err := StageHeroSet(corpus, "k1", t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		res := Result{Tags: []string{SetupEarned, "stat-write"}}
		ApplyStaged(&res, st)
		if SetupTag(res.Tags) != want || res.SaveProv != prov || res.SaveSHA256 != st.SHA256 || res.FromSave != "k1" || res.SavePort != PortCorpus {
			t.Fatalf("%s: tags %v result %+v", prov, res.Tags, res)
		}
		rec := earnedRec("Paladin")
		rec.Setup, rec.SetupTags = SetupTag(res.Tags), res.Tags
		rec.FromSave, rec.SaveRun, rec.SavePort, rec.SaveSHA, rec.SaveProv = res.FromSave, res.SaveRun, res.SavePort, res.SaveSHA256, res.SaveProv
		if err := rec.Validate(); err != nil {
			t.Fatalf("%s: %v", prov, err)
		}
		rec.Setup = SetupEarned // a created save claiming EARNED is refused
		if want != SetupEarned && rec.Validate() == nil {
			t.Fatalf("%s: a non-played hero was accepted as EARNED", prov)
		}
	}
	if _, err := ProvenanceSetup("hand-made"); err == nil {
		t.Fatal("unknown class accepted")
	}
}

// A hero save is a binary kept outside the repo (tools/ci/check.sh forbids it too).
func TestNoSaveFilesInRepoTree(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Skip("not inside the repo tree")
	}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".d2s") {
			t.Errorf("%s: a hero save in the repo tree; keep saves in $%s", p, HeroCorpusEnv)
		}
		return nil
	})
}

// A save that went through a gear verb cannot be declared lab-played or played-clone, whatever the typed word says (review F5).
func TestLabPlayedNeedsAnEarnedProducingRun(t *testing.T) {
	cases := []struct {
		name, prov, run, setup string
		tags                   []string
		ok                     bool
	}{
		{"earned run", ProvLabPlayed, "r1", "EARNED", nil, true},
		{"no run line", ProvLabPlayed, "", "", nil, false},
		{"setup-equipped run", ProvLabPlayed, "r1", "SETUP-EQUIPPED", nil, false},
		{"earned word, gear tag", ProvLabPlayed, "r1", "EARNED", []string{"gear_tier=Paladin/T18"}, false},
		{"lower-case gear tag", ProvLabPlayed, "r1", "earned", []string{"Gear-Tier"}, false},
		{"upper-case gear tier tag", ProvPlayedClone, "", "", []string{"GEAR_TIER=Paladin/T18"}, false},
		{"played clone, no run", ProvPlayedClone, "", "", nil, true},
		{"setup-equipped save", ProvSetupEquipped, "r1", "SETUP-EQUIPPED", []string{"gear_tier=Paladin/T18"}, true},
	}
	for _, c := range cases {
		corpus, _ := fakeCorpus(t, "k1", c.prov)
		p := filepath.Join(corpus, "k1", "set.json")
		b, _ := os.ReadFile(p)
		var set HeroSet
		_ = json.Unmarshal(b, &set)
		set.Run, set.RunSetup, set.RunSetupTags = c.run, c.setup, c.tags
		b, _ = json.Marshal(set)
		_ = os.WriteFile(p, b, 0o600)
		_, err := LoadHeroSet(corpus, "k1")
		if (err == nil) != c.ok {
			t.Errorf("%s: ok=%v err=%v", c.name, c.ok, err)
		}
	}
}

// IsGearTag is case-insensitive: the earned-chain guard once compared an upper-cased tag with a lower-case constant.
func TestIsGearTagAnyCase(t *testing.T) {
	for _, tag := range []string{"SETUP-EQUIPPED", "setup-equipped", "gear-tier", "GEAR-TIER", "gear_tier=Paladin/T18", "GEAR_TIER=Paladin/T18"} {
		if !IsGearTag(tag) {
			t.Errorf("%q not a gear tag", tag)
		}
	}
	for _, tag := range []string{"EARNED", "CHEATED", "worn", ""} {
		if IsGearTag(tag) {
			t.Errorf("%q is a gear tag", tag)
		}
	}
}

// A staged gear run keeps SETUP-EQUIPPED over an EARNED source save; a CHEATED source stays CHEATED.
func TestStagedGearRunStaysSetupEquipped(t *testing.T) {
	res := Result{Tags: []string{SetupEquipped, GearTierTagPrefix + "Paladin/T18"}}
	ApplyStaged(&res, StagedSave{Setup: SetupEarned, Key: "k", SHA256: strings.Repeat("a", 64), Provenance: ProvLabPlayed})
	if SetupTag(res.Tags) != SetupEquipped || GearTierOf(res.Tags) != "Paladin/T18" {
		t.Errorf("tags %v", res.Tags)
	}
	res = Result{Tags: []string{SetupEquipped, GearTierTagPrefix + "Paladin/T18"}}
	ApplyStaged(&res, StagedSave{Setup: SetupCheated, Key: "k", SHA256: strings.Repeat("a", 64), Provenance: ProvCreated})
	if SetupTag(res.Tags) != SetupCheated {
		t.Errorf("a created source must stay CHEATED: %v", res.Tags)
	}
}
