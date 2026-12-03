package scenario

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"d2lod-bot/internal/data"
)

// ActBoss is the boss that ends an act (the headline pass condition of a Proving Ground run, user 2026-12-02).
var ActBoss = map[int]string{1: "Andariel", 2: "Duriel", 3: "Mephisto", 4: "Diablo", 5: "Baal"}

// Segment end reasons.
const (
	EndBossKilled = "boss_killed"
	EndTimeCap    = "time_cap"
	EndStalled    = "stalled"
	EndRunEnded   = "run_ended" // the log stops before the cap with the hero still progressing (crash, wall cut, cancel)
	EndActChange  = "act_change"
)

// stallMinutes: a last segment whose clvl and kills did not move for this many virtual minutes ended "stalled".
const stallMinutes = 30

// ActSegment is one stay in one act of a run. Minutes are the run's virtual minutes: one `minute` line of the bot log is
// one virtual minute (V: the lockstep run logs exactly one per minute, 1195 lines in a 1200 minute budget).
type ActSegment struct {
	Act           int    `json:"act"`
	EntryMin      int    `json:"entry_min"`
	ExitMin       int    `json:"exit_min"`
	ClvlIn        int    `json:"clvl_in"`
	ClvlOut       int    `json:"clvl_out"`
	Deaths        int    `json:"deaths"`
	MercDeaths    int    `json:"merc_deaths"`
	PotionsBought int    `json:"potions_bought"` // `shop: bought` lines of potions, one each (U: quantity per line)
	PotionsUsed   int    `json:"potions_used"`
	GoldIn        int    `json:"gold_in"` // carried plus stash
	GoldOut       int    `json:"gold_out"`
	Kills         int    `json:"kills"`
	Boss          string `json:"boss"`
	BossKilled    bool   `json:"boss_killed"`
	BossMin       int    `json:"boss_min"` // minute of the kill, -1 when not killed
	End           string `json:"end"`
}

type minuteRec struct {
	act, clvl, kills, deaths, potUsed, gold int
}

// ActSegments cuts a bot log into act segments. budgetMin is the run's virtual budget (0: unknown, no time_cap verdict).
// It reads only the `minute`, `combat kill`, `merc: died` and `shop: bought` lines. The act of a minute is the act of its
// area (data.ActOfArea, V: town ids 1, 40, 75, 103, 109 in internal/data/price.go).
func ActSegments(log io.Reader, budgetMin float64) ([]ActSegment, error) {
	var segs []ActSegment
	var cur *ActSegment
	var prev, last minuteRec
	var lastMove int // minute of the last clvl or kills change
	minute := 0
	sc := bufio.NewScanner(log)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		l := sc.Bytes()
		if len(l) == 0 || l[0] != '{' || !bytes.Contains(l, []byte(`"msg":"`)) {
			continue
		}
		isMin := bytes.Contains(l, []byte(`"msg":"minute"`))
		isKill := bytes.Contains(l, []byte(`"msg":"combat kill"`))
		isMerc := bytes.Contains(l, []byte(`"msg":"merc: died"`))
		isBuy := bytes.Contains(l, []byte(`"msg":"shop: bought"`))
		if !isMin && !isKill && !isMerc && !isBuy {
			continue
		}
		var m map[string]any
		if json.Unmarshal(l, &m) != nil {
			continue
		}
		num := func(k string) int { f, _ := m[k].(float64); return int(f) }
		switch {
		case isMin:
			minute++
			r := minuteRec{data.ActOfArea(num("area")), num("clvl"), num("kills"), num("deaths"), num("potionsUsed"), num("gold") + num("stashGold")}
			if cur == nil || r.act != cur.Act {
				if cur != nil {
					closeSeg(cur, last, prev, EndActChange, minute-1)
					segs = append(segs, *cur)
					prev = last
				}
				cur = &ActSegment{Act: r.act, EntryMin: minute, ClvlIn: r.clvl, GoldIn: r.gold, Boss: ActBoss[r.act], BossMin: -1}
			}
			if r.clvl != last.clvl || r.kills != last.kills {
				lastMove = minute
			}
			last = r
		case cur == nil:
		case isKill:
			if mon, _ := m["monster"].(string); strings.EqualFold(mon, ActBoss[cur.Act]) && !cur.BossKilled {
				cur.BossKilled, cur.BossMin = true, minute
			}
		case isMerc:
			cur.MercDeaths++
		case isBuy:
			if it, _ := m["item"].(string); strings.HasSuffix(it, "Potion") && !strings.HasPrefix(it, "Antidote") && !strings.HasPrefix(it, "Thawing") && !strings.HasPrefix(it, "Stamina") {
				cur.PotionsBought++
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if cur == nil {
		return nil, fmt.Errorf("no minute lines in the bot log (not a bot log, or the run never started)")
	}
	end := EndRunEnded
	switch {
	case cur.BossKilled:
		end = EndBossKilled
	case budgetMin > 0 && float64(minute) >= budgetMin*0.98:
		end = EndTimeCap
	case minute-lastMove >= stallMinutes:
		end = EndStalled
	}
	closeSeg(cur, last, prev, end, minute)
	return append(segs, *cur), nil
}

// closeSeg finishes a segment from the last minute record inside it and the record before it (the counters are cumulative).
func closeSeg(s *ActSegment, last, before minuteRec, why string, exit int) {
	s.ExitMin = exit
	s.ClvlOut, s.GoldOut = last.clvl, last.gold
	s.Kills, s.Deaths, s.PotionsUsed = last.kills-before.kills, last.deaths-before.deaths, last.potUsed-before.potUsed
	if s.BossKilled {
		why = EndBossKilled
	}
	s.End = why
}

// ActRows renders the segments as a table plus one summary line.
func ActRows(w io.Writer, who string, segs []ActSegment, budgetMin float64) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "act\tentry\texit\tclvl\tdeaths\tmerc_deaths\tpotions_bought\tpotions_used\tkills\tgold\tboss\tboss_killed\tend")
	killed := 0
	for _, s := range segs {
		bm := "no"
		if s.BossKilled {
			killed++
			bm = fmt.Sprintf("yes@%d", s.BossMin)
		}
		fmt.Fprintf(tw, "%d\t%d\t%d\t%d>%d\t%d\t%d\t%d\t%d\t%d\t%d>%d\t%s\t%s\t%s\n", s.Act, s.EntryMin, s.ExitMin, s.ClvlIn, s.ClvlOut, s.Deaths, s.MercDeaths, s.PotionsBought, s.PotionsUsed, s.Kills, s.GoldIn, s.GoldOut, s.Boss, bm, s.End)
	}
	tw.Flush()
	last := segs[len(segs)-1]
	fmt.Fprintf(w, "summary: %s: %d act segment(s), clvl %d to %d, %d boss(es) killed, ended at minute %d of a %g minute cap (%s)\n", who, len(segs), segs[0].ClvlIn, last.ClvlOut, killed, last.ExitMin, budgetMin, last.End)
}
