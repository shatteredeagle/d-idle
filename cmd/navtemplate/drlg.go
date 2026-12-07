package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// The d2d fork's drlg-dump (a GPL tool we only run, never copy) builds a level for a map seed the way game.exe does
// and prints its rooms (def, file variant, template origin) and each room's collision grid. The tool uses it to map
// maze levels to their templates, to check the DS1 renderer against the generator, and to sample outdoor levels.

type dumpRoom struct {
	X, Y, W, H   int // tiles, level-relative
	Def, File    int
	AtX, AtY     int // template origin
	Kind         int
	HasDef       bool
	Coll         []byte // W*5 x H*5 flags, from the collision mode
	CollW, CollH int
}

type dumpLevel struct {
	Level, Seed int
	Rooms       []*dumpRoom
}

// runDump runs drlg-dump for seeds lo..hi of one level into dir and returns the parsed levels (collision too when asked).
func runDump(bin, mpqDir string, level, lo, hi int, dir string, coll bool) ([]*dumpLevel, error) {
	rd := filepath.Join(dir, fmt.Sprintf("L%d-rooms", level))
	cd := filepath.Join(dir, fmt.Sprintf("L%d-coll", level))
	if err := os.MkdirAll(rd, 0o755); err != nil {
		return nil, err
	}
	rng := fmt.Sprintf("%d-%d", lo, hi)
	if out, err := exec.Command(bin, mpqDir, rng, strconv.Itoa(level), rd).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("drlg-dump %d %s: %v: %s", level, rng, err, lastLine(out))
	}
	if coll {
		if err := os.MkdirAll(cd, 0o755); err != nil {
			return nil, err
		}
		if out, err := exec.Command(bin, mpqDir, rng, strconv.Itoa(level), cd, "collision").CombinedOutput(); err != nil {
			return nil, fmt.Errorf("drlg-dump collision %d %s: %v: %s", level, rng, err, lastLine(out))
		}
	}
	var out []*dumpLevel
	for s := lo; s <= hi; s++ {
		dl, err := parseRooms(filepath.Join(rd, fmt.Sprintf("%d.txt", s)))
		if err != nil {
			continue
		}
		dl.Level, dl.Seed = level, s
		if coll {
			_ = parseColl(filepath.Join(cd, fmt.Sprintf("%d.txt", s)), dl)
		}
		out = append(out, dl)
	}
	return out, nil
}

func lastLine(b []byte) string {
	s := strings.Split(strings.TrimSpace(string(b)), "\n")
	return s[len(s)-1]
}

// parseRooms reads "X,Y WxH kind K seed S def D file F at AX,AY" lines.
func parseRooms(path string) (*dumpLevel, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dl := &dumpLevel{}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 4 || fs[2] != "kind" {
			continue
		}
		r := &dumpRoom{}
		if _, err := fmt.Sscanf(fs[0], "%d,%d", &r.X, &r.Y); err != nil {
			continue
		}
		if _, err := fmt.Sscanf(fs[1], "%dx%d", &r.W, &r.H); err != nil {
			continue
		}
		for i := 2; i+1 < len(fs); i++ {
			switch fs[i] {
			case "kind":
				r.Kind, _ = strconv.Atoi(fs[i+1])
			case "def":
				r.Def, _ = strconv.Atoi(fs[i+1])
				r.HasDef = true
			case "file":
				r.File, _ = strconv.Atoi(fs[i+1])
			case "at":
				fmt.Sscanf(fs[i+1], "%d,%d", &r.AtX, &r.AtY)
			}
		}
		dl.Rooms = append(dl.Rooms, r)
	}
	return dl, sc.Err()
}

// parseColl reads "col X,Y" blocks of hex rows (two digits per subtile) and attaches them to the rooms by position.
func parseColl(path string, dl *dumpLevel) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	at := map[[2]int]*dumpRoom{}
	for _, r := range dl.Rooms {
		at[[2]int{r.X, r.Y}] = r
	}
	var cur *dumpRoom
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		l := sc.Text()
		if strings.HasPrefix(l, "col ") {
			var x, y int
			fmt.Sscanf(l[4:], "%d,%d", &x, &y)
			cur = at[[2]int{x, y}]
			if cur != nil {
				cur.Coll, cur.CollW, cur.CollH = nil, 0, 0
			}
			continue
		}
		if cur == nil || !strings.HasPrefix(l, " ") {
			continue
		}
		h := strings.TrimSpace(l)
		if len(h)%2 != 0 {
			continue
		}
		row := make([]byte, len(h)/2)
		for i := range row {
			v, err := strconv.ParseUint(h[2*i:2*i+2], 16, 8)
			if err != nil {
				return err
			}
			row[i] = byte(v)
		}
		if cur.CollW == 0 {
			cur.CollW = len(row)
		}
		if len(row) == cur.CollW {
			cur.Coll = append(cur.Coll, row...)
			cur.CollH++
		}
	}
	return sc.Err()
}
