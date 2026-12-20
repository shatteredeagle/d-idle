package d2dctl_test

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
)

// loadWireFile reads one testdata/wire/<file>: the block format of lockstep.txt (wire_lockstep_test.go). The input and
// vault pins use it too. A block without tag, source, request or reply, or a tag other than V, S, U, fails.
func loadWireFile(t *testing.T, file string) (map[string]wireBlock, []string) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "wire", file))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	blocks := map[string]wireBlock{}
	var order []string
	var cur *wireBlock
	end := func() {
		if cur == nil {
			return
		}
		if cur.tag == "" || cur.source == "" || cur.req == "" || len(cur.reply) == 0 {
			t.Fatalf("%s: block %q incomplete: %+v", file, cur.name, *cur)
		}
		if cur.tag != "V" && cur.tag != "S" && cur.tag != "U" {
			t.Errorf("%s: block %s: tag %q is not V, S or U", file, cur.name, cur.tag)
		}
		if _, dup := blocks[cur.name]; dup {
			t.Fatalf("%s: duplicate block %q", file, cur.name)
		}
		blocks[cur.name] = *cur
		order = append(order, cur.name)
		cur = nil
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<16), 4<<20)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "# block "):
			end()
			rest := strings.TrimPrefix(l, "# block ")
			name, rest, _ := strings.Cut(rest, " tag=")
			tag, src, _ := strings.Cut(rest, " source=")
			cur = &wireBlock{name: name, tag: tag, source: src}
		case l == "#" || strings.HasPrefix(l, "# "):
			// a comment; a payload row such as a debug grid line starts with "#" but never with "# "
		case l == "":
			end()
		case cur != nil && strings.HasPrefix(l, "> "):
			cur.req = l[2:]
		case cur != nil:
			cur.reply = append(cur.reply, l)
		default:
			t.Fatalf("%s: stray line outside a block: %q", file, l)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	end()
	return blocks, order
}

// wireStatus checks that the last reply line of every block is a status line, and reports the tag counts.
func wireStatus(t *testing.T, file string, blocks map[string]wireBlock, order []string) {
	t.Helper()
	n := map[string]int{}
	for _, name := range order {
		b := blocks[name]
		n[b.tag]++
		last := b.reply[len(b.reply)-1]
		if last != "ok" && !strings.HasPrefix(last, "ok ") && !strings.HasPrefix(last, "err ") {
			t.Errorf("%s: block %s: last reply line %q is not a status line", file, name, last)
		}
	}
	t.Logf("%s: %d blocks, V=%d S=%d U=%d", file, len(order), n["V"], n["S"], n["U"])
}

// onWire serves one block, runs call through the real client and checks the one request line the server saw.
func onWire(t *testing.T, b wireBlock, call func(c *d2dctl.Client)) {
	t.Helper()
	srv := serveReplay(t, b)
	c := wireClient(srv)
	call(c)
	if reqs := srv.requests(t, c); len(reqs) != 1 || reqs[0] != b.req {
		t.Fatalf("block %s: requests %q, want %q", b.name, reqs, b.req)
	}
}

// onWireSeq is onWire for several blocks in a row; it returns the request lines.
func onWireSeq(t *testing.T, seq []wireBlock, call func(c *d2dctl.Client)) []string {
	t.Helper()
	srv := serveReplay(t, seq...)
	c := wireClient(srv)
	call(c)
	got := srv.requests(t, c)
	var want []string
	for _, b := range seq {
		want = append(want, b.req)
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("requests %q, want %q", got, want)
	}
	return got
}

// needKV fails with the token's name when a reply lacks it (an unknown extra token is never a failure).
func needKV(t *testing.T, what string, kv d2dctl.KV, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if _, ok := kv.Get(k); !ok {
			t.Errorf("%s: token %q missing from the reply", what, k)
		}
	}
}

// needJSON walks dotted paths ("player.gold", "stats.base.str", "items.0.code") of one JSON line and compares the
// value's text; a path that is not there fails with its name. Extra keys are allowed.
func needJSON(t *testing.T, what, line string, want map[string]string) {
	t.Helper()
	var root any
	dec := json.NewDecoder(strings.NewReader(line))
	dec.UseNumber()
	if err := dec.Decode(&root); err != nil {
		t.Fatalf("%s: not one JSON line: %v", what, err)
	}
	for path, w := range want {
		v := root
		for _, seg := range strings.Split(path, ".") {
			switch x := v.(type) {
			case map[string]any:
				v = x[seg]
			case []any:
				var i int
				if _, err := fmt.Sscanf(seg, "%d", &i); err != nil || i < 0 || i >= len(x) {
					v = nil
				} else {
					v = x[i]
				}
			default:
				v = nil
			}
		}
		if v == nil {
			t.Errorf("%s: path %q missing from the reply", what, path)
			continue
		}
		if got := fmt.Sprint(v); w != "*" && got != w {
			t.Errorf("%s: %s = %s, want %s", what, path, got, w)
		}
	}
}

// bodyJSON is the one JSON line of a data reply: the first payload line, else the status rest.
func bodyJSON(rep *d2dctl.Reply) string {
	if len(rep.Lines) > 0 {
		return rep.Lines[0]
	}
	return rep.Rest
}

func readFileTrim(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.FromSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func TestWireReadsFileShape(t *testing.T) {
	blocks, order := loadWireFile(t, "reads.txt")
	wireStatus(t, "reads.txt", blocks, order)
	// every verb of verb-map families 5, 6 and 7 that the bot or its tools send has at least one block
	need := []string{"ping", "info", "state-ingame", "state-gamemenu-open", "state-charselect", "dump-head", "dump-player",
		"dump-stats", "dump-skills", "dump-items", "dump-quests", "dump-ui", "dump-merc", "dump-time", "dump-vendor",
		"monsters", "npcs", "ground", "items", "menu", "caps", "debug-level", "debug-levelmap", "debug-levelmonsters",
		"debug-presets", "debug-objects", "debug-objectlist", "debug-warps", "debug-warptriggers", "debug-doors",
		"debug-portals", "debug-players", "debug-missiles", "debug-grid", "debug-blocked-0", "debug-itemat",
		"debug-corpses", "debug-states", "debug-attack", "debug-passives", "debug-layout", "debug-nearby",
		"debug-minions", "debug-skillstate", "debug-combatlog"}
	for _, n := range need {
		if _, ok := blocks[n]; !ok {
			t.Errorf("block %s missing", n)
		}
	}
	// the verb map says which verbs exist; each request line of a family 5, 6 or 7 verb is covered by a block
	covered := map[string]bool{}
	for _, b := range blocks {
		f := strings.Fields(b.req)
		covered[f[0]] = true
		if f[0] == "debug" && len(f) > 1 {
			covered["debug "+f[1]] = true
		}
		if f[0] == "dump" && len(f) > 1 {
			for _, s := range strings.Split(f[1], ",") {
				covered["dump "+s] = true
			}
		}
	}
	for _, v := range []string{"ping", "info", "state", "monsters", "npcs", "ground", "items", "menu", "caps",
		"dump player", "dump stats", "dump items", "dump ui", "dump vendor", "dump merc",
		"debug level", "debug levelmap", "debug levelmonsters", "debug presets", "debug objects", "debug objectlist",
		"debug warps", "debug warptriggers", "debug doors", "debug portals", "debug players", "debug missiles",
		"debug grid", "debug blocked", "debug itemat", "debug corpses", "debug states", "debug attack", "debug passives",
		"debug layout", "debug nearby", "debug combatlog", "debug minions", "debug skillstate"} {
		if !covered[v] {
			t.Errorf("verb %q has no block", v)
		}
	}
}

// TestWireReadsFixturesAgree: the dump blocks that were copied from the d2dsrc fixtures stay equal to them, so a fixture
// that gets re-recorded shows up here instead of drifting.
func TestWireReadsFixturesAgree(t *testing.T) {
	blocks, _ := loadWireFile(t, "reads.txt")
	for name, file := range map[string]string{"dump-head": "dump_head_late.json", "dump-quests": "dump_quests.json"} {
		want := readFileTrim(t, "../d2dsrc/testdata/"+file)
		if got := blocks[name].reply[0]; got != want {
			t.Errorf("%s differs from internal/d2dsrc/testdata/%s", name, file)
		}
	}
	for name, file := range map[string]string{"dump-items": "dump_items_late.json"} {
		var a, b any
		if err := json.Unmarshal([]byte(blocks[name].reply[0]), &a); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(readFileTrim(t, "../d2dsrc/testdata/"+file)), &b); err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(a) != fmt.Sprint(b) {
			t.Errorf("%s differs from internal/d2dsrc/testdata/%s (as JSON)", name, file)
		}
	}
}

func TestWireReadsScalars(t *testing.T) {
	blocks, _ := loadWireFile(t, "reads.txt")
	t.Run("ping", func(t *testing.T) {
		onWire(t, blocks["ping"], func(c *d2dctl.Client) {
			if err := c.Ping(wctx()); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("info", func(t *testing.T) {
		onWire(t, blocks["info"], func(c *d2dctl.Client) {
			in, err := c.Info(wctx())
			if err != nil {
				t.Fatal(err)
			}
			needKV(t, "info", in.KV, "w", "h", "frame")
			if in.W != 800 || in.H != 600 || in.Frame != 823 {
				t.Errorf("info %+v", in)
			}
		})
	})
	states := []struct {
		block string
		want  d2dctl.State
		menu  bool
		tok   []string
	}{
		{"state-ingame", d2dctl.State{Screen: "ingame", Class: "4", Name: "Drilly", Difficulty: 0, Level: 4, Gold: 0, Exp: 7647,
			Life: d2dctl.Pair{Cur: 40, Max: 43}, Mana: d2dctl.Pair{Cur: 41, Max: 41}, GameMenu: "0:0"}, false,
			[]string{"screen", "class", "name", "difficulty", "gold", "life", "mana", "level", "exp", "gamemenu", "menu", "lskill", "rskill", "waypoint", "items", "merc"}},
		{"state-gamemenu-open", d2dctl.State{Screen: "ingame", Class: "4", Name: "Drilly", Level: 4, Exp: 7647,
			Life: d2dctl.Pair{Cur: 40, Max: 43}, Mana: d2dctl.Pair{Cur: 41, Max: 41}, GameMenu: "1:0"}, true, []string{"gamemenu"}},
		{"state-charselect", d2dctl.State{Screen: "charselect", Class: "-", Name: "-", Difficulty: -1, GameMenu: "0:0"}, false,
			[]string{"screen"}},
	}
	for _, tc := range states {
		t.Run(tc.block, func(t *testing.T) {
			onWire(t, blocks[tc.block], func(c *d2dctl.Client) {
				got, rep, err := c.State(wctx())
				if err != nil || rep == nil {
					t.Fatalf("%v %v", err, rep)
				}
				needKV(t, tc.block, got.KV, tc.tok...)
				g, w := got, tc.want
				g.KV = d2dctl.KV{}
				if g.Screen != w.Screen || g.Class != w.Class || g.Name != w.Name || g.Level != w.Level || g.Gold != w.Gold ||
					g.Exp != w.Exp || g.Life != w.Life || g.Mana != w.Mana || g.GameMenu != w.GameMenu {
					t.Errorf("state %+v, want %+v", g, w)
				}
				if got.GameMenuOpen() != tc.menu {
					t.Errorf("GameMenuOpen = %v", got.GameMenuOpen())
				}
			})
		})
	}
	t.Run("state without a scene is a CmdError the snapshot reader degrades on", func(t *testing.T) {
		onWire(t, blocks["state-no-scene"], func(c *d2dctl.Client) {
			_, _, err := c.State(wctx())
			var ce *d2dctl.CmdError
			if !errors.As(err, &ce) || ce.Msg != "no scene" {
				t.Fatalf("err %v", err)
			}
		})
	})
	t.Run("caps", func(t *testing.T) {
		onWire(t, blocks["caps"], func(c *d2dctl.Client) {
			caps, err := c.Caps(wctx())
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{d2dctl.CapItemEquip, d2dctl.CapReadMinions, d2dctl.CapInputBuy, d2dctl.CapCubeMake, d2dctl.CapLabels} {
				if !d2dctl.HasCap(caps, want) {
					t.Errorf("cap %q not parsed from %q", want, caps)
				}
			}
		})
		onWire(t, blocks["caps-unknown"], func(c *d2dctl.Client) {
			caps, err := c.Caps(wctx())
			if err != nil || len(caps) != 0 {
				t.Fatalf("stock d2d: caps %q err %v, want none and no error", caps, err)
			}
		})
	})
}

func TestWireReadsDump(t *testing.T) {
	blocks, _ := loadWireFile(t, "reads.txt")
	t.Run("typed callers", func(t *testing.T) {
		onWire(t, blocks["dump-player"], func(c *d2dctl.Client) {
			purse, stash, err := c.Gold(wctx())
			if err != nil || purse != 12000 || stash != 300 {
				t.Fatalf("Gold = %d %d %v", purse, stash, err)
			}
		})
		onWire(t, blocks["dump-stats"], func(c *d2dctl.Client) {
			a, ok, err := c.BaseAttrs(wctx())
			if err != nil || !ok || a != [4]int{20, 25, 30, 60} {
				t.Fatalf("BaseAttrs = %v %v %v", a, ok, err)
			}
		})
		onWire(t, blocks["dump-ui"], func(c *d2dctl.Client) {
			ui, err := c.UI(wctx())
			if err != nil {
				t.Fatal(err)
			}
			if ui.Stash || ui.Vendor || ui.GameMenu || !ui.NPCMenu || ui.Held != "jav" {
				t.Errorf("ui %+v", ui)
			}
		})
		onWire(t, blocks["dump-items"], func(c *d2dctl.Client) {
			cur, max, err := c.Durability(wctx())
			if err != nil || cur != 20 || max != 20 {
				t.Fatalf("Durability = %d %d %v", cur, max, err)
			}
		})
		onWire(t, blocks["dump-vendor"], func(c *d2dctl.Client) {
			v, err := c.Vendor(wctx())
			if err != nil || !v.Open || v.NPC != 4 || len(v.Items) != 2 || v.Items[0].Code != "wnd" || v.Items[0].Price != 205 {
				t.Fatalf("Vendor = %+v %v", v, err)
			}
		})
		onWire(t, blocks["dump-vendor-unknown"], func(c *d2dctl.Client) {
			if _, err := c.Vendor(wctx()); !errors.Is(err, d2dctl.ErrNoVendorDump) {
				t.Fatalf("err %v, want ErrNoVendorDump", err)
			}
		})
		onWire(t, blocks["dump-unknown-verb"], func(c *d2dctl.Client) {
			var ce *d2dctl.CmdError
			if _, err := c.Do(wctx(), "dump items"); !errors.As(err, &ce) || !strings.Contains(ce.Msg, "unknown verb") {
				t.Fatalf("err %v", err)
			}
		})
	})
	// sections the bot reads through internal/d2dsrc (its own parser, pinned there with the same fixtures): here the wire
	// contract, one JSON line with the keys the reader asks for
	sections := map[string]map[string]string{
		"dump-head": {"v": "1", "time.tick": "*", "time.game_ms": "*", "player.name": "Soaky", "player.class": "sorceress",
			"player.level": "24", "player.life.0": "180", "player.mana.1": "150", "stats.base.str": "20", "stats.res.fire": "20",
			"stats.res_cap.0": "75", "skills.base_levels": "*", "ui.held": "*", "merc.present": "*"},
		"dump-player":      {"v": "1", "player.gold": "12000", "player.stash_gold": "300", "player.area": "3", "player.x": "40.3"},
		"dump-stats":       {"stats.base.vit": "30", "stats.bonus.3": "10", "stats.defense": "120"},
		"dump-skills":      {"skills.base_levels": "*"},
		"dump-ui":          {"ui.stash": "false", "ui.npc_menu": "*", "ui.game_menu": "false"},
		"dump-merc":        {"merc.present": "*", "merc.code": "*", "merc.dead": "*"},
		"dump-time":        {"time.frame": "90210", "time.game_ms": "3600000", "time.tick": "90000", "time.lockstep": "true"},
		"dump-items":       {"items.0.id": "9", "items.0.code": "wnd", "items.0.loc": "body", "items.0.dur.1": "20", "items.0.flags.identified": "true"},
		"dump-quests":      {"quests.diff.0.47": "8193", "quests.waypoints.0": "3"},
		"dump-merc-desert": {"merc.present": "true", "merc.code": "*"},
	}
	for name, want := range sections {
		t.Run(name, func(t *testing.T) {
			b := blocks[name]
			onWire(t, b, func(c *d2dctl.Client) {
				rep, err := c.Do(wctx(), b.req)
				if err != nil {
					t.Fatal(err)
				}
				needJSON(t, name, bodyJSON(rep), want)
			})
		})
	}
}

func TestWireReadsLists(t *testing.T) {
	blocks, _ := loadWireFile(t, "reads.txt")
	t.Run("monsters", func(t *testing.T) {
		onWire(t, blocks["monsters"], func(c *d2dctl.Client) {
			l, err := c.Monsters(wctx())
			if err != nil || len(l.Items) != 6 || len(l.Bad) != 0 {
				t.Fatalf("%v bad %q n %d", err, l.Bad, len(l.Items))
			}
			m := l.Items[3]
			if m.Name != "Griswold" || m.Unit != 81 || m.Boss != "superunique" || len(m.Mods) != 2 || m.HP.Max != 412 || m.Level != 8 || m.Mode != "NU" {
				t.Errorf("%+v", m)
			}
			if !l.Items[0].IsBoss() || l.Items[0].Name != "Champion Skeleton Archer" || l.Items[0].ClassID != "sk_archer1" {
				t.Errorf("%+v", l.Items[0])
			}
		})
	})
	t.Run("npcs", func(t *testing.T) {
		onWire(t, blocks["npcs"], func(c *d2dctl.Client) {
			l, err := c.NPCs(wctx())
			if err != nil || len(l.Items) != 8 || len(l.Bad) != 0 {
				t.Fatalf("%v bad %q n %d", err, l.Bad, len(l.Items))
			}
			if n := l.Items[2]; n.Name != "Akara" || !n.HasMenu || n.Index != 9 || n.CellX != 24.5 || n.CellY != 15.5 {
				t.Errorf("%+v", n)
			}
			if n := l.Items[5]; n.Name != "Your Private Stash" || n.HasMenu || n.Index != 14 {
				t.Errorf("a name with spaces: %+v", n)
			}
		})
	})
	t.Run("ground", func(t *testing.T) {
		onWire(t, blocks["ground"], func(c *d2dctl.Client) {
			l, err := c.Ground(wctx())
			if err != nil || len(l.Items) != 6 || len(l.Bad) != 0 {
				t.Fatalf("%v bad %q n %d", err, l.Bad, len(l.Items))
			}
			g := l.Items[0]
			if !g.IsGold() || g.Label != "2 Gold" || g.Unit != 1 || g.SX != 3627 {
				t.Errorf("%+v", g)
			}
			if x, y, ok := g.Cell(); !ok || x != 46.1 || y != 43.1 {
				t.Errorf("cell %v %v %v", x, y, ok)
			}
			if g := l.Items[5]; g.Code != "lgl" || g.Label != "Superior Leather Gloves" || g.Unit != 6 {
				t.Errorf("%+v", g)
			}
		})
	})
	t.Run("items", func(t *testing.T) {
		onWire(t, blocks["items"], func(c *d2dctl.Client) {
			items, rep, err := c.Items(wctx())
			if err != nil || len(items) != 2 || len(rep.Bad) != 0 {
				t.Fatalf("%v bad %q n %d", err, rep.Bad, len(items))
			}
			it := items[0]
			for _, k := range []string{"loc", "slot", "q", "panel", "id", "size", "at"} {
				if _, ok := it.Attrs[k]; !ok {
					t.Errorf("attribute %q missing", k)
				}
			}
			if it.Code != "sst" || it.Loc() != 1 || it.Attrs["id"] != "1" || it.Attrs["size"] != "1x3" || len(it.Tooltip) != 4 || it.Tooltip[0] != "Short Staff" {
				t.Errorf("%+v", it)
			}
		})
	})
	t.Run("menu", func(t *testing.T) {
		onWire(t, blocks["menu"], func(c *d2dctl.Client) {
			l, err := c.Menu(wctx())
			if err != nil || len(l.Items) != 3 {
				t.Fatalf("%v %+v", err, l.Items)
			}
			if m, ok := d2dctl.FindLine(l.Items, "talk"); !ok || m.X != 464 || m.Y != 43 {
				t.Errorf("talk line %+v %v", m, ok)
			}
			if l.Items[0].Text != "Deckard Cain" {
				t.Errorf("header %+v", l.Items[0])
			}
		})
		onWire(t, blocks["menu-closed"], func(c *d2dctl.Client) {
			l, err := c.Menu(wctx())
			if err != nil || len(l.Items) != 0 {
				t.Fatalf("%v %+v", err, l.Items)
			}
		})
	})
}

func TestWireReadsDebug(t *testing.T) {
	blocks, _ := loadWireFile(t, "reads.txt")
	cases := []struct {
		block string
		check func(t *testing.T, c *d2dctl.Client)
	}{
		{"debug-level", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Level(wctx())
			if err != nil || l.ID != 4 || l.X != 38.62 || l.W != 80 || l.H != 80 || l.OriginX != 1000 || l.OriginY != 1000 {
				t.Fatalf("%+v %v", l, err)
			}
		}},
		{"debug-players", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Players(wctx())
			if err != nil || len(l.Items) != 1 || l.Items[0].Name != "Drilly" || l.Items[0].ID != 1 || l.Items[0].Seat != -1 || l.Items[0].Level != -1 {
				t.Fatalf("%+v %v", l.Items, err)
			}
		}},
		{"debug-portals", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Portals(wctx())
			if err != nil || len(l.Items) != 1 || l.Items[0] != (d2dctl.Portal{Raw: l.Items[0].Raw, Which: 2, Level: 4, X: 25.1, Y: 57.7}) {
				t.Fatalf("%+v %v", l.Items, err)
			}
		}},
		{"debug-portals-none", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Portals(wctx())
			if err != nil || len(l.Items) != 0 {
				t.Fatalf("%+v %v", l.Items, err)
			}
		}},
		{"debug-presets", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Presets(wctx())
			if err != nil || len(l.Items) != 6 {
				t.Fatalf("%v presets %d (the room rows are not presets: bad %q)", err, len(l.Items), l.Bad)
			}
			if p := l.Items[0]; p.Index != 0 || p.ObjectID != 30 || p.X != 44.5 || p.Name != "Tree of Inifuss" || p.Hidden {
				t.Errorf("%+v", p)
			}
			rooms := d2dctl.Rooms(l.Reply)
			if len(rooms) != 2 || rooms[1].Type != 11 || rooms[1].X != 76 {
				t.Errorf("rooms %+v", rooms)
			}
		}},
		{"debug-objects", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Objects(wctx())
			if err != nil || len(l.Items) != 6 || l.Items[2].Kind != "chest" || l.Items[2].Mode != "NU" || l.Items[0].Index != 0 {
				t.Fatalf("%+v %v", l.Items, err)
			}
		}},
		{"debug-objectlist", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.ObjectList(wctx())
			if err != nil || len(l.Items) != 2 || l.Items[0].Class != 30 || l.Items[0].OperateFn != 12 || l.Items[1].Mode != "NU" || len(l.Bad) != 1 {
				t.Fatalf("%+v bad %q %v", l.Items, l.Bad, err)
			}
		}},
		{"debug-warps", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Warps(wctx())
			if err != nil || len(l.Items) != 1 || l.Items[0].To != 10 || l.Items[0].HasClick {
				t.Fatalf("%+v %v", l.Items, err)
			}
		}},
		{"debug-warps-click", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Warps(wctx())
			if err != nil || len(l.Items) != 2 || !l.Items[0].HasClick || l.Items[0].ClickX != 18.5 || l.Items[1].HasClick {
				t.Fatalf("%+v %v", l.Items, err)
			}
		}},
		{"debug-warptriggers", func(t *testing.T, c *d2dctl.Client) {
			w, err := c.WarpTriggers(wctx())
			if err != nil || w.Level != 2 || len(w.Warps) != 1 || w.Warps[0].To != 8 || len(w.Warps[0].Click) != 2 || w.Warps[0].Unit != [2]int{335, 140} {
				t.Fatalf("%+v %v", w, err)
			}
		}},
		{"debug-levelmap", func(t *testing.T, c *d2dctl.Client) {
			m, err := c.LevelMap(wctx())
			if err != nil || m.Level != 5 || m.W != 120 || len(m.Rooms) != 2 || len(m.Objects) != 1 || m.Objects[0].Name != "Tree of Inifuss" {
				t.Fatalf("%+v %v", m, err)
			}
		}},
		{"debug-levelmonsters", func(t *testing.T, c *d2dctl.Client) {
			m, err := c.LevelMonsters(wctx())
			if err != nil || m.Level != 75 || m.Unit != "cell" || len(m.RoomsUp) != 9 || len(m.Presets) == 0 {
				t.Fatalf("level %v presets %v err %v", m, 0, err)
			}
		}},
		{"debug-doors", func(t *testing.T, c *d2dctl.Client) {
			d, err := c.Doors(wctx(), 0)
			if err != nil || len(d.Rows) != 6 || d.Total != 6 || d.Truncated || d.Owners[33] != 3 || d.Owners[32] != 3 {
				t.Fatalf("%+v %v", d, err)
			}
			if r := d.Rows[0]; r.Owner != 33 || r.Class != 63 || r.W != 4 || r.H != 1 || r.Mode != "NU" || !r.Built || r.Hidden {
				t.Errorf("%+v", r)
			}
		}},
		{"debug-doors-unknown", func(t *testing.T, c *d2dctl.Client) {
			if _, err := c.Doors(wctx(), 0); err == nil {
				t.Fatal("an unknown verb must be an error")
			}
		}},
		{"debug-missiles", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Missiles(wctx())
			if err != nil || len(l.Items) != 2 || l.Items[0].Name != "firebolt" || l.Items[0].OwnerType != 0 || l.Items[1].OwnerType != -1 || l.Items[0].Speed != 8 {
				t.Fatalf("%+v %v", l.Items, err)
			}
		}},
		{"debug-grid", func(t *testing.T, c *d2dctl.Client) {
			rows, err := c.Grid(wctx(), 5)
			if err != nil || len(rows) != 1 || len(rows[0]) < 50 || strings.Trim(rows[0], "#.") != "" {
				t.Fatalf("%d rows %v", len(rows), err)
			}
		}},
		{"debug-blocked-0", func(t *testing.T, c *d2dctl.Client) {
			b, err := c.Blocked(wctx(), 12.5, 9.5)
			if err != nil || b {
				t.Fatalf("%v %v", b, err)
			}
		}},
		{"debug-blocked-1", func(t *testing.T, c *d2dctl.Client) {
			b, err := c.Blocked(wctx(), 3, 3)
			if err != nil || !b {
				t.Fatalf("%v %v", b, err)
			}
		}},
		{"debug-itemat", func(t *testing.T, c *d2dctl.Client) {
			x, y, err := c.ItemAt(wctx(), 6)
			if err != nil || x != 433 || y != 329 {
				t.Fatalf("%d %d %v", x, y, err)
			}
		}},
		{"debug-itemat-missing", func(t *testing.T, c *d2dctl.Client) {
			var ce *d2dctl.CmdError
			if _, _, err := c.ItemAt(wctx(), 9); !errors.As(err, &ce) || ce.Msg != "no such item" {
				t.Fatalf("%v", err)
			}
		}},
		{"debug-corpses", func(t *testing.T, c *d2dctl.Client) {
			l, err := c.Corpses(wctx())
			if err != nil || len(l.Items) != 1 || l.Items[0].Level != 1 || l.Items[0].Items != 4 || l.Items[0].X != 30.7 {
				t.Fatalf("%+v %v", l.Items, err)
			}
		}},
		{"debug-states", func(t *testing.T, c *d2dctl.Client) {
			b, err := c.Buffs(wctx())
			if err != nil || len(b) != 1 || b[0] != (d2dctl.Buff{Skill: 40, Level: 1}) {
				t.Fatalf("%v %v", b, err)
			}
		}},
		{"debug-states-unknown", func(t *testing.T, c *d2dctl.Client) {
			var ce *d2dctl.CmdError
			if _, err := c.Buffs(wctx()); !errors.As(err, &ce) {
				t.Fatalf("%v", err)
			}
		}},
		{"debug-attack", func(t *testing.T, c *d2dctl.Client) {
			kv, err := c.Attack(wctx())
			if err != nil {
				t.Fatal(err)
			}
			needKV(t, "attack", kv, "dmg", "ar", "def", "block", "res")
		}},
		{"debug-passives", func(t *testing.T, c *d2dctl.Client) {
			kv, err := c.Passives(wctx())
			if err != nil || len(kv.Order) != 2 {
				t.Fatalf("%+v %v", kv, err)
			}
			needKV(t, "passives", kv, "16", "79")
		}},
		// layout and nearby are sent by tools through Do, not by a typed method: only the text is pinned here
		{"debug-layout", func(t *testing.T, c *d2dctl.Client) {
			rep, err := c.Do(wctx(), "debug layout")
			if err != nil || len(rep.Lines) != 4 || strings.Count(rep.Lines[0], "\t") != 4 {
				t.Fatalf("%+v %v", rep, err)
			}
		}},
		{"debug-nearby", func(t *testing.T, c *d2dctl.Client) {
			rep, err := c.Do(wctx(), "debug nearby")
			if err != nil || len(rep.Lines) != 3 || strings.Count(rep.Lines[0], "\t") != 2 {
				t.Fatalf("%+v %v", rep, err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.block, func(t *testing.T) {
			b, ok := blocks[tc.block]
			if !ok {
				t.Fatalf("block %s missing", tc.block)
			}
			onWire(t, b, func(c *d2dctl.Client) { tc.check(t, c) })
		})
	}
}

func TestWireReadsCombat(t *testing.T) {
	blocks, _ := loadWireFile(t, "reads.txt")
	t.Run("minions", func(t *testing.T) {
		onWire(t, blocks["debug-minions"], func(c *d2dctl.Client) {
			m, err := c.Minions(wctx())
			if err != nil || m.Hero != 1 || len(m.Minions) != 2 || m.Minions[0].Name != "claygolem" || !m.Minions[0].IsHidden("ttl") || m.Minions[1].TTL != 300 {
				t.Fatalf("%+v %v", m, err)
			}
		})
	})
	t.Run("skillstate", func(t *testing.T) {
		onWire(t, blocks["debug-skillstate"], func(c *d2dctl.Client) {
			s, err := c.SkillState(wctx())
			if err != nil || s.Class != 1 || s.Left != 36 || s.Right != 59 {
				t.Fatalf("%+v %v", s, err)
			}
			if r, ok := s.Skill(59); !ok || r.Usable || r.Cooldown != 18 || !r.IsHidden("status") {
				t.Errorf("%+v %v", r, ok)
			}
		})
	})
	t.Run("combatlog with n and without", func(t *testing.T) {
		for _, name := range []string{"debug-combatlog", "debug-combatlog-default"} {
			n := 3
			if name == "debug-combatlog-default" {
				n = 0
			}
			onWire(t, blocks[name], func(c *d2dctl.Client) {
				l, err := c.CombatLog(wctx(), n)
				if err != nil || !l.Enabled || l.Total != 4 || len(l.Events) != 3 || l.Count("kill") != 1 || !l.Events[0].ByHero || !l.Events[0].IsHidden("amount") {
					t.Fatalf("%s: %+v %v", name, l, err)
				}
			})
		}
	})
	t.Run("flag off is an error that names the verb", func(t *testing.T) {
		onWire(t, blocks["debug-combatlog-off"], func(c *d2dctl.Client) {
			_, err := c.CombatLog(wctx(), 0)
			if !errors.Is(err, d2dctl.ErrCombatRead) || !strings.Contains(err.Error(), "combatlog") || !strings.Contains(err.Error(), "--read-combat") {
				t.Fatalf("%v", err)
			}
		})
	})
}

// TestWireReadsHugeLine: "debug levelmonsters" is ONE JSON line that outgrew 64 KiB on a big level (client.go MaxReplyLine,
// seed 204 Kurast Docktown); it still parses. The line is built from the recorded one (V structure) by repeating its
// presets, since the real reply is not kept (U for the size).
func TestWireReadsHugeLine(t *testing.T) {
	blocks, _ := loadWireFile(t, "reads.txt")
	b := blocks["debug-levelmonsters"]
	var lm d2dctl.LevelMonsters
	if err := json.Unmarshal([]byte(b.reply[0]), &lm); err != nil || len(lm.Presets) == 0 {
		t.Fatalf("%v presets %d", err, len(lm.Presets))
	}
	one := lm.Presets
	for len(lm.Presets) < 64 || func() bool { x, _ := json.Marshal(lm); return len(x) <= 70<<10 }() {
		lm.Presets = append(lm.Presets, one...)
	}
	line, _ := json.Marshal(lm)
	if len(line) <= 64<<10 || len(line) >= d2dctl.MaxReplyLine {
		t.Fatalf("test line is %d bytes", len(line))
	}
	big := wireBlock{name: "levelmonsters-big", tag: "U", source: "built by the test", req: b.req, reply: []string{string(line), "ok"}}
	onWire(t, big, func(c *d2dctl.Client) {
		got, err := c.LevelMonsters(wctx())
		if err != nil || len(got.Presets) != len(lm.Presets) || got.Level != 75 {
			t.Fatalf("presets %d want %d err %v", len(got.Presets), len(lm.Presets), err)
		}
	})
	// past MaxReplyLine the client gives up with ErrLineTooLong rather than truncating
	huge := big
	huge.reply = []string{strings.Repeat("x", d2dctl.MaxReplyLine+10), "ok"}
	onWire(t, huge, func(c *d2dctl.Client) {
		if _, err := c.LevelMonsters(wctx()); !errors.Is(err, d2dctl.ErrLineTooLong) {
			t.Fatalf("err %v, want ErrLineTooLong", err)
		}
	})
}
