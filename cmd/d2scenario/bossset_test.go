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

// monster lines in the wire layout of testdata/wire/reads.txt (V internal/d2dctl)
const (
	andyIdle = "andariel\t10.50\t11.90\t658\t160\t1004/1024\tSC\tunique\t22\tlvl12\tAndariel\t#4\t-" // V live: the first read of a run
	andyWake = "andariel\t10.50\t11.90\t658\t160\t900/1024\tA1\tunique\t22\tlvl12\tAndariel\t#81\t-"
	andyHurt = "andariel\t10.50\t11.90\t658\t160\t500/1024\tNU\tunique\t22\tlvl12\tAndariel\t#81\t-"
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

func TestFracFor(t *testing.T) {
	for pct, want := range map[int]int{1: 253, 10: 230, 12: 225, 50: 128, 99: 3} {
		if got := fracFor(pct); got != want {
			t.Errorf("fracFor(%d) = %d, want %d", pct, got, want)
		}
	}
}

func TestBossSetWaitsForAnEngagedBossThenFiresOnce(t *testing.T) {
	b, s := newSet(10, 25)
	open := false
	b.gate = func() bool { return open }
	if b.after([]string{fallen, andyIdle}, s.do) || len(s.sent) != 0 {
		t.Fatalf("a closed gate (no staged pull-hold yet) must not trigger: %v", s.sent)
	}
	open = true
	if b.after([]string{fallen}, s.do) || len(s.sent) != 0 {
		t.Fatalf("no boss listed, no write: %v", s.sent)
	}
	if !b.after([]string{fallen, andyIdle}, s.do) {
		t.Fatal("a listed boss with the gate open must trigger")
	}
	want := []string{"debug mon set 4 frac 230", "state", "debug hit 150"} // 200 life to 25 percent = 50: a hit of 150
	if strings.Join(s.sent, "|") != strings.Join(want, "|") {
		t.Fatalf("sent %v, want %v", s.sent, want)
	}
	if len(s.ledger) != 2 { // the two writes are ledgered, the state read is not
		t.Errorf("ledger %v", s.ledger)
	}
	if b.after([]string{andyWake}, s.do) || len(s.sent) != len(want) {
		t.Errorf("once per run: %v", s.sent)
	}
}

func TestBossSetHurtBossTriggersAndHeroOptional(t *testing.T) {
	b, s := newSet(8, 0)
	if !b.after([]string{andyHurt}, s.do) {
		t.Fatal("a hurt boss triggers")
	}
	if len(s.sent) != 1 || !strings.HasPrefix(s.sent[0], "debug mon set 81 frac ") {
		t.Errorf("sent %v", s.sent)
	}
}

func TestBossSetNoHitWhenHeroAlreadyLow(t *testing.T) {
	b, s := newSet(10, 50)
	s.hero = "life=90/200"
	b.after([]string{andyWake}, s.do)
	for _, l := range s.sent {
		if strings.HasPrefix(l, "debug hit") {
			t.Errorf("hit sent: %v", s.sent)
		}
	}
}

// The relay forwards unchanged, reads the bot's own `monsters` replies and sends the write after that reply.
func TestBossRelayInjectsAfterTheMonstersReply(t *testing.T) {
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
				c.Write([]byte(andyWake + "\nok 1\n"))
			case l == "debug players":
				c.Write([]byte("1\tHero\t10.00\t11.00\t-1\t-1\t0\nok 1\n"))
			case l == "state":
				c.Write([]byte("ok screen=ingame life=100/100\n"))
			default:
				c.Write([]byte("ok\n"))
			}
		}
	}()
	led := filepath.Join(dir, "ledger.jsonl")
	botLog := filepath.Join(dir, "bot.log")
	if err := os.WriteFile(botLog, []byte(`{"msg":"boss start","kind":"blocked"}`+"\n"), 0o644); err != nil {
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
	c.Write([]byte("debug players\n"))
	crd.ReadString('\n')
	crd.ReadString('\n')
	c.Write([]byte("monsters\n")) // the log shows no boss run start yet: no write
	crd.ReadString('\n')
	crd.ReadString('\n')
	c.Write([]byte("ping\n")) // the relay has finished its work on the monsters reply once it answers this
	crd.ReadString('\n')
	f, _ := os.OpenFile(botLog, os.O_APPEND|os.O_WRONLY, 0o644)
	f.WriteString(`{"msg":"boss start","kind":"run"}` + "\n")
	f.Close()
	c.Write([]byte("monsters\n"))
	first, _ := crd.ReadString('\n')
	second, _ := crd.ReadString('\n')
	if !strings.HasPrefix(first, "andariel") || second != "ok 1\n" {
		t.Fatalf("the bot must see the unchanged reply: %q %q", first, second)
	}
	c.Write([]byte("ping\n"))
	if l, _ := crd.ReadString('\n'); l != "ok\n" {
		t.Fatalf("ping reply %q", l)
	}
	c.Close()
	log := r.Stop()
	want := []string{"debug players", "monsters", "ping", "monsters", "debug mon set 81 frac 230", "state", "debug hit 70", "ping"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("the game saw %v, want %v", got, want)
	}
	if len(log) != 3 { // one `seen` line, the two writes

		t.Errorf("log %v", log)
	}
}

func TestTriggerBossLifeValidation(t *testing.T) {
	tr := scenario.Trigger{BossLifePct: 10, BossName: "Andariel", HeroLifePct: 25}
	if p := planOf(tr); p == nil || p.Boss != "Andariel" || p.BossLifePct != 10 || p.HeroLifePct != 25 {
		t.Errorf("plan %+v", p)
	}
	if planOf(scenario.Trigger{}) != nil {
		t.Error("no trigger, no plan")
	}
}
