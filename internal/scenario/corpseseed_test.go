package scenario

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCorpseSeedValidate(t *testing.T) {
	for _, bad := range []CorpseSeed{{}, {Value: 999}, {Value: 5000, AgoMin: 101}, {Value: 5000, AgoMin: -1}} {
		if bad.Validate() == nil {
			t.Errorf("%+v accepted", bad)
		}
	}
	if err := (CorpseSeed{Value: 5000, AgoMin: 100}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestCorpseSeedWritesDeathLog(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "inst")
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	if err := (CorpseSeed{Value: 4000, X: 10, Y: 20}).Seed(dir, func() time.Time { return now }); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "deaths.json"))
	if err != nil {
		t.Fatal(err)
	}
	var l corpseLog
	if err := json.Unmarshal(b, &l); err != nil || len(l.Records) != 1 || l.Total != 1 || l.Version != 1 {
		t.Fatalf("%v %+v", err, l)
	}
	r := l.Records[0]
	if r.CorpseValue != 4000 || r.Area != 2 || r.Pos.X != 10 || !r.Time.Equal(now.Add(-10*time.Minute)) || r.Why == "" {
		t.Fatalf("%+v", r)
	}
	if err := (CorpseSeed{}).Seed(dir, nil); err == nil {
		t.Fatal("invalid seed written")
	}
}

func TestPreCorpseValidatesAndIsCheated(t *testing.T) {
	s := baseScenario()
	s.Pre.Corpse = &CorpseSeed{Value: 100}
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "pre.corpse") {
		t.Fatalf("low value: %v", err)
	}
	s.Pre.Corpse = &CorpseSeed{Value: 3000}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	su, err := BuildSetup(s, "Paladin", 1)
	if err != nil {
		t.Fatal(err)
	}
	if su.Corpse == nil || !slices.Contains(su.Tags, "CHEATED") || !slices.Contains(su.Tags, "corpse-record") {
		t.Fatalf("tags %v corpse %v", su.Tags, su.Corpse)
	}
}
