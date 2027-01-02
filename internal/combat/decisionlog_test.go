package combat

import (
	"d2lod-bot/internal/env"
	"d2lod-bot/internal/resource"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

func decisionLines(log string) []string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if strings.Contains(l, `msg="combat decision"`) {
			out = append(out, l)
		}
	}
	return out
}

// Card decisionlog: an acting verdict writes one `combat decision` line with its action, rule and inputs, a repeat inside
// the gap writes none, and a quiet look writes none. Two builds; logging only (the verdict is the one TestEarlyPortalGateLines pins).
func TestDecisionLine(t *testing.T) {
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := dangerHarness(t, class)
		h.f.SetHardcore(false)
		h.s.stock(itHP1, 0, 3)
		for i := 0; i < 3; i++ {
			h.s.addMon(uint32(10+i), clsFallen, 108+float64(i), 99, 30, 5, 5)
		}
		buf := logTo(h)
		if a := h.f.Safety(dangerSnap(h, 80, 132)); a != SafetyNone {
			t.Fatalf("%v: healthy look answered %v", class, a)
		}
		if n := len(decisionLines(buf.String())); n != 0 {
			t.Fatalf("%v: %d decision lines for a quiet look", class, n)
		}
		a := h.f.Safety(dangerSnap(h, 39, 132))
		if a == SafetyNone {
			t.Fatalf("%v: low life in a fight answered none", class)
		}
		ls := decisionLines(buf.String())
		if len(ls) != 1 {
			t.Fatalf("%v: %d decision lines, want 1: %v", class, len(ls), ls)
		}
		for _, want := range []string{"action=" + a.String(), "rule=", "life_pct=", "hp=", "rv=", "mp=", "hostiles=", "guard_mode=", "guard_blocked=", "emitter="} {
			if !strings.Contains(ls[0], want) {
				t.Errorf("%v: line lacks %q: %s", class, want, ls[0])
			}
		}
		h.f.Safety(dangerSnap(h, 39, 132)) // same verdict inside the gap
		if n := len(decisionLines(buf.String())); n != 1 {
			t.Errorf("%v: %d lines after a repeat inside the gap, want 1", class, n)
		}
		h.s.advance(decisionGap + 1)
		h.f.Safety(dangerSnap(h, 39, 132))
		if n := len(decisionLines(buf.String())); n != 2 {
			t.Errorf("%v: %d lines after the gap, want 2", class, n)
		}
	}
}

// Card dtlog-safety: the decision line carries all 26 SafetyInput fields (Tune by hash), so a line parses back into the
// input the verdict was made from and Decide on it returns the same verdict. Two builds.
func TestDecisionLineInputRoundTrip(t *testing.T) {
	re := regexp.MustCompile(`input=("(?:[^"\\]|\\.)*")`)
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := dangerHarness(t, class)
		h.f.SetHardcore(false)
		h.s.stock(itHP1, 0, 3)
		for i := 0; i < 3; i++ {
			h.s.addMon(uint32(10+i), clsFallen, 108+float64(i), 99, 30, 5, 5)
		}
		buf := logTo(h)
		h.f.Safety(dangerSnap(h, 39, 132))
		ls := decisionLines(buf.String())
		if len(ls) != 1 {
			t.Fatalf("%v: %d decision lines", class, len(ls))
		}
		m := re.FindStringSubmatch(ls[0])
		h.f.diagMu.Lock()
		lastTune := h.f.lastIn.Tune
		h.f.diagMu.Unlock()
		if m == nil || !strings.Contains(ls[0], " tune="+TuneHash(lastTune)+" ") {
			t.Fatalf("%v: no input, or tune hash is not that of the input's tune, in %s", class, ls[0])
		}
		raw, err := strconv.Unquote(m[1])
		if err != nil {
			t.Fatal(err)
		}
		in, err := DecodeSafetyInput(raw, h.f.tune())
		if err != nil {
			t.Fatal(err)
		}
		if EncodeSafetyInput(in) != raw {
			t.Errorf("%v: re-encode differs", class)
		}
	}
}

func TestSafetyInputEncodeAllFields(t *testing.T) {
	tune := env.DefaultCombatTuning()
	in := SafetyInput{InTown: true, Life: 31, Max: 90, Mana: 7, MMax: 40, Diff: d2.Hell, InFight: true, HasPortal: true,
		Crowd: 5, CrowdFar: 9, Adjacent: 3, Walking: true, CanRetreat: true, HealReady: true, ManaReady: true, RejuvReady: true,
		CastGuard: resource.CastGuard{Mode: 1, ExposureSec: 1.5, LifeFrac: 0.4, Incoming: 12.5, DmgKnown: true, One: true, ReachSet: true, Reached: 2, ObsKnown: true, ObsDps: 3.25},
		Arrival:   true, Staged: true, BossFinish: true, Softcore: true, Quest: true, LeaveNeedSec: 4.5, LeaveLossPerSec: 2.25, Hostile: true, Tune: tune}
	in.Belt.Cols[0] = BeltColumn{Kind: PotionHealing, Tier: 3, Count: 4, Mixed: true}
	out, err := DecodeSafetyInput(EncodeSafetyInput(in), tune)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("round trip differs:\n%+v\n%+v", in, out)
	}
	if Decide(in) != Decide(out) {
		t.Fatal("verdict differs")
	}
	if n := reflect.TypeOf(in).NumField(); n != 27 {
		t.Fatalf("SafetyInput has %d fields, the log covers 27: extend EncodeSafetyInput", n)
	}
}

// Card dtlog-safety: a change to none writes one decision line (rule=none), quiet looks after it write none, and the line
// size against the old line (the attributes the card added cut) is measured on the lines of both builds.
func TestDecisionLineNoneAndSize(t *testing.T) {
	add := regexp.MustCompile(` input="(?:[^"\\]|\\.)*"| tune=\w+| portal_backoff=\w+| pack_backoff=\w+| curse=\w+| pack_hp=-?\d+| pack_rv=-?\d+`)
	for _, class := range []d2.Class{d2.Paladin, d2.Sorceress} {
		h := dangerHarness(t, class)
		h.f.SetHardcore(false)
		h.s.stock(itHP1, 0, 3)
		buf := logTo(h)
		h.f.Safety(dangerSnap(h, 39, 132))
		h.s.advance(decisionGap + 1)
		h.f.Safety(dangerSnap(h, 100, 132)) // acting -> none: one line
		h.f.Safety(dangerSnap(h, 100, 132)) // none -> none: no line
		ls := decisionLines(buf.String())
		if len(ls) != 2 || !strings.Contains(ls[1], "action=none") || !strings.Contains(ls[1], "rule=none") {
			t.Fatalf("%v: want an acting line and one none line, got %v", class, ls)
		}
		old := add.ReplaceAllString(ls[0], "")
		t.Logf("%v: decision line %d bytes, %d before dtlog-safety", class, len(ls[0]), len(old))
	}
}
