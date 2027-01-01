package combat

import (
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/input"
)

func evidenceLines(log string, rule string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, `msg="combat evidence"`) && strings.Contains(l, "rule="+rule+" ") {
			out = append(out, l)
		}
	}
	return out
}

func TestEvidenceRateLimit(t *testing.T) {
	h := newHarness(t)
	buf := logTo(h)
	for range 5 {
		h.f.evidence("standOK", "kept", "unit", 7)
	}
	h.f.evidence("standOK", "other")
	if got := evidenceLines(buf.String(), "standOK"); len(got) != 2 || !strings.Contains(got[0], "outcome=kept unit=7") {
		t.Fatalf("want one line per outcome inside the gap: %q", got)
	}
	h.s.Sleep(evidenceGap + time.Second)
	h.f.evidence("standOK", "kept", "unit", 7)
	if got := evidenceLines(buf.String(), "standOK"); len(got) != 3 {
		t.Fatalf("a new line after the gap: %q", got)
	}
}

// The guard's pass in mode 1 and its refusal each write one line, for a caster and a melee class.
func TestPortalGuardEvidenceTwoBuilds(t *testing.T) {
	for _, cls := range []d2.Class{d2.Sorceress, d2.Paladin} {
		h := newHarness(t)
		buf := logTo(h)
		a, in := portalDecision(cls, 1, 200, guardTargets(3, guardMon(3), false))
		h.f.noteCastGuard(EmitterGuard, in, a)
		if got := evidenceLines(buf.String(), "portalGuard"); len(got) != 1 || !strings.Contains(got[0], "outcome=allowed adjacent=3") || !strings.Contains(got[0], "mode=1") {
			t.Fatalf("%v allowed: %q", cls, buf.String())
		}
		a, in = portalDecision(cls, 1, 200, guardTargets(1, guardMon(120), true))
		h.f.noteCastGuard(EmitterGuard, in, a)
		if !strings.Contains(buf.String(), "portal cast refused: expected damage") {
			t.Fatalf("%v refused: %q", cls, buf.String())
		}
		buf.Reset()
		a, in = portalDecision(cls, 0, 200, guardTargets(1, guardMon(3), false))
		h.f.noteCastGuard(EmitterGuard, in, a)
		if buf.Len() != 0 {
			t.Fatalf("%v mode 0 pass must stay silent: %q", cls, buf.String())
		}
	}
}

func TestThreatDodgeEvidence(t *testing.T) {
	h := newHarness(t)
	buf := logTo(h)
	h.f.noteThreat(Incoming{}, false)
	h.f.noteThreat(Incoming{Dodge: []input.Point{{X: 1, Y: 1}}}, true)
	h.f.noteThreat(Incoming{Dodge: []input.Point{{X: 1, Y: 1}}}, false)
	h.f.noteThreat(Incoming{Shooters: []uint32{5}}, false)
	got := evidenceLines(buf.String(), "threatDodge")
	if len(got) != 3 {
		t.Fatalf("%q", got)
	}
	for i, w := range []string{"outcome=dodge missiles=1", "outcome=no-room", "outcome=kill-shooter missiles=0 shooters=1"} {
		if !strings.Contains(got[i], w) {
			t.Errorf("line %d: %q lacks %s", i, got[i], w)
		}
	}
}

func TestStandKept(t *testing.T) {
	fallen, zombie := &data.Monster{AI: "Fallen"}, &data.Monster{AI: "Zombie", Run: 3}
	if !standKept(1, fallen) || standKept(0, fallen) || standKept(1, zombie) || standKept(1, nil) {
		t.Fatal("only a stander is kept, and only with the knob on")
	}
}

// The stander list is data (classdata/standers.json), keyed by the monstats AI name and not by the hero: the same rows
// decide for the Sorceress and the Paladin, and a row with another AI is dropped as before.
func TestStandersAreData(t *testing.T) {
	if len(standerAIs()) == 0 || !standerAIs()["fallen"] {
		t.Fatalf("classdata/standers.json lost the Fallen AI: %v", standerAIs())
	}
	for _, class := range []string{"Sorceress", "Paladin"} {
		for _, ai := range []string{"fallen", "FALLEN"} {
			if !standKept(1, &data.Monster{Name: class + " sees", AI: ai}) {
				t.Errorf("%s: AI %q not kept", class, ai)
			}
		}
		if standKept(1, &data.Monster{AI: "Goatman"}) || standKept(1, &data.Monster{AI: ""}) {
			t.Errorf("%s: a non-stander was kept", class)
		}
	}
}
