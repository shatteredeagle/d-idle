package d2dctl_test

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dctl/fake"
)

// plain is the bare "ok" reply of a verb that answers nothing: the input table builds one per request.
func plain(req string) wireBlock {
	return wireBlock{name: "plain", tag: "S", source: "a bare ok", req: req, reply: []string{"ok"}}
}

// steps resolves a replay script: a name of input.txt, or "> <request>" for a plain ok.
func steps(t *testing.T, blocks map[string]wireBlock, names ...string) []wireBlock {
	t.Helper()
	var out []wireBlock
	for _, n := range names {
		if req, ok := strings.CutPrefix(n, "> "); ok {
			out = append(out, plain(req))
			continue
		}
		b, ok := blocks[n]
		if !ok {
			t.Fatalf("block %s missing", n)
		}
		out = append(out, b)
	}
	return out
}

// noPause makes the composite methods' waits instant for the test; the pause lengths are not part of the wire.
func noPause(t *testing.T) {
	t.Helper()
	old := d2dctl.Pause
	d2dctl.Pause = func(ctx context.Context, d time.Duration) error { return ctx.Err() }
	t.Cleanup(func() { d2dctl.Pause = old })
}

func TestWireInputFileShape(t *testing.T) {
	blocks, order := loadWireFile(t, "input.txt")
	wireStatus(t, "input.txt", blocks, order)
	for _, n := range []string{"buy-ok", "sell-ok", "waypoint-ok", "portal-list", "pickup-ok", "item-equip", "item-move", "gold-deposit",
		"imbue-spent", "reward-state", "quest-talk", "quest-status", "labels-on", "save", "quit"} {
		if _, ok := blocks[n]; !ok {
			t.Errorf("block %s missing", n)
		}
	}
}

// TestWireInputRequests pins the request text of every plain method of verb-map families 8, 9, 10 and 19: the call, the
// line the client writes, nothing else. The reply is a bare ok. A method that sends a priming click first is in
// TestWireInputPriming.
func TestWireInputRequests(t *testing.T) {
	mon := d2dctl.Monster{CellX: 12.1, CellY: 28.7, Unit: 2}
	cases := []struct {
		name string
		req  string
		call func(c *d2dctl.Client) error
	}{
		// family 8, raw input
		{"Click", "click 10 20", func(c *d2dctl.Client) error { return c.Click(wctx(), 10, 20) }},
		{"RClick", "rclick 3 4", func(c *d2dctl.Client) error { return c.RClick(wctx(), 3, 4) }},
		{"Hover", "move 5 6", func(c *d2dctl.Client) error { return c.Hover(wctx(), 5, 6) }},
		{"Key", "key Escape", func(c *d2dctl.Client) error { return c.Key(wctx(), "Escape") }},
		{"Text", "text 5000", func(c *d2dctl.Client) error { return c.Text(wctx(), "5000") }},
		{"Wheel", "wheel -3", func(c *d2dctl.Client) error { return c.Wheel(wctx(), -3) }},
		{"Kick", "click 400 300", func(c *d2dctl.Client) error { return c.Kick(wctx()) }},
		{"KickAt", "click 1 2", func(c *d2dctl.Client) error { return c.KickAt(wctx(), 1, 2) }},
		// family 9, command verbs
		{"CmdMove", "cmd move 12.5 7", func(c *d2dctl.Client) error { return c.CmdMove(wctx(), 12.5, 7) }},
		{"CmdInteract", "cmd interact 9", func(c *d2dctl.Client) error { return c.CmdInteract(wctx(), 9) }},
		{"TakePortal", "cmd interact -2001", func(c *d2dctl.Client) error { return c.TakePortal(wctx(), 1) }},
		{"CorpseInteract", "cmd interact -3002", func(c *d2dctl.Client) error { return c.CorpseInteract(wctx(), 2) }},
		{"CmdHand", "cmd hand 25", func(c *d2dctl.Client) error { return c.CmdHand(wctx(), 25) }},
		{"CmdPlace", "cmd place 104 25", func(c *d2dctl.Client) error { return c.CmdPlace(wctx(), 104, 25) }},
		{"CmdSkill at a cell", "cmd skill 36 10.5 8", func(c *d2dctl.Client) error { return c.CmdSkill(wctx(), 36, 10.5, 8, d2dctl.SkillOpts{}) }},
		{"CmdSkill at a unit", "cmd skill 36 10.5 8 7", func(c *d2dctl.Client) error {
			return c.CmdSkill(wctx(), 36, 10.5, 8, d2dctl.SkillOpts{Unit: 7})
		}},
		{"CmdSkill left", "cmd skill 36 10.5 8 -1 1", func(c *d2dctl.Client) error {
			return c.CmdSkill(wctx(), 36, 10.5, 8, d2dctl.SkillOpts{Left: true})
		}},
		{"CmdSkill unit left", "cmd skill 36 10.5 8 7 1", func(c *d2dctl.Client) error {
			return c.CmdSkill(wctx(), 36, 10.5, 8, d2dctl.SkillOpts{Unit: 7, Left: true})
		}},
		{"CmdSkill charged item", "cmd skill 36 10.5 8 -1 0 55", func(c *d2dctl.Client) error {
			return c.CmdSkill(wctx(), 36, 10.5, 8, d2dctl.SkillOpts{Item: 55})
		}},
		{"CmdPickup", "cmd pickup 81", func(c *d2dctl.Client) error { return c.CmdPickup(wctx(), 81) }},
		{"CmdResurrect", "cmd resurrect", func(c *d2dctl.Client) error { return c.CmdResurrect(wctx()) }},
		{"CmdStat", "cmd stat 3 1", func(c *d2dctl.Client) error { return c.CmdStat(wctx(), 3, 1) }},
		{"CmdSkillPt", "cmd skillpt 2", func(c *d2dctl.Client) error { return c.CmdSkillPt(wctx(), 2) }},
		{"CmdSelect left", "cmd select 36 1", func(c *d2dctl.Client) error { return c.CmdSelect(wctx(), 36, true) }},
		{"CmdSelect right", "cmd select 59 0", func(c *d2dctl.Client) error { return c.CmdSelect(wctx(), 59, false) }},
		{"CmdBelt", "cmd belt 1", func(c *d2dctl.Client) error { return c.CmdBelt(wctx(), 1, false) }},
		{"CmdBelt merc", "cmd belt 1 merc", func(c *d2dctl.Client) error { return c.CmdBelt(wctx(), 1, true) }},
		{"BeltPut", "cmd belt put 5 2", func(c *d2dctl.Client) error { return c.BeltPut(wctx(), 5, 2) }},
		{"Drink", "cmd belt 2", func(c *d2dctl.Client) error { return c.Drink(wctx(), 2) }},
		{"CastUnit", "cmd skill 36 12.1 28.7 2", func(c *d2dctl.Client) error { return c.CastUnit(wctx(), 36, mon) }},
		{"CastCell", "cmd skill 36 3 4", func(c *d2dctl.Client) error { return c.CastCell(wctx(), 36, 3, 4) }},
		{"Melee", "cmd skill 0 12.1 28.7 2 1", func(c *d2dctl.Client) error { return c.Melee(wctx(), mon) }},
		{"SetSkill right", "debug skill right 59", func(c *d2dctl.Client) error { return c.SetSkill(wctx(), 59, false) }},
		{"SetSkill left", "debug skill left 36", func(c *d2dctl.Client) error { return c.SetSkill(wctx(), 36, true) }},
		{"CmdUse", "cmd use 7", func(c *d2dctl.Client) error { return c.CmdUse(wctx(), 7) }},
		{"CmdRepair all", "cmd repair -1", func(c *d2dctl.Client) error { return c.CmdRepair(wctx(), -1) }},
		{"CmdRepair one", "cmd repair 12", func(c *d2dctl.Client) error { return c.CmdRepair(wctx(), 12) }},
		{"MenuChoose", "menu choose talk", func(c *d2dctl.Client) error { return c.MenuChoose(wctx(), " talk ") }},
		// sent by internal/d2dinput through Do (casthold.go), pinned here so its text cannot drift unseen
		{"cmd skillhold", "cmd skillhold 36 12.5 8 -1 25 1", func(c *d2dctl.Client) error {
			_, err := c.Do(wctx(), "cmd skillhold 36 12.5 8 -1 25 1")
			return err
		}},
		// family 19
		{"Save", "save", func(c *d2dctl.Client) error { return c.Save(wctx()) }},
		{"Quit", "quit", func(c *d2dctl.Client) error { return c.Quit(wctx()) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			onWire(t, plain(tc.req), func(c *d2dctl.Client) {
				if err := tc.call(c); err != nil {
					t.Fatal(err)
				}
			})
		})
	}
	t.Run("a bad argument sends nothing", func(t *testing.T) {
		// the guards that refuse before the wire: these keep a malformed line from reaching the game
		path, cleanup, err := fake.TempSocket()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(cleanup)
		ln, err := net.Listen("unix", path)
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		c := d2dctl.New(path, d2dctl.Options{Timeout: time.Second})
		if c.Drink(wctx(), 4) == nil || c.MenuChoose(wctx(), "  ") == nil || c.MenuChoose(wctx(), "a\nb") == nil ||
			c.CastUnit(wctx(), 36, d2dctl.Monster{Name: "x"}) == nil {
			t.Error("a guard did not refuse")
		}
		if _, err := c.Labels(wctx(), "sideways"); err == nil {
			t.Error("labels mode not refused")
		}
		if _, err := c.ItemMercUnequip(wctx(), "feet"); err == nil {
			t.Error("merc slot not refused")
		}
		if _, err := c.ItemService(wctx(), "bless", 1); err == nil {
			t.Error("item service not refused")
		}
		ln.(*net.UnixListener).SetDeadline(time.Now().Add(100 * time.Millisecond))
		if conn, err := ln.Accept(); err == nil {
			conn.Close()
			t.Fatal("a guard let a request reach the socket")
		}
	})
}

// TestWireInputPriming pins the priming click rule as a sequence: after a warp-like verb (goto, warp, enter, difficulty)
// the next cmd move or cmd interact is preceded by ONE "click 400 300"; later ones are not; a manual Kick clears it;
// Options.NoAutoKick turns it off. quest talk, portal and the portal helpers go through the same rule.
func TestWireInputPriming(t *testing.T) {
	blocks, _ := loadWireFile(t, "input.txt")
	run := func(t *testing.T, opts d2dctl.Options, seq []wireBlock, call func(c *d2dctl.Client)) {
		t.Helper()
		opts.Timeout = 3 * time.Second
		srv := serveReplay(t, seq...)
		c := d2dctl.New(srv.path, opts)
		call(c)
		got := srv.requests(t, c)
		var want []string
		for _, b := range seq {
			want = append(want, b.req)
		}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("requests %q, want %q", got, want)
		}
	}
	mustOK := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Run("goto then two moves", func(t *testing.T) {
		run(t, d2dctl.Options{}, steps(t, blocks, "> debug goto 4", "> click 400 300", "> cmd move 1 2", "> cmd move 3 4"), func(c *d2dctl.Client) {
			mustOK(t, c.Goto(wctx(), 4))
			if !c.NeedsKick() {
				t.Error("a goto must mark a kick as needed")
			}
			mustOK(t, c.CmdMove(wctx(), 1, 2))
			mustOK(t, c.CmdMove(wctx(), 3, 4))
			if c.NeedsKick() {
				t.Error("the kick must be spent")
			}
		})
	})
	t.Run("a fresh client sends none", func(t *testing.T) {
		run(t, d2dctl.Options{}, steps(t, blocks, "> cmd interact 9"), func(c *d2dctl.Client) { mustOK(t, c.CmdInteract(wctx(), 9)) })
	})
	t.Run("warp, enter and difficulty each re-arm it", func(t *testing.T) {
		run(t, d2dctl.Options{}, steps(t, blocks,
			"> debug warp 24 61", "> click 400 300", "> cmd interact 5",
			"> debug enter 0", "> click 400 300", "> cmd move 9 9",
			"> debug difficulty 1", "> click 400 300", "> cmd interact 6"), func(c *d2dctl.Client) {
			mustOK(t, c.Warp(wctx(), 24, 61))
			mustOK(t, c.CmdInteract(wctx(), 5))
			mustOK(t, c.Enter(wctx(), 0))
			mustOK(t, c.CmdMove(wctx(), 9, 9))
			mustOK(t, c.Difficulty(wctx(), 1))
			mustOK(t, c.CmdInteract(wctx(), 6))
		})
	})
	t.Run("a manual Kick spends it", func(t *testing.T) {
		run(t, d2dctl.Options{}, steps(t, blocks, "> debug goto 4", "> click 400 300", "> cmd move 1 2"), func(c *d2dctl.Client) {
			mustOK(t, c.Goto(wctx(), 4))
			mustOK(t, c.Kick(wctx()))
			mustOK(t, c.CmdMove(wctx(), 1, 2))
		})
	})
	t.Run("a failed goto arms nothing", func(t *testing.T) {
		bad := wireBlock{name: "bad", req: "debug goto 99", reply: []string{"err no such level"}}
		run(t, d2dctl.Options{}, []wireBlock{bad, plain("cmd move 1 2")}, func(c *d2dctl.Client) {
			if c.Goto(wctx(), 99) == nil {
				t.Fatal("the refusal was lost")
			}
			mustOK(t, c.CmdMove(wctx(), 1, 2))
		})
	})
	t.Run("NoAutoKick", func(t *testing.T) {
		run(t, d2dctl.Options{NoAutoKick: true}, steps(t, blocks, "> debug goto 4", "> cmd move 1 2"), func(c *d2dctl.Client) {
			mustOK(t, c.Goto(wctx(), 4))
			mustOK(t, c.CmdMove(wctx(), 1, 2))
		})
	})
	t.Run("quest talk and the portal verb prime too", func(t *testing.T) {
		run(t, d2dctl.Options{}, steps(t, blocks, "> debug goto 1", "> click 400 300", "quest-talk",
			"> debug goto 1", "> click 400 300", "portal-take", "> debug goto 1", "> click 400 300", "> cmd interact -2000"), func(c *d2dctl.Client) {
			mustOK(t, c.Goto(wctx(), 1))
			if _, err := c.QuestTalk(wctx(), 7); err != nil {
				t.Fatal(err)
			}
			mustOK(t, c.Goto(wctx(), 1))
			if _, err := c.VerbPortal(wctx(), 0); err != nil {
				t.Fatal(err)
			}
			mustOK(t, c.Goto(wctx(), 1))
			mustOK(t, c.TakePortal(wctx(), 0))
		})
	})
}

// TestWireInputWorldReplies parses the data and refusal replies of buy, sell, waypoint, portal and pickup.
func TestWireInputWorldReplies(t *testing.T) {
	blocks, _ := loadWireFile(t, "input.txt")
	refused := func(t *testing.T, err error, code string) {
		t.Helper()
		if r, ok := d2dctl.IsVerbRefusal(err); !ok || r.Code != code || !r.RuleRefusal() {
			t.Fatalf("err %v, want a %s refusal", err, code)
		}
	}
	plainErr := func(t *testing.T, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("no error")
		}
		if _, ok := d2dctl.IsVerbRefusal(err); ok {
			t.Fatalf("%v: unknown verb and joined game are not rule refusals (the caller falls back to the pointer)", err)
		}
	}
	on := func(name string, f func(c *d2dctl.Client)) {
		t.Run(name, func(t *testing.T) { onWire(t, blocks[name], f) })
	}
	on("buy-ok", func(c *d2dctl.Client) {
		r, err := c.VerbBuy(wctx(), 3, 1, false)
		if err != nil || r.Code != "hp1" || r.Price != 30 || r.GoldAfter != 970 || r.Tab != 1 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("buy-fill", func(c *d2dctl.Client) {
		if r, err := c.VerbBuy(wctx(), 3, 1, true); err != nil || r.Price != 300 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("buy-stock", func(c *d2dctl.Client) { _, err := c.VerbBuy(wctx(), 9, 0, false); refused(t, err, d2dctl.VerbErrStock) })
	on("buy-gold", func(c *d2dctl.Client) { _, err := c.VerbBuy(wctx(), 2, 0, false); refused(t, err, d2dctl.VerbErrGold) })
	on("sell-ok", func(c *d2dctl.Client) {
		if r, err := c.VerbSell(wctx(), 7); err != nil || r.Code != "hax" || r.Price != 24 || r.ID != 7 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("sell-closed", func(c *d2dctl.Client) { _, err := c.VerbSell(wctx(), 8); refused(t, err, d2dctl.VerbErrClosed) })
	on("sell-joined", func(c *d2dctl.Client) { _, err := c.VerbSell(wctx(), 15); plainErr(t, err) })
	on("waypoint-ok", func(c *d2dctl.Client) {
		if r, err := c.VerbWaypoint(wctx(), 3, -1); err != nil || r.Object != 5 || r.Level != 3 || r.From != 1 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("waypoint-object", func(c *d2dctl.Client) {
		if r, err := c.VerbWaypoint(wctx(), 5, 6); err != nil || r.Object != 6 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("waypoint-inactive", func(c *d2dctl.Client) {
		_, err := c.VerbWaypoint(wctx(), 4, -1)
		refused(t, err, d2dctl.VerbErrInactive)
	})
	on("portal-list", func(c *d2dctl.Client) {
		l, err := c.VerbPortals(wctx())
		if err != nil || len(l) != 1 || l[0].Level != 2 || l[0].X != 10.5 || !l[0].Here {
			t.Fatalf("%+v %v", l, err)
		}
	})
	on("portal-take", func(c *d2dctl.Client) {
		if r, err := c.VerbPortal(wctx(), 0); err != nil || r.Which != 0 || r.Dist != 6.5 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("portal-none", func(c *d2dctl.Client) { _, err := c.VerbPortal(wctx(), 3); refused(t, err, d2dctl.VerbErrNone) })
	on("pickup-ok", func(c *d2dctl.Client) {
		if r, err := c.VerbPickup(wctx(), 12, 0); err != nil || r.Code != "gld" || r.Dist != 4.2 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("pickup-far", func(c *d2dctl.Client) { _, err := c.VerbPickup(wctx(), 13, 2); refused(t, err, d2dctl.VerbErrFar) })
	on("pickup-unknown", func(c *d2dctl.Client) { _, err := c.VerbPickup(wctx(), 14, 0); plainErr(t, err) })
}

// TestWireInputItemReplies parses the item, gold, merc, service and quest verbs' replies and refusal classes.
func TestWireInputItemReplies(t *testing.T) {
	blocks, _ := loadWireFile(t, "input.txt")
	on := func(name string, f func(c *d2dctl.Client)) {
		t.Run(name, func(t *testing.T) { onWire(t, blocks[name], f) })
	}
	itemRefused := func(t *testing.T, err error, code string) {
		t.Helper()
		var ir *d2dctl.ItemRefused
		if !errors.As(err, &ir) || ir.Code != code || !ir.RuleRefusal() {
			t.Fatalf("err %v, want an item refusal %s", err, code)
		}
	}
	on("item-equip", func(c *d2dctl.Client) {
		r, err := c.ItemEquip(wctx(), 5, 4)
		if err != nil || r.Noop || r.Slot != 4 || r.Displaced != 9 || r.AtCol != 3 || r.AtRow != 2 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("item-equip-noop", func(c *d2dctl.Client) {
		if r, err := c.ItemEquip(wctx(), 6, 0); err != nil || !r.Noop || r.Slot != 1 || r.Displaced != -1 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("item-equip-twohand", func(c *d2dctl.Client) {
		_, err := c.ItemEquip(wctx(), 7, 4)
		itemRefused(t, err, d2dctl.ItemErrTwoHand)
	})
	on("item-equip-laboff", func(c *d2dctl.Client) {
		_, err := c.ItemEquip(wctx(), 8, 4)
		var ce *d2dctl.CmdError
		var ir *d2dctl.ItemRefused
		if !errors.As(err, &ce) || errors.As(err, &ir) {
			t.Fatalf("a lab-verbs-off answer is a plain error (the caller falls back), got %v", err)
		}
	})
	on("item-unequip", func(c *d2dctl.Client) {
		if r, err := c.ItemUnequip(wctx(), 10); err != nil || r.Slot != 4 || r.AtCol != 0 || r.AtRow != 1 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("item-move", func(c *d2dctl.Client) {
		if r, err := c.ItemMove(wctx(), 5, "stash", -1, -1); err != nil || r.AtCol != 2 || r.AtRow != 3 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("item-move-far", func(c *d2dctl.Client) {
		_, err := c.ItemMove(wctx(), 6, "stash", 0, 0)
		itemRefused(t, err, d2dctl.ItemErrFar)
	})
	on("item-identify", func(c *d2dctl.Client) {
		if r, err := c.ItemIdentify(wctx(), 7, 0); err != nil || r.Displaced != 9 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("item-identify-tool", func(c *d2dctl.Client) {
		if r, err := c.ItemIdentify(wctx(), 8, 9); err != nil || !r.Noop {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("item-drop", func(c *d2dctl.Client) {
		if r, err := c.ItemDrop(wctx(), 4); err != nil || r.Noop {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("gold-deposit", func(c *d2dctl.Client) {
		bank, carried, err := c.GoldStash(wctx(), 600, true)
		if err != nil || bank != 600 || carried != 400 {
			t.Fatalf("%d %d %v", bank, carried, err)
		}
	})
	on("gold-withdraw-limit", func(c *d2dctl.Client) {
		_, _, err := c.GoldStash(wctx(), 5, false)
		itemRefused(t, err, d2dctl.ItemErrLimit)
	})
	on("merc-equip", func(c *d2dctl.Client) {
		if r, err := c.ItemMercEquip(wctx(), 5); err != nil || r.Slot != 1 || r.Displaced != -1 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("merc-equip-noop", func(c *d2dctl.Client) {
		if r, err := c.ItemMercEquip(wctx(), 6); err != nil || !r.Noop {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("merc-equip-type", func(c *d2dctl.Client) {
		_, err := c.ItemMercEquip(wctx(), 7)
		itemRefused(t, err, d2dctl.ItemErrMercType)
	})
	on("merc-equip-dead", func(c *d2dctl.Client) { _, err := c.ItemMercEquip(wctx(), 9); itemRefused(t, err, d2dctl.ItemErrDead) })
	on("merc-unequip", func(c *d2dctl.Client) {
		if r, err := c.ItemMercUnequip(wctx(), "head"); err != nil || r.AtCol != 2 || r.AtRow != 0 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("merc-unequip-nospace", func(c *d2dctl.Client) {
		_, err := c.ItemMercUnequip(wctx(), "torso")
		itemRefused(t, err, d2dctl.ItemErrNoSpace)
	})
	for name, svc := range map[string]string{"imbue-spent": d2dctl.ServiceImbue, "socket-spent": d2dctl.ServiceSocket, "personalize-spent": d2dctl.ServicePersonalize} {
		item := map[string]uint32{"imbue-spent": 5, "socket-spent": 6, "personalize-spent": 4}[name]
		on(name, func(c *d2dctl.Client) {
			r, err := c.ItemService(wctx(), svc, item)
			if err != nil || r.Result != d2dctl.ItemSpent || r.Item != int(item) || r.Verb != "item."+svc || r.Code == "" {
				t.Fatalf("%+v %v", r, err)
			}
		})
	}
	for name, tc := range map[string]struct {
		svc  string
		item uint32
		code string
	}{
		"imbue-no-item":      {d2dctl.ServiceImbue, 7, d2dctl.ItemNoSuchItem},
		"imbue-range":        {d2dctl.ServiceImbue, 8, d2dctl.ItemNotInRange},
		"imbue-reward":       {d2dctl.ServiceImbue, 9, d2dctl.ItemRewardUnavailable},
		"imbue-eligible":     {d2dctl.ServiceImbue, 10, d2dctl.ItemNotEligible},
		"personalize-cursor": {d2dctl.ServicePersonalize, 11, d2dctl.ItemCursorBusy},
	} {
		on(name, func(c *d2dctl.Client) {
			_, err := c.ItemService(wctx(), tc.svc, tc.item)
			if !d2dctl.IsItemServiceRefusal(err, tc.code) {
				t.Fatalf("err %v, want the %s refusal", err, tc.code)
			}
		})
	}
	on("imbue-joined", func(c *d2dctl.Client) {
		_, err := c.ItemService(wctx(), d2dctl.ServiceImbue, 12)
		if err == nil || d2dctl.IsItemServiceRefusal(err) {
			t.Fatalf("a joined game is a plain error, got %v", err)
		}
	})
	on("reward-state", func(c *d2dctl.Client) {
		s, err := c.ItemRewardState(wctx())
		if err != nil || !s.Of(d2dctl.ServiceImbue).Pending || !s.Of(d2dctl.ServiceSocket).Granted || s.Of(d2dctl.ServicePersonalize).Quest != 38 {
			t.Fatalf("%+v %v", s, err)
		}
	})
	on("reward-state-old", func(c *d2dctl.Client) {
		if _, err := c.ItemRewardState(wctx()); err == nil || d2dctl.IsItemServiceRefusal(err) {
			t.Fatalf("an older build is a plain error, got %v", err)
		}
	})
	on("quest-talk", func(c *d2dctl.Client) {
		if r, err := c.QuestTalk(wctx(), 7); err != nil || r.NPC != 7 || r.HcIdx != 148 || r.Name != "Akara" || r.Dist != 12.5 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("quest-talk-npc", func(c *d2dctl.Client) {
		if _, err := c.QuestTalk(wctx(), 99); !d2dctl.IsQuestRefusal(err, d2dctl.VerbErrNPC) {
			t.Fatalf("%v", err)
		}
	})
	on("quest-talk-busy", func(c *d2dctl.Client) {
		if _, err := c.QuestTalk(wctx(), 8); !d2dctl.IsQuestRefusal(err, d2dctl.VerbErrBusy) {
			t.Fatalf("%v", err)
		}
	})
	on("quest-status", func(c *d2dctl.Client) {
		s, err := c.QuestStatus(wctx())
		if err != nil || s.Talk != 7 || s.Phase != "menu" || len(s.Lines) != 2 || !s.Greeted() || len(s.Topics()) != 1 || s.Topics()[0].String != 3010 {
			t.Fatalf("%+v %v", s, err)
		}
	})
	on("quest-hear", func(c *d2dctl.Client) {
		if r, err := c.QuestHear(wctx(), 3010); err != nil || r.NPC != 7 || r.Title != 3011 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("quest-hear-greet", func(c *d2dctl.Client) {
		if _, err := c.QuestHear(wctx(), 3001); !d2dctl.IsQuestRefusal(err, d2dctl.VerbErrGreet) {
			t.Fatalf("%v", err)
		}
	})
	on("quest-close", func(c *d2dctl.Client) {
		if n, err := c.QuestClose(wctx()); err != nil || n != 7 {
			t.Fatalf("%d %v", n, err)
		}
	})
	on("quest-service", func(c *d2dctl.Client) {
		if r, err := c.QuestService(wctx(), 5); err != nil || r.Code != "hax" || r.Item != 5 {
			t.Fatalf("%+v %v", r, err)
		}
	})
	on("quest-service-refused", func(c *d2dctl.Client) {
		if _, err := c.QuestService(wctx(), 6); !d2dctl.IsQuestRefusal(err, "refused") {
			t.Fatalf("%v", err)
		}
	})
	on("quest-text", func(c *d2dctl.Client) {
		m, err := c.QuestText(wctx(), 3001, 3011)
		if err != nil || m[3001] != "x\ny" || len(m) != 2 {
			t.Fatalf("%v %v", m, err)
		}
	})
	on("quest-unknown", func(c *d2dctl.Client) {
		if _, err := c.QuestStatus(wctx()); err == nil || d2dctl.IsQuestRefusal(err) {
			t.Fatalf("an unknown verb is a plain error, got %v", err)
		}
	})
	for _, m := range []string{"on", "off", "toggle", "status"} {
		want := m == "on" || m == "toggle"
		on("labels-"+m, func(c *d2dctl.Client) {
			if got, err := c.Labels(wctx(), m); err != nil || got != want {
				t.Fatalf("%s: %v %v", m, got, err)
			}
		})
	}
	on("labels-laboff", func(c *d2dctl.Client) {
		var ce *d2dctl.CmdError
		if _, err := c.Labels(wctx(), "on"); !errors.As(err, &ce) {
			t.Fatalf("%v", err)
		}
	})
}

// TestWireInputComposites pins the request sequence of the methods that combine several verbs (hover then click, a panel
// walk, a stash gold move): the order is part of the wire, since a click without a hover first is ignored by the game.
func TestWireInputComposites(t *testing.T) {
	noPause(t)
	blocks, _ := loadWireFile(t, "input.txt")
	t.Run("HoverClick", func(t *testing.T) {
		onWireSeq(t, steps(t, blocks, "> move 97 125", "> move 100 125", "> click 100 125", "> move 97 125", "> move 100 125", "> rclick 100 125"), func(c *d2dctl.Client) {
			if err := c.HoverClick(wctx(), 100, 125, false); err != nil {
				t.Fatal(err)
			}
			if err := c.HoverClick(wctx(), 100, 125, true); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("UseItem", func(t *testing.T) {
		onWireSeq(t, steps(t, blocks, "itemat-ok", "> move 430 329", "> move 433 329", "> rclick 433 329"), func(c *d2dctl.Client) {
			if err := c.UseItem(wctx(), 6); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("SelectTab clicks only when the tab is not showing", func(t *testing.T) {
		onWireSeq(t, steps(t, blocks, "state-gold-1000-tab3"), func(c *d2dctl.Client) {
			if err := c.SelectTab(wctx(), 2); err != nil {
				t.Fatal(err)
			}
		})
		onWireSeq(t, steps(t, blocks, "state-gold-1000-tab1", "> move 277 75", "> move 280 75", "> click 280 75"), func(c *d2dctl.Client) {
			if err := c.SelectTab(wctx(), 2); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("BuyItem", func(t *testing.T) {
		item := d2dctl.VendorItem{Tab: 2, X: 0, Y: 3, W: 1, H: 2, Code: "tbk"}
		onWireSeq(t, steps(t, blocks, "state-gold-1000-tab1", "state-gold-1000-tab3", "> move 108 241", "> move 111 241", "> rclick 111 241",
			"state-gold-750-tab3"), func(c *d2dctl.Client) {
			paid, err := c.BuyItem(wctx(), item)
			if err != nil || paid != 250 {
				t.Fatalf("paid %d %v", paid, err)
			}
		})
		onWireSeq(t, steps(t, blocks, "state-gold-1000-tab3", "state-gold-1000-tab3", "> move 108 241", "> move 111 241", "> rclick 111 241",
			"state-gold-1000-tab3-same"), func(c *d2dctl.Client) {
			if _, err := c.BuyItem(wctx(), item); err == nil {
				t.Fatal("a buy that left the gold alone must fail")
			}
		})
	})
	t.Run("SellItem", func(t *testing.T) {
		onWireSeq(t, steps(t, blocks, "state-gold-750-tab3", "itemat-ok", "> move 430 329", "> move 433 329", "> click 433 329",
			"> move 210 299", "> move 213 299", "> click 213 299", "state-gold-1000-tab3"), func(c *d2dctl.Client) {
			gained, err := c.SellItem(wctx(), 6)
			if err != nil || gained != 250 {
				t.Fatalf("gained %d %v", gained, err)
			}
		})
	})
	t.Run("MoveGold deposit", func(t *testing.T) {
		onWireSeq(t, steps(t, blocks, "dump-player-gold-20000", "> move 490 461", "> move 493 461", "> click 493 461", "> text 5000", "> key Return",
			"dump-player-gold-15000"), func(c *d2dctl.Client) {
			if err := c.MoveGold(wctx(), 5000, true); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("RepairAll", func(t *testing.T) {
		onWireSeq(t, steps(t, blocks, "dump-items-dur-10-20", "> move 365 461", "> move 368 461", "> click 368 461", "dump-items-dur-20-20"), func(c *d2dctl.Client) {
			if err := c.RepairAll(wctx()); err != nil {
				t.Fatal(err)
			}
		})
		onWireSeq(t, steps(t, blocks, "dump-items-dur-20-20"), func(c *d2dctl.Client) {
			if err := c.RepairAll(wctx()); err != nil {
				t.Fatalf("nothing to repair is a success: %v", err)
			}
		})
	})
	t.Run("CastTP", func(t *testing.T) {
		onWireSeq(t, steps(t, blocks, "portals-none", "> key i", "itemat-ok", "> move 430 329", "> move 433 329", "> rclick 433 329", "> key i", "portals-one"), func(c *d2dctl.Client) {
			if err := c.CastTP(wctx(), 6); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("ChooseWaypoint", func(t *testing.T) {
		onWireSeq(t, steps(t, blocks, "level-4", "> move 207 208", "> move 210 208", "> click 210 208", "level-1"), func(c *d2dctl.Client) {
			if err := c.ChooseWaypoint(wctx(), 2); err != nil {
				t.Fatal(err)
			}
		})
	})
}
