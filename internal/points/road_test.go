package points

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2"
)

func sk(n string, p int) []PreviewSkill { return []PreviewSkill{{Skill: n, Points: p}} }

func rowsOf(a, b, c string) []PreviewRow {
	return []PreviewRow{
		{Clvl: 2, Skills: sk(a, 1)},
		{Clvl: 4, Skills: sk(b, 1), Stats: map[string]int{"str": 5}},
		{Clvl: 6, Skills: sk(c, 2)},
		{Clvl: 12, Skills: sk(a, 1)},
	}
}

// The road reads any class: the same function over a Paladin and a Sorceress table.
func TestRoadTwoClasses(t *testing.T) {
	for _, c := range []struct {
		name string
		rows []PreviewRow
	}{{"Paladin", rowsOf("Might", "Holy Fire", "Blessed Hammer")}, {"Sorceress", rowsOf("Fire Bolt", "Frozen Armor", "Blizzard")}} {
		// level 5, every point spent: rows 1 and 2 done, the level 6 row is ahead and is the next point
		r := BuildRoad(RoadIn{Rows: c.rows, Level: 5, AutoOn: true, Locked: true, PlanName: c.name + " plan"})
		if r.Status.Code != StatusOnPlan || r.Status.Label != "On plan" {
			t.Errorf("%s status %+v", c.name, r.Status)
		}
		if r.Meter.Done != 2 || r.Meter.Total != 4 || r.Meter.Row != 3 || r.Meter.Level != 5 {
			t.Errorf("%s meter %+v", c.name, r.Meter)
		}
		if r.Next == nil || r.Next.Clvl != 6 || r.Next.Held || !strings.Contains(r.Next.Text, "level 6") || !strings.HasSuffix(r.Next.Skills[0], " +2") {
			t.Errorf("%s next %+v", c.name, r.Next)
		}
		got := []string{}
		for _, row := range r.Rows {
			got = append(got, row.State)
		}
		if strings.Join(got, ",") != "done,done,ahead,ahead" {
			t.Errorf("%s states %v", c.name, got)
		}
		if r.Handoff.Who != "bot" || !r.AutoSpend.On || r.Waiting != "" {
			t.Errorf("%s handoff %+v switch %+v waiting %q", c.name, r.Handoff, r.AutoSpend, r.Waiting)
		}
		// one unspent skill point at level 6: the level 6 row is current, not ahead
		r = BuildRoad(RoadIn{Rows: c.rows, Level: 6, SkillPts: 2, AutoOn: true, Locked: true})
		if r.Rows[2].State != RowCurrent || r.Next.Clvl != 6 || r.Meter.Done != 2 {
			t.Errorf("%s pending: %+v", c.name, r.Rows)
		}
	}
}

// A point that cannot go in yet is HELD: shown as held, the row stays current, the status says so, nothing is skipped.
func TestRoadHeldPoint(t *testing.T) {
	rows := rowsOf("Might", "Holy Fire", "Blessed Hammer")
	r := BuildRoad(RoadIn{Rows: rows, Level: 7, SkillPts: 2, AutoOn: true, Locked: true, Held: []Held{{Clvl: 7, Skill: "Blessed Hammer", Reason: "resource.x: no verb"}}})
	if r.Status.Code != StatusHeld || r.Status.Label != "Held point" {
		t.Fatalf("status %+v", r.Status)
	}
	if r.Rows[2].State != RowHeld || r.Rows[3].State != RowAhead {
		t.Errorf("rows %+v", r.Rows)
	}
	if r.Next == nil || !r.Next.Held || r.Next.Clvl != 6 || strings.Contains(r.Status.Reason, "resource.") {
		t.Errorf("next %+v reason %q", r.Next, r.Status.Reason)
	}
}

// Den of Evil: the quest point arrives after the hero passed the next row's level. An unspent point at level 6 with the
// level 5 row spent is simply the next point; it is not drift and not off plan.
func TestRoadLateQuestPointIsNotDrift(t *testing.T) {
	rows := []PreviewRow{{Clvl: 2, Skills: sk("Might", 1)}, {Clvl: 4, Skills: sk("Holy Fire", 1)}, {Clvl: 5, Skills: []PreviewSkill{{Skill: "Sacrifice", Points: 1}}}}
	r := BuildRoad(RoadIn{Rows: rows, Level: 6, SkillPts: 1, AutoOn: true, Locked: true})
	if r.Status.Code != StatusOnPlan {
		t.Errorf("status %+v", r.Status)
	}
	if r.Next == nil || r.Next.Clvl != 5 || r.Next.Held {
		t.Errorf("next %+v", r.Next)
	}
	// a hero that owns a skill the plan does not call for is off plan
	if r := BuildRoad(RoadIn{Rows: rows, Level: 6, AutoOn: true, Locked: true, OffPlan: true}); r.Status.Code != StatusOffPlan {
		t.Errorf("off plan: %+v", r.Status)
	}
}

func TestRoadStatusesGoldAndWords(t *testing.T) {
	rows := rowsOf("Might", "Holy Fire", "Blessed Hammer")
	for _, c := range []struct {
		name string
		in   RoadIn
		code string
		gold string
	}{
		{"paused", RoadIn{Rows: rows, Level: 5, Locked: true, Gold: 50, Price: 900}, StatusPaused, "soon"},
		{"blocked", RoadIn{Rows: rows, Level: 5, Locked: true, AutoOn: true, Blocked: "The bot cannot spend points right now.", Gold: 50, Price: 900, Respec: true}, StatusBlocked, "short"},
		{"no plan", RoadIn{Level: 5, AutoOn: true, Gold: 50}, StatusOffPlan, "none"},
		{"rich", RoadIn{Rows: rows, Level: 5, Locked: true, AutoOn: true, Gold: 5000, Price: 900, Respec: true}, StatusOnPlan, "ready"},
	} {
		r := BuildRoad(c.in)
		if r.Status.Code != c.code || r.Gold.Button != c.gold {
			t.Errorf("%s: status %q gold %q", c.name, r.Status.Code, r.Gold.Button)
		}
		if c.gold != "none" && (!strings.Contains(r.Gold.Text, "gold") || r.Gold.Have != c.in.Gold) {
			t.Errorf("%s: gold %+v", c.name, r.Gold)
		}
		if c.code == StatusPaused && (r.AutoSpend.On || r.Waiting == "" || r.Handoff.Who != "you") {
			t.Errorf("paused switch %+v waiting %q handoff %+v", r.AutoSpend, r.Waiting, r.Handoff)
		}
	}
}

// The desk joins it all: one switch, words for tables, no stars, no "waiting for you" while the bot spends.
func TestDeskRoadOneSwitchAndWords(t *testing.T) {
	for _, c := range []struct {
		class d2.Class
		build string
		first string
	}{{d2.Paladin, "pal_a", "Might"}, {d2.Sorceress, "sor_a", "Fire Bolt"}} {
		f := newAllocFake(c.class)
		f.p.Level, f.p.SkillPoints, f.p.Gold = 5, 1, 300
		d := f.desk(t, t.TempDir())
		v := d.BuildView()
		if v.Road == nil || v.Road.Status.Code != StatusOffPlan || v.Road.AutoSpend.On {
			t.Fatalf("%s before a lock: %+v", c.class, v.Road)
		}
		if r := d.SetBuild(c.build, false); !r.OK {
			t.Fatal(r)
		}
		v = d.BuildView()
		if v.Road.Status.Code == StatusOffPlan || !v.Road.AutoSpend.On || v.Road.Gold.Have != 300 || v.Road.Waiting != "" {
			t.Errorf("%s locked: %+v", c.class, v.Road)
		}
		// the Points page's switch and the Build page's switch are the same one
		if r := d.SetAutopilot(false); !r.OK {
			t.Fatal(r)
		}
		v = d.BuildView()
		if v.State.AutoSpend || v.Road.AutoSpend.On || v.Road.Status.Code != StatusPaused || v.Road.Waiting == "" {
			t.Errorf("%s autopilot off: state %+v road %+v", c.class, v.State, v.Road.Status)
		}
		if _, _, _, ok := d.Waiting(); !ok {
			t.Errorf("%s: banked points wait for the player while the switch is off", c.class)
		}
		if r := d.SetAutoSpend(true, v.State.Rev); !r.OK || !d.Autopilot() {
			t.Fatalf("%s: %+v", c.class, r)
		}
		if _, _, _, ok := d.Waiting(); ok {
			t.Errorf("%s: nothing waits for the player while auto-spend is on", c.class)
		}
		if sh := d.View(nil); sh.Waiting != "" || sh.Road == nil || !sh.Autopilot {
			t.Errorf("%s: sheet %+v", c.class, sh)
		}
	}
}

// The two old switches migrate: a file with either one reads the same on the one switch, and a toggle writes all three.
func TestAutoSwitchMigration(t *testing.T) {
	for _, c := range []struct {
		name, json string
		want       bool
	}{
		{"old locked, running", `{"autopilot":false,"build":"pal_a","locked":true}`, true},
		{"old locked, paused", `{"autopilot":true,"build":"pal_a","locked":true,"autoSpendPaused":true}`, false},
		{"old unlocked, autopilot on", `{"autopilot":true}`, true},
		{"old unlocked, default", `{}`, false},
		{"new file wins", `{"autopilot":true,"autoSpend":false}`, false},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "Hero.points.json"), []byte(c.json), 0o600); err != nil {
			t.Fatal(err)
		}
		s := NewStore(dir, "Hero")
		if got := s.Get().AutoOn(); got != c.want {
			t.Errorf("%s: %v want %v", c.name, got, c.want)
		}
		if _, err := s.SetAutopilot(!c.want, time.Unix(1000, 0)); err != nil {
			t.Fatal(err)
		}
		g := s.Get()
		if g.AutoOn() == c.want || g.Autopilot != !c.want || g.Paused != c.want {
			t.Errorf("%s: after a toggle %+v", c.name, g)
		}
	}
}

// Words: every plan table of the class has a player label and the road names no table id.
func TestWordsNoTableIds(t *testing.T) {
	d := cardDesk(t, d2.Paladin, "paladin-normal30")
	w := d.Words("Paladin")
	if w["table:paladin-normal30"] == "" || w["build:paladin_hammerdin"] == "" || w["status:held"] != "Held point" {
		t.Errorf("words %v", w)
	}
	for k, v := range w {
		if strings.Contains(v, "normal30") || strings.Contains(v, "Locked to") {
			t.Errorf("%s: %q is a developer word", k, v)
		}
	}
}
