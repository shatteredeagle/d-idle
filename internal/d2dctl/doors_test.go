package d2dctl

import (
	"bufio"
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl/fake"
)

// recorded returns the n-th reply (0 based) of cmd in a doorsprobe transcript: the lines after "> cmd" up to the next "> " line,
// the "ok ..." line apart (a recorded session of the lab engine, FIXTURE capture on a throwaway character).
func recorded(t *testing.T, file, cmd string, n int) *Reply {
	t.Helper()
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 4<<20)
	var r *Reply
	seen := -1
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "> "+cmd:
			seen++
			if seen == n {
				r = &Reply{Cmd: cmd}
			}
		case strings.HasPrefix(line, "> "), strings.HasPrefix(line, "#"):
			if r != nil {
				return r
			}
		case r != nil && strings.HasPrefix(line, "ok"):
			r.Rest = strings.TrimSpace(strings.TrimPrefix(line, "ok"))
		case r != nil:
			r.Lines = append(r.Lines, line)
		}
	}
	if r == nil {
		t.Fatalf("%s: no reply %d of %q", file, n, cmd)
	}
	return r
}

// The Cathedral (level 33) with the Inner Cloister (32) linked 34 cells south, recorded on two act seeds: at arrival the
// Inner Cloister's door to the Cathedral (class 25, 9 x 1, at its cell (10.3, 0.1) = subtile (71, 170) of the Cathedral's
// frame) is a preset of a room that is not up and belongs to level 32, not to the level the hero stands in.
func TestParseDoorsCathedralRecorded(t *testing.T) {
	for _, seed := range []string{"207", "238"} {
		t.Run(seed, func(t *testing.T) {
			file := "testdata/doors/cathedral-seed" + seed + ".txt"
			arrival, err := ParseDoors(recorded(t, file, "debug doors", 0))
			if err != nil {
				t.Fatal(err)
			}
			if len(arrival.Rows) != 6 || arrival.Total != 6 || arrival.Truncated || arrival.Owners[33] != 3 || arrival.Owners[32] != 3 {
				t.Fatalf("%+v", arrival)
			}
			var link Door
			for _, d := range arrival.Rows {
				if d.Class == 25 {
					link = d
				}
			}
			if link.Owner != 32 || !link.Near || link.Built || link.Npc != -1 || link.Mode != "unbuilt" || link.W != 9 || link.H != 1 ||
				link.Orient != "h" || link.SX != 71 || link.SY != 170 || len(link.Pair) != 1 || link.Pair[0] != 33 || !link.Closed() {
				t.Fatalf("the Inner Cloister's door at arrival: %+v", link)
			}
			// beside the edge its room comes up: the same door is built (an object of level 32, index 0), shut, room up
			near, err := ParseDoors(recorded(t, file, "debug doors 32", 0))
			if err != nil {
				t.Fatal(err)
			}
			var built Door
			for _, d := range near.Rows {
				if d.Class == 25 {
					built = d
				}
			}
			if len(near.Rows) != 3 || near.Owners[33] != 0 || built.Owner != 32 || !built.Built || built.Npc != 0 || built.Mode != "NU" || !built.RoomUp || !built.Closed() || built.SX != 71 || built.SY != 170 {
				t.Fatalf("beside the edge: %+v / %+v", near, built)
			}
		})
	}
}

func TestParseDoorsErrors(t *testing.T) {
	if _, err := ParseDoors(&Reply{Rest: "life=3"}); err == nil {
		t.Fatal("a reply that is not the verb's was accepted")
	}
	r := &Reply{Lines: []string{"door\tx"}, Rest: "doors=1 total=1 truncated=1 owners=33:1"}
	d, err := ParseDoors(r)
	if err != nil || len(d.Rows) != 0 || len(r.Bad) != 1 || !d.Truncated {
		t.Fatalf("%+v %v %v", d, r.Bad, err)
	}
}

func TestDoorsOverTheWire(t *testing.T) {
	path, cleanup, err := fake.TempSocket()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	fix := fake.Sample()
	r := recorded(t, "testdata/doors/cathedral-seed238.txt", "debug doors", 0)
	fix.Doors = strings.Join(r.Lines, "\n") + "\nok " + r.Rest
	srv, err := fake.New(path, fix, fake.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	c := New(path, Options{Timeout: 2 * time.Second})
	defer c.Close()
	d, err := c.Doors(context.Background(), 0)
	if err != nil || len(d.Rows) != 6 {
		t.Fatalf("%+v %v", d, err)
	}
	// a fork without the verb answers err: an error, never an empty list
	srv2Path, cleanup2, _ := fake.TempSocket()
	defer cleanup2()
	srv2, err := fake.New(srv2Path, fake.Sample(), fake.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv2.Close()
	c2 := New(srv2Path, Options{Timeout: 2 * time.Second})
	defer c2.Close()
	if d, err := c2.Doors(context.Background(), 0); err == nil || d != nil {
		t.Fatalf("want an error, got %+v %v", d, err)
	}
}
