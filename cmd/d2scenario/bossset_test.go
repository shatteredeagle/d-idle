package main

import (
	"bufio"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/scenario"
)

// monster lines in the wire layout of testdata/wire/reads.txt (V internal/d2dctl); the Andariel lines are live ones (card bossset)
const (
	andyFull = "andariel\t16.30\t27.10\t-174\t355\t1024/1024\tNU\tunique\t22\tlvl12\tAndariel\t#4\t-"
	andyHurt = "andariel\t17.30\t26.70\t0\t348\t345/1024\tA1\tunique\t22\tlvl12\tAndariel\t#4\t-"
	andyDead = "andariel\t17.30\t26.70\t0\t348\t0/1024\tDD\tunique\t22\tlvl12\tAndariel\t#4\t-"
	fallen   = "fallen1\t30.00\t38.00\t14\t1317\t40/40\tWL\t-\t-\tlvl2\tFallen\t#7\t-"
)

type sentLines struct {
	sent   []string
	ledger []string
	hero   string
}

func (s *sentLines) do(line string) ([]string, string, error) {
	s.sent = append(s.sent, line)
	if line == "state" {
		return nil, s.hero, nil
	}
	return nil, "ok", nil
}

func newSet(boss, hero int) (*bossSet, *sentLines) {
	s := &sentLines{hero: "screen=ingame life=200/200 mana=50/50"}
	b := &bossSet{plan: bossSetPlan{Boss: "Andariel", BossLifePct: boss, HeroLifePct: hero}}
	b.ledger = func(verb, reply string) { s.ledger = append(s.ledger, verb) }
	return b, s
}

func TestBossSetWritesTheBossOnceTheBoardStartedThenTheHeroWhenStaged(t *testing.T) {
	b, s := newSet(12, 25)
	started, staged := false, false
	b.gate = func() bool { return started }
	b.staged = func() bool { return staged }
	if b.after([]string{fallen, andyFull}, s.do) || len(s.sent) != 0 {
		t.Fatalf("no boss run started yet: no write, got %v", s.sent)
	}
	started = true
	if b.after([]string{fallen}, s.do) || len(s.sent) != 0 {
		t.Fatalf("no boss listed, no write: %v", s.sent)
	}
	if !b.after([]string{fallen, andyHurt}, s.do) {
		t.Fatal("the boss listed after the start must be written")
	}
	if want := "debug mon set 4 maxlife 40960 life 4915 dmg 1 1"; len(s.sent) != 1 || s.sent[0] != want { // 12 percent of 40 times 1024
		t.Fatalf("sent %v, want %q", s.sent, want)
	}
	if b.after([]string{andyHurt}, s.do) || len(s.sent) != 1 {
		t.Fatalf("the hero waits for the staged fighter: %v", s.sent)
	}
	staged = true
	if !b.after([]string{andyHurt}, s.do) {
		t.Fatal("staged and near: the hero is hit")
	}
	want := []string{"debug mon set 4 maxlife 40960 life 4915 dmg 1 1", "state", "debug stat 7 204800"} // 200 life at 25 percent: a maximum of 800 (x256)
	if strings.Join(s.sent, "|") != strings.Join(want, "|") {
		t.Fatalf("sent %v, want %v", s.sent, want)
	}
	if len(s.ledger) != 2 { // the two writes are ledgered, the state read is not
		t.Errorf("ledger %v", s.ledger)
	}
	if b.after([]string{andyHurt}, s.do) || len(s.sent) != len(want) {
		t.Errorf("once per run: %v", s.sent)
	}
}

func TestBossSetWithoutAHeroLifeWritesTheBossOnly(t *testing.T) {
	b, s := newSet(8, 0)
	if !b.after([]string{andyHurt}, s.do) {
		t.Fatal("the boss is written")
	}
	if b.after([]string{andyHurt}, s.do) || len(s.sent) != 1 {
		t.Errorf("sent %v", s.sent)
	}
}

func TestBossSetIgnoresADeadBoss(t *testing.T) {
	b, s := newSet(12, 25)
	if b.after([]string{andyDead}, s.do) || len(s.sent) != 0 {
		t.Errorf("a dead boss: %v", s.sent)
	}
}

func TestBossSetNoHitWhenHeroAlreadyLow(t *testing.T) {
	b, s := newSet(10, 50)
	s.hero = "life=90/200"
	b.after([]string{andyHurt}, s.do)
	b.after([]string{andyHurt}, s.do)
	for _, l := range s.sent {
		if strings.HasPrefix(l, "debug stat") {
			t.Errorf("hit sent: %v", s.sent)
		}
	}
}

func TestBossSetHitWaitsForTheBossToBeNear(t *testing.T) {
	b, s := newSet(10, 25)
	x := 40.0
	b.hero = func() (float64, float64, bool) { return x, 26.7, true }
	b.after([]string{andyHurt}, s.do) // the boss write needs no distance
	if b.after([]string{andyHurt}, s.do) || len(s.sent) != 1 {
		t.Fatalf("a far boss must not get the hero hit: %v", s.sent)
	}
	x = 19.0
	if !b.after([]string{andyHurt}, s.do) {
		t.Fatal("a near boss must")
	}
}

// The relay forwards unchanged, reads the bot's own replies and sends the writes after the monsters reply.
func TestBossRelayWritesAfterTheMonstersReply(t *testing.T) {
	dir := t.TempDir()
	up := filepath.Join(dir, "up.sock")
	ln, err := net.Listen("unix", up)
	if err != nil {
		t.Skip("no unix socket:", err)
	}
	defer ln.Close()
	var got []string
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		rd := bufio.NewReader(c)
		for {
			l, err := rd.ReadString('\n')
			if err != nil {
				return
			}
			l = strings.TrimRight(l, "\n")
			got = append(got, l)
			switch {
			case l == "monsters":
				c.Write([]byte(andyHurt + "\nok 1\n"))
			case l == "debug players":
				c.Write([]byte("1\tHero\t19.00\t25.00\t-1\t-1\t0\nok 1\n"))
			case l == "state":
				c.Write([]byte("ok screen=ingame life=100/100\n"))
			default:
				c.Write([]byte("ok\n"))
			}
		}
	}()
	led := filepath.Join(dir, "ledger.jsonl")
	botLog := filepath.Join(dir, "bot.log")
	if err := os.WriteFile(botLog, []byte(`{"msg":"quest board: accepted x"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := startBossRelay(bossSetPlan{Boss: "andariel", BossLifePct: 10, HeroLifePct: 30}, up, filepath.Join(dir, "relay.sock"), led, botLog)
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("unix", r.Listen)
	if err != nil {
		t.Fatal(err)
	}
	crd := bufio.NewReader(c)
	ask := func(cmd string) []string { // one command, its whole reply
		c.Write([]byte(cmd + "\n"))
		var out []string
		for {
			l, _ := crd.ReadString('\n')
			out = append(out, l)
			if strings.HasPrefix(l, "ok") || strings.HasPrefix(l, "err") || l == "" {
				return out
			}
		}
	}
	appendLog := func(line string) {
		f, _ := os.OpenFile(botLog, os.O_APPEND|os.O_WRONLY, 0o644)
		f.WriteString(line + "\n")
		f.Close()
	}
	ask("debug players")
	ask("monsters") // the log shows no boss run start yet: no write
	ask("ping")     // the relay has finished its work on the monsters reply once it answers this
	appendLog(`{"msg":"quest board: starting chunk x"}`)
	first := ask("monsters") // the bot sees the unchanged reply; the boss write follows it
	if !strings.HasPrefix(first[0], "andariel") || first[1] != "ok 1\n" {
		t.Fatalf("the bot must see the unchanged reply: %q", first)
	}
	ask("ping")
	ask("monsters") // staged not seen yet: no hero hit
	ask("ping")
	appendLog(`{"msg":"combat decision","staged":true}`)
	ask("monsters")
	ask("ping")
	c.Close()
	log := r.Stop()
	want := []string{"debug players", "monsters", "ping", "monsters", "debug mon set 4 maxlife 40960 life 4096 dmg 1 1", "ping", "monsters", "ping", "monsters", "state", "debug stat 7 85248", "ping"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("the game saw %v, want %v", got, want)
	}
	if len(log) < 2 {
		t.Errorf("log %v", log)
	}
}

func TestTriggerPlan(t *testing.T) {
	tr := scenario.Trigger{BossLifePct: 10, BossName: "Andariel", HeroLifePct: 25}
	if p := planOf(tr); p == nil || p.Boss != "Andariel" || p.BossLifePct != 10 || p.HeroLifePct != 25 {
		t.Errorf("plan %+v", p)
	}
	if planOf(scenario.Trigger{}) != nil {
		t.Error("no trigger, no plan")
	}
}
