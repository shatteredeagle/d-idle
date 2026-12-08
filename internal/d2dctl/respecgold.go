package d2dctl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/cheat"
)

// `debug respecgold <orderid>`: the d.idle fork's Akara reset for GOLD (fork branch didle/respec-gold-20261208, flag --respec-gold,
// not implied by --lab-verbs; needs --vault-pay too). It resets like the game's respec (both scopes) but needs and touches no free
// token (quest 41 stays as it is), and refuses unless the order id was paid by `debug paygold` in the same d2d process; one reset
// per order id. The bot pays first (Pay.PayGold, ADR 0029 path, reason "respec order <id>"), then calls this.
//
//	debug respecgold <orderid>   {"ok":true,"order":"id","difficulty":0,"token_touched":false,"before":{...},"after":{...}}   then ok
//	                             err not-paid: ...   err used: ...   err measured-run: ...   err respec gold off: ...
//
// U: the shape follows the fork unit test (tests/test_respec_gold.cpp); no live d2d ran it.

// CapRespecGold is the capability name a --respec-gold fork build lists in `caps`.
const CapRespecGold = "hero.respecgold"

// ReasonRespecGold starts the ledger reason of the payment and the reset of a paid respec; the order id follows.
const ReasonRespecGold = "player paid respec order "

// Refusal kinds of RespecGold (errors.Is).
var (
	ErrRespecGoldOff      = errors.New("d2dctl: the gold respec verb is off (d2d runs without --respec-gold)")
	ErrRespecGoldNotPaid  = errors.New("d2dctl: the order was not paid by paygold")
	ErrRespecGoldUsed     = errors.New("d2dctl: the order already reset the hero")
	ErrRespecGoldMeasured = errors.New("d2dctl: the gold respec verb is refused in a measured run")
)

// RespecGoldResult is the fork's answer.
type RespecGoldResult struct {
	Order        string       `json:"order"`
	Difficulty   int          `json:"difficulty"`
	TokenTouched bool         `json:"token_touched"`
	Before       RespecPoints `json:"before"`
	After        RespecPoints `json:"after"`
}

// GoldRespecer is the surface the bot's live adapter codes against: *RespecGoldVerb (a fork) and *RespecGoldFake (tests).
type GoldRespecer interface {
	RespecGold(ctx context.Context, order string) (RespecGoldResult, error)
}

// RespecGoldVerb is the client side of the verb; fields as RespecVerb. The ledger line is written BEFORE the call.
type RespecGoldVerb struct {
	C         *Client
	Ledger    *cheat.Ledger
	Actor     string
	Instance  string
	Character string
	Measured  func() bool
}

// RespecGold runs the reset for an order the caller has paid.
func (v *RespecGoldVerb) RespecGold(ctx context.Context, order string) (RespecGoldResult, error) {
	if v == nil || v.C == nil || v.Ledger == nil || v.Actor == "" {
		return RespecGoldResult{}, errors.New("d2dctl: RespecGoldVerb needs a client, a ledger and an actor")
	}
	if !orderIDRe.MatchString(order) {
		return RespecGoldResult{}, fmt.Errorf("d2dctl: respecgold order id %q: 1..64 of [A-Za-z0-9._:-]", order)
	}
	if measuredNow(v.Measured) {
		return RespecGoldResult{}, ErrRespecGoldMeasured
	}
	e := cheat.Entry{Time: time.Now().UTC(), Actor: v.Actor, Instance: v.Instance, Character: v.Character, Kind: KindD2DDebug,
		Params: map[string]any{"verb": "debug respecgold", "order": order}, Reason: ReasonRespecGold + order}
	if err := v.Ledger.Append(e); err != nil {
		return RespecGoldResult{}, err
	}
	r, err := v.C.Do(ctx, "debug respecgold "+order)
	var res RespecGoldResult
	if err == nil {
		res, err = parseRespecGold(r)
	} else {
		err = mapRespecGoldErr(err)
	}
	e.Time, e.Success = time.Now().UTC(), err == nil
	e.After = map[string]any{"skill_pts_after": res.After.SkillPts, "stat_pts_after": res.After.StatPts, "token_touched": res.TokenTouched}
	if err != nil {
		e.Error = err.Error()
	}
	if lerr := v.Ledger.Append(e); lerr != nil && err == nil {
		err = lerr
	}
	return res, err
}

func parseRespecGold(r *Reply) (RespecGoldResult, error) {
	for _, l := range r.Lines {
		if !strings.HasPrefix(strings.TrimSpace(l), "{") {
			continue
		}
		var out struct {
			OK bool `json:"ok"`
			RespecGoldResult
		}
		if err := json.Unmarshal([]byte(l), &out); err != nil {
			return RespecGoldResult{}, fmt.Errorf("d2dctl: respecgold reply: %w", err)
		}
		if !out.OK {
			return RespecGoldResult{}, errors.New("d2dctl: respecgold was not accepted")
		}
		return out.RespecGoldResult, nil
	}
	return RespecGoldResult{}, errors.New("d2dctl: respecgold reply holds no answer")
}

func mapRespecGoldErr(err error) error {
	var ce *CmdError
	if !errors.As(err, &ce) || errors.Is(err, ErrBusy) || errors.Is(err, ErrLineTooLong) {
		return err
	}
	msg := ce.Msg
	switch {
	case strings.HasPrefix(msg, "respec gold off") || strings.HasPrefix(msg, "lab verbs off") || strings.HasPrefix(msg, "unknown"):
		return fmt.Errorf("%w: %s", ErrRespecGoldOff, msg)
	case strings.HasPrefix(msg, "not-paid"):
		return fmt.Errorf("%w: %s", ErrRespecGoldNotPaid, msg)
	case strings.HasPrefix(msg, "used"):
		return fmt.Errorf("%w: %s", ErrRespecGoldUsed, msg)
	case strings.HasPrefix(msg, "measured-run"):
		return fmt.Errorf("%w: %s", ErrRespecGoldMeasured, msg)
	}
	return err
}

// RespecGoldFake mirrors the verb on a fake hero: it needs the order in Paid (tests add what PayFake took) and serves it once.
// Token is never read or changed.
type RespecGoldFake struct {
	mu       sync.Mutex
	FlagOff  bool
	Measured bool
	Paid     map[string]bool
	Pts      RespecPoints
	Base     RespecPoints
	Calls    []string
	used     map[string]bool
}

// RespecGold mirrors the verb: skills return their levels, attributes go back to Base.
func (f *RespecGoldFake) RespecGold(_ context.Context, order string) (RespecGoldResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, order)
	switch {
	case f.FlagOff:
		return RespecGoldResult{}, ErrRespecGoldOff
	case f.Measured:
		return RespecGoldResult{}, ErrRespecGoldMeasured
	case !f.Paid[order]:
		return RespecGoldResult{}, ErrRespecGoldNotPaid
	case f.used[order]:
		return RespecGoldResult{}, ErrRespecGoldUsed
	}
	if f.used == nil {
		f.used = map[string]bool{}
	}
	f.used[order] = true
	res := RespecGoldResult{Order: order, Before: f.Pts}
	f.Pts.SkillPts += f.Pts.SkillLevels
	f.Pts.SkillLevels = 0
	f.Pts.StatPts += (f.Pts.Str - f.Base.Str) + (f.Pts.Ene - f.Base.Ene) + (f.Pts.Dex - f.Base.Dex) + (f.Pts.Vit - f.Base.Vit)
	f.Pts.Str, f.Pts.Ene, f.Pts.Dex, f.Pts.Vit = f.Base.Str, f.Base.Ene, f.Base.Dex, f.Base.Vit
	res.After = f.Pts
	return res, nil
}
