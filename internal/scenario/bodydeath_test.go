package scenario

import "testing"

func bodyScenario() Scenario {
	return Scenario{ID: "t.body", Pre: Pre{HeroProfile: HeroPlayed, Level: 7, Gold: 20, Start: StartField, Area: 4,
		Worn: []WornItem{{Code: "cap", Slot: "head"}}, Body: &BodyDeath{}}}
}

func TestBodySetupTwoClasses(t *testing.T) {
	for _, class := range []string{"Sorceress", "Paladin"} {
		su, err := BuildSetup(bodyScenario(), class, 11)
		if err != nil {
			t.Fatal(class, err)
		}
		if su.Body == nil || su.Body.Area != 4 || su.Body.Value != 1000 {
			t.Fatalf("%s body %+v", class, su.Body)
		}
		if len(su.Body.After) != 1 || su.Body.After[0].Line != "debug stat 14 20" {
			t.Errorf("%s: the purse must be written after the respawn: %+v", class, su.Body.After)
		}
		for _, v := range su.Verbs {
			if v.Line == "debug stat 14 20" {
				t.Errorf("%s: the purse is also written before the death", class)
			}
		}
		if su.Tags[0] != "CHEATED" {
			t.Errorf("%s tags %v", class, su.Tags)
		}
	}
}

func TestBodyValidate(t *testing.T) {
	bad := map[string]func(*Scenario){
		"no field":  func(s *Scenario) { s.Pre.Start = StartTown },
		"no gear":   func(s *Scenario) { s.Pre.Worn = nil },
		"life_pct":  func(s *Scenario) { s.Pre.LifePct = 50 },
		"corpse":    func(s *Scenario) { s.Pre.Corpse = &CorpseSeed{Value: 1000} },
		"low value": func(s *Scenario) { s.Pre.Body.Value = 10 },
	}
	for n, f := range bad {
		s := bodyScenario()
		f(&s)
		if _, err := BuildSetup(s, "Paladin", 1); err == nil {
			t.Errorf("%s: accepted", n)
		}
	}
}

func TestBodyStaysDeadKeepsPurseBeforeDeath(t *testing.T) {
	no := false
	for _, class := range []string{"Sorceress", "Paladin"} {
		s := bodyScenario()
		s.Pre.Body.Respawn = &no
		su, err := BuildSetup(s, class, 11)
		if err != nil {
			t.Fatal(class, err)
		}
		if !su.Body.Dead || len(su.Body.After) != 0 {
			t.Errorf("%s: body %+v", class, su.Body)
		}
		found := false
		for _, v := range su.Verbs {
			found = found || v.Line == "debug stat 14 20"
		}
		if !found {
			t.Errorf("%s: the purse must be written before the death when the hero stays dead", class)
		}
	}
}
