package d2dctl

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// oldParseMonster is ParseMonster as it was before card readlean2 (strings.Fields, Split, Join), kept as the reference.
func oldParseMonster(line string) (Monster, error) {
	m := Monster{Raw: line}
	f := strings.Fields(line)
	if len(f) < 12 {
		return m, fmt.Errorf("monster: want >=12 fields, got %d", len(f))
	}
	u := -1
	for i := 10; i < len(f); i++ {
		if isUnitTok(f[i]) {
			u = i
			break
		}
	}
	if u < 0 || !strings.HasPrefix(f[9], "lvl") {
		return m, fmt.Errorf("monster: layout changed (no lvl/#unit tokens)")
	}
	var e [8]error
	m.ClassID = f[0]
	m.CellX, e[0] = atof(f[1])
	m.CellY, e[1] = atof(f[2])
	m.SX, e[2] = atoi(f[3])
	m.SY, e[3] = atoi(f[4])
	m.HP, e[4] = ParsePair(f[5])
	m.Mode, m.Boss = f[6], f[7]
	if f[8] != "-" {
		for _, t := range strings.Split(f[8], ",") {
			n, err := atoi(t)
			if err != nil {
				e[5] = err
				continue
			}
			m.Mods = append(m.Mods, n)
		}
	}
	m.Level, e[6] = atoi(strings.TrimPrefix(f[9], "lvl"))
	m.Name = strings.Join(f[10:u], " ")
	m.Unit, e[7] = unitID(f[u])
	if u+1 < len(f) {
		m.Row = f[u+1]
		m.Extra = f[u+2:]
	}
	return m, firstErr(e[:]...)
}

func TestParseMonsterEqualsOld(t *testing.T) {
	long := strings.Repeat("x ", 30)
	for _, line := range []string{
		"fallen1\t12.10\t20.70\t700\t400\t5/9\tNU\t-\t-\tlvl3\tFallen 1\t#100\tA1:3",
		"fallen1 12.1 20.7 700 400 5/9 NU champion 7,26 lvl3 Fallen One #100 A1:3 more extra",
		"a 1 2 3 4 5/9 NU unique 7,x,9,5 lvl3 Big  Boss   Name #7",
		"a 1 2 3 4 5/9 NU unique x,y lvl3 Name #7 row",
		"a 1 2 3 4 5/9 NU unique 7,26, lvl3 Name #7 row ex",
		"a 1 2 3 4 5/9 NU - - lvl3 Name\twith\ttabs #7 row",
		"a 1 2 3 4 5/9 NU - - lvl3 \u00a0Odd\u2003Name #7 row",
		"a 1 2 3 4 5/9 NU - - lvl3 " + long + " #7 r e1 e2 e3 e4 e5 e6 e7 e8 e9 e10 e11 e12 e13 e14 e15 e16 e17 e18 e19 e20 e21",
		"a 1 2 3 4 5/9 NU - - lvl3 NoUnit",
		"too short",
		"a 1 2 3 4 5/9 NU - - xx Name #7",
		"a 1 2 3 4 bad NU - - lvl3 Name #7",
	} {
		got, gerr := ParseMonster(line)
		want, werr := oldParseMonster(line)
		if !reflect.DeepEqual(got, want) || fmt.Sprint(gerr) != fmt.Sprint(werr) {
			t.Errorf("%q:\n got %+v %v\nwant %+v %v", line, got, gerr, want, werr)
		}
	}
}

// fightServer answers monsters, ground and items with a fight-sized reply (122, 30 and 80 lines).
func fightServer(t testing.TB) *Client {
	t.Helper()
	dir, err := os.MkdirTemp("", "readlean2")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, "d.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	var mons, ground, items strings.Builder
	for i := 0; i < 122; i++ {
		boss, mods := "-", "-"
		if i%17 == 0 {
			boss, mods = "champion", "7,26"
		}
		fmt.Fprintf(&mons, "fallen1\t%d.10\t%d.70\t%d\t%d\t%d/9\tNU\t%s\t%s\tlvl%d\tFallen %d\t#%d\tA1:3\n", 12+i%40, 20+i%30, 700+i, 400+i, 1+i%9, boss, mods, 1+i%30, i, 100+i)
	}
	mons.WriteString("ok\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&ground, "gld\t%d Gold\t%d\t331\t#%d\t%d.9\t11.5\n", 100+i, 371+i, 1+i, 40+i%9)
	}
	ground.WriteString("ok\n")
	for i := 0; i < 80; i++ {
		fmt.Fprintf(&items, "{\"id\":%d,\"code\":\"wnd\",\"loc\":\"inventory\",\"name\":\"Item number %d\"}\n", i, i)
	}
	items.WriteString("ok\n")
	reply := map[string]string{"monsters": mons.String(), "ground": ground.String(), "items": items.String()}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				rd := bufio.NewReader(c)
				for {
					l, err := rd.ReadString('\n')
					if err != nil {
						return
					}
					c.Write([]byte(reply[strings.TrimSpace(l)]))
				}
			}()
		}
	}()
	return New(path, Options{})
}

func TestFightReplyLines(t *testing.T) {
	c := fightServer(t)
	defer c.Close()
	for _, tc := range []struct {
		cmd string
		n   int
	}{{"monsters", 122}, {"ground", 30}, {"items", 80}, {"monsters", 122}} {
		r, err := c.Do(context.Background(), tc.cmd)
		if err != nil || len(r.Lines) != tc.n {
			t.Fatalf("%s: %d lines, %v", tc.cmd, len(r.Lines), err)
		}
	}
	r, _ := c.Do(context.Background(), "ground")
	if r.Lines[29] != "gld\t129 Gold\t400\t331\t#30\t42.9\t11.5" {
		t.Fatalf("last line %q", r.Lines[29])
	}
}

// BenchmarkFightReads is the line reader and the monster, ground and item parsers on a fight-sized read.
func BenchmarkFightReads(b *testing.B) {
	c := fightServer(b)
	defer c.Close()
	ctx := context.Background()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if l, err := c.Monsters(ctx); err != nil || len(l.Items) != 122 {
			b.Fatal(err)
		}
		if l, err := c.Ground(ctx); err != nil || len(l.Items) != 30 {
			b.Fatal(err)
		}
		if _, _, err := c.Items(ctx); err != nil {
			b.Fatal(err)
		}
	}
}
