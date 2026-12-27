package scenario

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func officialRow(class, tier string) Scenario {
	s := baseScenario()
	s.ID = "official." + strings.ToLower(class) + "-andariel"
	s.Matrix = Matrix{Classes: []string{class}, Seeds: []int64{1001}}
	s.Pre.FromSave, s.Pre.GearTier = "clone-"+strings.ToLower(class), class+"/"+tier
	s.Budget = Budget{VirtualMin: 900, StopOn: StopOnBossKilled}
	s.Assert = []Assert{{Kind: ANoWrites}, {Kind: ABossKilled, Code: "Andariel"}}
	return s
}

func TestOfficialRowValidates(t *testing.T) {
	for _, c := range [][2]string{{"Paladin", "T10"}, {"Sorceress", "T18"}} {
		if err := officialRow(c[0], c[1]).Validate(); err != nil {
			t.Errorf("%s: %v", c[0], err)
		}
	}
}

func TestOfficialRowFromTownValidates(t *testing.T) {
	s := officialRow("Paladin", "T18")
	s.Pre.FromSave = ""
	s.Pre.HeroProfile, s.Pre.Level, s.Pre.Start = HeroPlayed, 18, StartTown
	if err := s.Validate(); err != nil {
		t.Errorf("from-town row: %v", err)
	}
	s.Pre.Start = StartField
	if err := s.Validate(); err == nil {
		t.Error("a field start without a clone must be refused")
	}
}

func TestOfficialRowRejects(t *testing.T) {
	cases := map[string]func(*Scenario){
		"no stop_on":        func(s *Scenario) { s.Budget.StopOn = "" },
		"stop_on junk":      func(s *Scenario) { s.Budget.StopOn = "tuesday" },
		"no clone":          func(s *Scenario) { s.Pre.FromSave = "" },
		"no kit":            func(s *Scenario) { s.Pre.GearTier = "" },
		"no no_writes":      func(s *Scenario) { s.Assert = s.Assert[1:] },
		"unknown boss":      func(s *Scenario) { s.Assert[1].Code = "Nobody" },
		"stop without kill": func(s *Scenario) { s.Assert = s.Assert[:1] },
		"grace no stop_on":  func(s *Scenario) { s.Budget.StopOn, s.Budget.StopGraceS = "", 30 },
		"witness both":      func(s *Scenario) { s.Witness = &Witness{Commit: "abc", Arm: "x"} },
		"witness neither":   func(s *Scenario) { s.Witness = &Witness{Note: "n"} },
	}
	for name, mut := range cases {
		s := officialRow("Paladin", "T10")
		mut(&s)
		if err := s.Validate(); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestOfficialIdsLiveInOfficialJSON(t *testing.T) {
	if err := CheckOfficialFile("official.x", "/a/loadout.json"); err == nil {
		t.Error("an official id outside official.json must be refused")
	}
	if err := CheckOfficialFile("official.x", "/a/official.json"); err != nil {
		t.Error(err)
	}
	if err := CheckOfficialFile("loadout.x", "/a/loadout.json"); err != nil {
		t.Error(err)
	}
}

func TestShippedOfficialRows(t *testing.T) {
	scs, err := LoadDir(scenarioDir)
	if err != nil {
		t.Fatal(err)
	}
	n := map[string]bool{}
	for _, s := range scs {
		if !IsOfficial(s.ID) {
			continue
		}
		n[s.Matrix.Classes[0]] = true
		if s.Budget.StopOn == "" || len(s.Matrix.Seeds) != 10 {
			t.Errorf("%s: stop_on %q, %d seeds (10 fresh seeds per class)", s.ID, s.Budget.StopOn, len(s.Matrix.Seeds))
		}
		for _, sd := range s.Matrix.Seeds {
			if sd < HeldOutFrom {
				t.Errorf("%s: seed %d is below the held-out range", s.ID, sd)
			}
		}
		if _, _, err := ResolveGearTier(s.Pre.GearTier, s.Matrix.Classes[0]); err != nil {
			t.Error(err)
		}
	}
	if !n["Paladin"] || !n["Sorceress"] {
		t.Errorf("official rows for both classes expected, got %v", n)
	}
}

func TestTargetsDone(t *testing.T) {
	as := []Assert{{Kind: ABossKilled, Code: "Andariel"}, {Kind: AQuestBits, Record: 1, Set: 0x2}}
	if done, unk := TargetsDone(as, map[int]uint16{6: 0, 1: 0}); len(done) != 0 || len(unk) != 0 {
		t.Errorf("fresh clone: %v %v", done, unk)
	}
	done, _ := TargetsDone(as, map[int]uint16{6: 0x1})
	if len(done) != 1 || !strings.Contains(done[0], "Andariel") {
		t.Errorf("boss done: %v", done)
	}
	done, _ = TargetsDone(as, map[int]uint16{1: 0x3})
	if len(done) != 1 || !strings.Contains(done[0], "record 1") {
		t.Errorf("quest bits done: %v", done)
	}
	if _, unk := TargetsDone([]Assert{{Kind: ABossKilled, Code: "Duriel"}}, nil); len(unk) != 1 {
		t.Errorf("an unknown boss is reported: %v", unk)
	}
	if !strings.Contains(TargetDoneReason([]string{"x"}), "target already done in the clone") {
		t.Error("reason text")
	}
}

func resultWith(status, cause string, vmin float64, as ...AssertResult) Result {
	return Result{Status: status, Cause: cause, VirtualMin: vmin, Reason: "orig", Asserts: as}
}

func TestClassifyMeasured(t *testing.T) {
	row := officialRow("Paladin", "T10")
	kill := AssertResult{Kind: ABossKilled, OK: false, Want: "boss killed: Andariel", Got: "0 lines"}
	nw := AssertResult{Kind: ANoWrites, OK: false}
	fought := []byte(`{"msg":"boss run","boss":"Andariel","killed":false}` + "\n")
	cases := []struct {
		name string
		res  Result
		log  []byte
		want string
	}{
		{"stopped at game minute 1 by the harness", resultWith(Blocked, CauseHarness, 1), nil, Void},
		{"SIGTERM", resultWith(Blocked, CauseSignal, 40), nil, Void},
		{"wall cap", resultWith(Blocked, CauseWallCap, 300), nil, Void},
		{"aborted start", resultWith(Blocked, "", 0), nil, Void},
		{"preflight refusal stays blocked", resultWith(Blocked, CausePreflight, 0), nil, Blocked},
		{"no boss decision is void", resultWith(Red, "", 900, kill), []byte(`{"msg":"pace"}` + "\n"), Void},
		{"boss fought and lost is red", resultWith(Red, "", 400, kill), fought, Red},
		{"boss kill line is a decision", resultWith(Red, "", 400, kill), []byte(`{"msg":"combat kill","monster":"Andariel"}` + "\n"), Red},
		{"a write after start is red", resultWith(Red, "", 900, kill, nw), nil, Red},
		{"green stays", resultWith(Green, "", 30), nil, Green},
	}
	for _, c := range cases {
		got := ClassifyMeasured(c.res, row, c.log)
		if got.Status != c.want {
			t.Errorf("%s: %s, want %s (%s)", c.name, got.Status, c.want, got.Reason)
		}
	}
	got := ClassifyMeasured(resultWith(Blocked, CauseHarness, 1), row, nil)
	if !strings.Contains(got.Reason, "game minute 1") || !strings.Contains(got.Reason, "orig") {
		t.Errorf("reason %q", got.Reason)
	}
	plain := baseScenario() // a row without stop_on is never reclassified
	if got := ClassifyMeasured(resultWith(Blocked, CauseSignal, 1), plain, nil); got.Status != Blocked {
		t.Errorf("a row without stop_on: %s", got.Status)
	}
	if Gate([]Result{{Status: Void}}) {
		t.Error("a VOID run does not pass the gate")
	}
}

func TestBossDecision(t *testing.T) {
	for log, want := range map[string]bool{
		`{"msg":"boss run","boss":"Andariel","killed":true}`:        true,
		`{"msg":"boss run","boss":"andariel","killed":false}`:       true,
		`{"msg":"boss run","boss":"Duriel","killed":true}`:          false,
		`{"msg":"combat kill","level":"INFO","monster":"Andariel"}`: true,
		`{"msg":"combat kill","monster":"Fallen"}`:                  false,
		``: false,
	} {
		if got := BossDecision([]byte(log), "Andariel"); got != want {
			t.Errorf("%q: %v", log, got)
		}
	}
}

func TestWitnessReport(t *testing.T) {
	a, b, c := baseScenario(), baseScenario(), baseScenario()
	a.ID, b.ID, c.ID = "a", "b", "c"
	a.Witness = &Witness{Commit: "deadbeef"}
	c.Status, c.PendingReason = "pending", "x"
	with, without := WitnessReport([]Scenario{a, b, c})
	if len(with) != 1 || with[0] != "a" || len(without) != 1 || without[0] != "b" {
		t.Errorf("%v %v", with, without)
	}
}

func TestOfficialGuardAndLabel(t *testing.T) {
	root := t.TempDir()
	in := filepath.Join(root, "tools")
	out := t.TempDir()
	if err := os.MkdirAll(in, 0o755); err != nil {
		t.Fatal(err)
	}
	ok := RepoState{Root: root, Head: "abcdef0123456789", OnMain: true}
	if p := OfficialGuard(in, ok); len(p) != 0 {
		t.Errorf("clean repo, dir inside: %v", p)
	}
	if p := OfficialGuard(out, ok); len(p) != 1 || !strings.Contains(p[0], "outside the repo") {
		t.Errorf("scratch dir: %v", p)
	}
	dirty := ok
	dirty.Dirty = []string{" M x.go"}
	if p := OfficialGuard(in, dirty); len(p) != 1 || !strings.Contains(p[0], "dirty") {
		t.Errorf("dirty: %v", p)
	}
	off := ok
	off.OnMain, off.Note = false, "origin/main not found"
	if p := OfficialGuard(in, off); len(p) != 1 || !strings.Contains(p[0], "not on origin/main") {
		t.Errorf("off main: %v", p)
	}
	if p := OfficialGuard(in, RepoState{}); len(p) != 1 {
		t.Errorf("no repo: %v", p)
	}
	problems := OfficialGuard(out, dirty)
	if _, _, err := OfficialLabel(problems, false, SeedHeldOut); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Errorf("guards failing without the override: %v", err)
	}
	if l, why, err := OfficialLabel(problems, true, SeedHeldOut); err != nil || l != LabelExploratory || why == "" {
		t.Errorf("override: %s %q %v", l, why, err)
	}
	for reg, want := range map[string]string{SeedHeldOut: LabelOfficial, SeedExploratory: LabelDryRun} {
		if l, _, err := OfficialLabel(nil, false, reg); err != nil || l != want {
			t.Errorf("%s: %s %v", reg, l, err)
		}
	}
	if _, _, err := OfficialLabel(nil, false, SeedHeldOutSpent); err == nil {
		t.Error("a spent held-out seed is refused")
	}
}

func TestSeedRegisterOfShippedFile(t *testing.T) {
	b, err := os.ReadFile("../../data/seeds/heldout.json")
	if err != nil {
		t.Fatal(err)
	}
	for seed, want := range map[int64]string{13: SeedExploratory, 101: SeedHeldOutSpent, 104: SeedHeldOutSpent, 411: SeedExploratory, 1001: SeedHeldOut} {
		if got := SeedRegisterOf(b, seed); got != want {
			t.Errorf("seed %d: %s, want %s", seed, got, want)
		}
	}
	if SeedRegisterOf(nil, 1500) != SeedHeldOut || SeedRegisterOf(nil, 7) != SeedExploratory {
		t.Error("the range rule alone")
	}
}

// Every tier of both classes carries a valid entry state and still validates with its items; an entry at or above the gate
// level is what the official rows need.
func TestGearTierEntryBothClasses(t *testing.T) {
	for _, class := range []string{"Paladin", "Sorceress"} {
		f, err := LoadGearTierFile(class)
		if err != nil {
			t.Fatal(err)
		}
		for name, tier := range f.Tiers {
			if len(tier.Items) == 0 {
				t.Errorf("%s/%s lost its items", class, name)
			}
			if tier.Entry == nil || tier.Entry.Clvl < tier.Clvl || tier.Entry.GoldMax <= 0 {
				t.Errorf("%s/%s: entry %+v", class, name, tier.Entry)
			}
		}
	}
}

func TestEntryCheck(t *testing.T) {
	for class, tier := range map[string]string{"Paladin": "T10", "Sorceress": "T18"} {
		gt, label, err := ResolveGearTier(class+"/"+tier, class)
		if err != nil {
			t.Fatal(err)
		}
		p := GearPlan{Label: label, Tier: gt, Entry: gt.Entry}
		e := gt.Entry
		if r := p.EntryCheck(e.Clvl, true); len(r) != 0 {
			t.Errorf("%s at the entry level: %v", class, r)
		}
		if r := p.EntryCheck(e.Clvl+e.ClvlMargin, true); len(r) != 0 {
			t.Errorf("%s at the margin: %v", class, r)
		}
		if r := p.EntryCheck(e.Clvl+e.ClvlMargin+1, true); len(r) != 1 || !strings.Contains(r[0], "above the gate") {
			t.Errorf("%s five levels over: %v", class, r)
		}
		if r := p.EntryCheck(e.Clvl, false); len(r) != 1 || !strings.Contains(r[0], "no merc") {
			t.Errorf("%s without the merc the entry wants: %v", class, r)
		}
		if g := e.GoldTarget(e.GoldMax * 90); g != e.GoldMax {
			t.Errorf("%s gold target %d", class, g)
		}
		if g := e.GoldTarget(5); g != 5 {
			t.Errorf("%s a poor clone keeps its gold: %d", class, g)
		}
	}
	if r := (GearPlan{Label: "X/T1"}).EntryCheck(10, true); len(r) != 1 {
		t.Errorf("a tier with no entry state refuses: %v", r)
	}
}

func TestSetupHashIgnoresEntry(t *testing.T) {
	s := officialRow("Paladin", "T10")
	su, err := BuildSetup(s, "Paladin", 1001)
	if err != nil {
		t.Fatal(err)
	}
	if su.Gear == nil || su.Gear.Entry == nil || su.Gear.Tier.Entry != nil {
		t.Fatalf("the plan carries the entry apart from the tier: %+v", su.Gear)
	}
}

func heroSet(boss string, words map[string]uint16) HeroSet {
	zero := 0
	return HeroSet{ForBoss: boss, QuestWords: words, Clvl: 15, Gold: &zero, Stats: map[string]int{"str": 20}, Merc: &zero, SourceRun: "r1"}
}

func TestHeroSetRecipe(t *testing.T) {
	if err := heroSet("Andariel", map[string]uint16{"6": 0}).checkRecipe(); err != nil {
		t.Error(err)
	}
	if err := heroSet("Andariel", map[string]uint16{"6": 1}).checkRecipe(); err == nil || !strings.Contains(err.Error(), "already done") {
		t.Errorf("a clone with the boss done: %v", err)
	}
	if err := heroSet("Andariel", map[string]uint16{"1": 1}).checkRecipe(); err == nil {
		t.Error("the boss's quest word must be recorded")
	}
	if err := heroSet("Nobody", map[string]uint16{"6": 0}).checkRecipe(); err == nil {
		t.Error("an unknown boss")
	}
	if err := heroSet("", map[string]uint16{"99": 0}).checkRecipe(); err == nil {
		t.Error("a quest record out of range")
	}
	if m := heroSet("Andariel", map[string]uint16{"6": 0}).CheckOfficialRecipe(); len(m) != 0 {
		t.Errorf("complete recipe: %v", m)
	}
	if m := (HeroSet{}).CheckOfficialRecipe(); len(m) != 7 {
		t.Errorf("empty recipe lists everything: %v", m)
	}
}

func TestBossKillPath(t *testing.T) {
	const lev = `{"msg":"combat kill","monster":"Andariel","boss":true,"path":"leveler"}` + "\n"
	const brd = `{"msg":"combat kill","monster":"Andariel","boss":true,"path":"board"}` + "\n"
	const run = `{"msg":"boss run","boss":"Andariel","killed":true,"path":"board"}` + "\n"
	for name, c := range map[string]struct{ log, want string }{
		"leveler only":       {lev, KillPathLeveler},
		"board kill line":    {brd, KillPathBoard},
		"board run wins":     {lev + run, KillPathBoard},
		"unlabelled old log": {`{"msg":"combat kill","monster":"Andariel","boss":true}` + "\n", ""},
		"other monster":      {`{"msg":"combat kill","monster":"Duriel","boss":true,"path":"leveler"}` + "\n", ""},
		"run not killed":     {`{"msg":"boss run","boss":"Andariel","killed":false}` + "\n", ""},
		"empty":              {"", ""},
	} {
		if got := BossKillPath([]byte(c.log), "Andariel"); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// A GREEN that came from the leveler's kill is VOID for a Paladin row and for a Sorceress row (the rule reads the log, not the class).
func TestLevelerKillIsVoid(t *testing.T) {
	for _, cls := range []string{"Paladin", "Sorceress"} {
		row := officialRow(cls, "T10")
		lev := []byte(`{"msg":"combat kill","monster":"Andariel","boss":true,"path":"leveler"}` + "\n")
		got := ClassifyMeasured(resultWith(Green, "", 30), row, lev)
		if got.Status != Void || !strings.Contains(got.Reason, "path=leveler") {
			t.Errorf("%s: %s %q", cls, got.Status, got.Reason)
		}
		blank := resultWith(Green, "", 30)
		blank.Reason = ""
		got = ClassifyMeasured(blank, row, lev)
		if strings.HasSuffix(got.Reason, "()") || !strings.HasSuffix(got.Reason, "it does not count") {
			t.Errorf("%s: empty original reason leaves no empty parentheses: %q", cls, got.Reason)
		}
		withReason := resultWith(Green, "", 30)
		withReason.Reason = "x"
		if got := ClassifyMeasured(withReason, row, lev); !strings.HasSuffix(got.Reason, "it does not count (x)") {
			t.Errorf("%s: original reason kept: %q", cls, got.Reason)
		}
		board := append(lev, []byte(`{"msg":"boss run","boss":"Andariel","killed":true}`+"\n")...)
		if got := ClassifyMeasured(resultWith(Green, "", 30), row, board); got.Status != Green {
			t.Errorf("%s: a board kill stays green: %s", cls, got.Status)
		}
		if got := ClassifyMeasured(resultWith(Green, "", 30), row, []byte(`{"msg":"combat kill","monster":"Andariel","boss":true}`+"\n")); got.Status != Green {
			t.Errorf("%s: an unlabelled old log keeps its reading: %s", cls, got.Status)
		}
	}
}

// TestBossDeathAnyKiller: in a solo game any death of the target counts (owner 2026-12-07), for every class alike.
func TestBossDeathAnyKiller(t *testing.T) {
	hero := `{"msg":"combat kill","monster":"Andariel"}`
	kt := `{"msg":"killtime","monster":"Andariel","total":"41.2s"}`
	other := `{"msg":"killtime","monster":"Duriel","total":"9s"}`
	died := `{"msg":"character died"}`
	for _, c := range []struct {
		name, class, log string
		want             bool
	}{
		{"a hero kill", "Sorceress", hero, true},
		{"a hero kill", "Paladin", hero, true},
		{"a hero kill", "Necromancer", hero, true},
		{"b minion killtime only", "Necromancer", kt, true},
		{"b killtime only", "Sorceress", kt, true},
		{"c no kill", "Paladin", `{"msg":"minute"}`, false},
		{"c no kill", "Necromancer", ``, false},
		{"d other boss", "Sorceress", other, false},
		{"d other boss", "Paladin", `{"msg":"combat kill","monster":"Duriel"}`, false},
		{"e killtime after a hero death", "Necromancer", died + "\n" + kt, true},
		{"e hero kill after a death", "Paladin", died + "\n" + hero, true},
		{"f merc-only kill", "Paladin", `{"msg":"merc: attack"}` + "\n" + kt, true},
		{"g damage-over-time kill", "Sorceress", `{"msg":"minute","poison":1}` + "\n" + kt, true},
	} {
		if got := BossDecision([]byte(c.log), "Andariel"); got != c.want {
			t.Errorf("%s %s: BossDecision %v", c.name, c.class, got)
		}
		var any bool
		for _, l := range strings.Split(c.log, "\n") {
			any = any || IsBossDeathLine([]byte(l), "Andariel")
		}
		if any != c.want {
			t.Errorf("%s %s: IsBossDeathLine %v", c.name, c.class, any)
		}
	}
}

func lossRow(class string) Scenario {
	s := officialRow(class, "T10")
	s.ID = "doorbench.andariel." + strings.ToLower(class)
	s.Budget.StopOn = StopOnBossKilledOrDeath
	return s
}

func TestStopGraceCap(t *testing.T) {
	for grace, ok := range map[int]bool{0: true, 1500: true, 1800: true, 1801: false, -1: false} {
		s := officialRow("Paladin", "T10")
		s.Budget.StopGraceS = grace
		if err := s.Validate(); (err == nil) != ok {
			t.Errorf("stop_grace_s %d: err %v, want ok=%v", grace, err, ok)
		}
	}
}

func TestStopOnBossKilledOrDeathValidates(t *testing.T) {
	for _, c := range []string{"Sorceress", "Paladin"} {
		s := lossRow(c)
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", c, err)
		}
		if !s.Budget.StopsOnBoss() {
			t.Errorf("%s: StopsOnBoss", c)
		}
		s.Budget.StopGraceS = 30
		if err := s.Validate(); err != nil {
			t.Errorf("%s with grace: %v", c, err)
		}
	}
	cases := map[string]func(*Scenario){
		"no from_save":   func(s *Scenario) { s.Pre.FromSave = "" },
		"no boss assert": func(s *Scenario) { s.Assert = s.Assert[:1] },
		"official row":   func(s *Scenario) { s.ID = "official.paladin-andariel" },
	}
	for name, mut := range cases {
		s := lossRow("Paladin")
		mut(&s)
		if err := s.Validate(); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
