package points

import (
	"fmt"
	"net/http"
	"strings"

	"d2lod-bot/internal/d2"
)

// The player's plan switch (card planrespecgo, user decision 2026-12-08 "free token first"): a locked hero changes plan
// by a respec the player orders. The FREE Akara respec of the difficulty is spent when it is still open, else the PAID
// gold respec (stash gold, escalating price). The two counters stay separate (D7): a free respec sets
// FreeRespecs[difficulty], a gold respec adds one to Respecs. The desk only checks and writes the intent; the town chore
// (internal/bot respec.go) runs it. Nothing here writes game memory.

// Kinds of a respec intent started by the player. "" is a respec the plan's own `respec_steps` ask for.
const (
	SpendFree = "free"
	SpendGold = "gold"
)

// SwitchHooks is what the live wiring tells the desk. A desk without it keeps the switch closed (knob respec.planSwitch 0).
type SwitchHooks struct {
	// Token reads quest word 41 of difficulty diff (0 normal, 1 nightmare, 2 hell); TokenUnknown when unreadable.
	Token func(diff int) d2.RespecToken
	// GoldReady says a gold reset (a payer and a reset that needs no token) is wired. False until the fork has such a
	// verb: `debug respec` needs the open token and consumes it, so it cannot serve a paid respec.
	GoldReady bool
	// Measured reports a measured run (D2BOT_RUN): no respec is started then.
	Measured func() bool
}

// SetSwitch turns the plan switch on with its live hooks (nil turns it off).
func (d *Desk) SetSwitch(h *SwitchHooks) { d.sw = h }

// SwitchView is the plan switch as the page reads it (BuildView.respec.switch).
type SwitchView struct {
	On    bool `json:"on"`    // knob respec.planSwitch with live hooks
	Legal bool `json:"legal"` // the button may be pressed now
	// Spend is what the switch would spend now: "free" or "gold". Sentence says it in one line, Why says what is wrong.
	Spend    string `json:"spend,omitempty"`
	Price    int    `json:"price,omitempty"`
	Sentence string `json:"sentence,omitempty"`
	Why      string `json:"why,omitempty"`
}

var respecDiffs = [...]string{"normal", "nightmare", "hell"}

func diffIndex(p *d2.Player) int { return min(max(int(p.Difficulty), 0), 2) }

// switchState decides what a plan switch would do right now, with one plain reason when it cannot (never silent).
func (d *Desk) switchState(p *d2.Player, s Settings) SwitchView {
	h := d.sw
	if h == nil || h.Token == nil {
		return SwitchView{}
	}
	v := SwitchView{On: true}
	no := func(why string) SwitchView { v.Why = why; return v }
	switch {
	case p == nil:
		return no("The hero is not in a game yet.")
	case !s.Locked || s.Build == "":
		return no("No plan is chosen yet: pick one, there is nothing to respec.")
	case !s.AutoOn():
		return no("Turn Auto-spend on first: the bot spends your points again after the respec.")
	case s.RespecIntent != nil:
		return no("A respec is already running. Wait for it to finish.")
	case h.Measured != nil && h.Measured():
		return no("A measured run is on, so no respec is started.")
	case d.c.Busy != nil && d.c.Busy():
		return no("A fight is on. Switch plan once the hero is calm in town.")
	case !p.InTown():
		return no("Switch plan in town: the respec happens there.")
	}
	switch tok := h.Token(diffIndex(p)); tok {
	case d2.TokenOpen:
		if p.Act > 2 {
			return no("Your free respec is still open. Akara is in Act I: switch plan during a visit to Act I to III.")
		}
		v.Legal, v.Spend, v.Sentence = true, SpendFree, "This spends your free respec at Akara."
		return v
	case d2.TokenUnknown:
		return no("The game does not say yet whether your free respec is still open. Try again in a moment.")
	}
	// The free respec of this difficulty is closed or used: the paid one.
	rp := RespecParams{}
	if d.c.Respec != nil {
		rp = d.c.Respec()
	}
	v.Price = RespecPrice(rp, p.Level, s.Respecs)
	switch {
	case !h.GoldReady:
		return no("Your free respec is used. The paid respec is not available yet (the game has no verb for it), so nothing was spent.")
	case p.StashGold < v.Price:
		return no(fmt.Sprintf("Your free respec is used. A paid respec costs %d gold and your stash has %d gold (%d short).", v.Price, p.StashGold, v.Price-p.StashGold))
	}
	v.Legal, v.Spend, v.Sentence = true, SpendGold, fmt.Sprintf("This costs %d gold from your stash.", v.Price)
	return v
}

// SwitchPlan is POST /api/respec {build, confirm, spend}: the player's order to change the locked plan by a respec.
// expect is what the page showed ("free" or "gold", "" = not checked): a different answer is refused with the new
// sentence, so a token spent meanwhile never turns into a gold charge the player did not read.
func (d *Desk) SwitchPlan(name string, confirm bool, expect string) Reply {
	var p *d2.Player
	if d.c.Player != nil {
		p = d.c.Player()
	}
	if p == nil {
		return refuse(http.StatusServiceUnavailable, "no_hero", "the hero is not in a game yet")
	}
	if d.sw == nil {
		return refuse(http.StatusConflict, "off", "changing plan by a respec is switched off (respec.planSwitch)")
	}
	s := d.store.Get()
	var pick *BuildInfo
	for _, b := range d.c.builds() {
		if b.Name == name {
			b := b
			pick = &b
		}
	}
	switch {
	case pick == nil:
		return refuse(http.StatusBadRequest, "unknown_build", fmt.Sprintf("no build named %q", name))
	case !strings.EqualFold(pick.Class, p.Class.String()):
		return refuse(http.StatusConflict, "other_class", fmt.Sprintf("build %q is for the %s, this hero is a %s", name, pick.Class, p.Class.String()))
	case s.Locked && s.Build == name:
		return Reply{OK: true, Already: true}
	}
	v := d.switchState(p, s)
	if !v.Legal {
		return refuse(http.StatusConflict, "not_now", v.Why)
	}
	if expect != "" && expect != v.Spend {
		r := refuse(http.StatusConflict, "changed", "The cost changed since you looked. "+v.Sentence)
		r.NeedsConfirm, r.Spend, r.Price = true, v.Spend, v.Price
		return r
	}
	if !confirm {
		r := refuse(http.StatusConflict, "confirm", v.Sentence+" Confirm to switch to "+pick.Label+".")
		r.NeedsConfirm, r.Tier, r.Spend, r.Price = true, pick.Tier, v.Spend, v.Price
		return r
	}
	in := RespecIntent{Kind: v.Spend, Order: fmt.Sprintf("plan-switch-%d", d.c.Now().UnixNano()), Price: v.Price,
		Difficulty: respecDiffs[diffIndex(p)], AtClvl: p.Level, To: name, Table: s.Build}
	if err := d.store.BeginRespec(in, d.c.Now()); err != nil {
		return refuse(http.StatusInternalServerError, "store", "could not save the order: "+err.Error())
	}
	d.logf("plan switch: respec ordered", "from", s.Build, "to", name, "spend", v.Spend, "price", v.Price, "clvl", p.Level)
	return Reply{OK: true, Tier: pick.Tier, Spend: v.Spend, Price: v.Price}
}
