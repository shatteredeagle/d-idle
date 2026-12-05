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

// `debug respec [skills|stats|both]`: the d.idle fork's Akara reset without the walk (fork docs/control_channel.md, flag
// --respec-verb, implied by --lab-verbs; docs/respec-driver.md here). `both` is EXACTLY the game's respec (token = quest 41
// bit 1 of the active difficulty, consumed, no gold); `skills` and `stats` are the fork's split and are NOT game behaviour.
// The token is consumed for every scope. The product's default way is the real Akara dialog; this verb is the lab and test path
// and the typed fallback when the dialog fails while the token is still open.
//
//	debug respec [scope]   {"ok":true,"scope":"stats","game_behaviour":false,"difficulty":0,"token_before":"open","token_after":"used",
//	                        "word_before":8194,"word_after":8193,"before":{...},"after":{...}}   then ok
//	                       err no-token: ...   err measured-run: ...   err respec verb off: ...   err scope: ...
//
// V live for the reply shape and both readbacks: docs/probes/respec-verb-2026-12-04.md.

// CapRespec is the capability name a --respec-verb fork build lists in `caps`.
const CapRespec = "hero.respec"

// Scopes of the verb.
const (
	RespecBoth   = "both"
	RespecSkills = "skills"
	RespecStats  = "stats"
)

// Refusal kinds of Respec (errors.Is).
var (
	ErrRespecOff      = errors.New("d2dctl: the respec verb is off (d2d runs without --respec-verb or --lab-verbs)")
	ErrRespecNoToken  = errors.New("d2dctl: no respec token in the active difficulty")
	ErrRespecMeasured = errors.New("d2dctl: the respec verb is refused in a measured run")
	ErrRespecScope    = errors.New("d2dctl: respec scope must be skills, stats or both")
)

// RespecPoints is the hero's point state in a reply (before and after).
type RespecPoints struct {
	SkillPts    int `json:"skill_pts"`
	StatPts     int `json:"stat_pts"`
	Str         int `json:"str"`
	Ene         int `json:"ene"`
	Dex         int `json:"dex"`
	Vit         int `json:"vit"`
	MaxLife     int `json:"max_life"`
	MaxMana     int `json:"max_mana"`
	MaxStamina  int `json:"max_stamina"`
	SkillLevels int `json:"skill_levels"` // the sum of every base skill level
}

// RespecResult is the fork's answer.
type RespecResult struct {
	Scope         string       `json:"scope"`
	GameBehaviour bool         `json:"game_behaviour"`
	Difficulty    int          `json:"difficulty"`
	TokenBefore   string       `json:"token_before"`
	TokenAfter    string       `json:"token_after"`
	WordBefore    int          `json:"word_before"`
	WordAfter     int          `json:"word_after"`
	Before        RespecPoints `json:"before"`
	After         RespecPoints `json:"after"`
}

// Respecer is the surface the bot's live adapter codes against: *RespecVerb (a fork) and *RespecFake (tests).
type Respecer interface {
	Respec(ctx context.Context, scope string) (RespecResult, error)
}

// RespecVerb is the client side of the verb. Client, Ledger and Actor are required; Measured reports a measured run (default:
// D2BOT_RUN is set), checked before the ledger line and before anything is sent. Every call is written to the cheat ledger BEFORE
// it is sent (AGENTS.md: every write through the logged tool), with Reason.
type RespecVerb struct {
	C         *Client
	Ledger    *cheat.Ledger
	Actor     string
	Instance  string
	Character string
	Reason    string
	Measured  func() bool
	// LastReply is the raw JSON line of the last accepted reply (recorded as a test fixture).
	LastReply string
}

// Respec runs the reset in the given scope ("" is both).
func (v *RespecVerb) Respec(ctx context.Context, scope string) (RespecResult, error) {
	if v == nil || v.C == nil || v.Ledger == nil || v.Actor == "" {
		return RespecResult{}, errors.New("d2dctl: RespecVerb needs a client, a ledger and an actor")
	}
	if scope == "" {
		scope = RespecBoth
	}
	if scope != RespecBoth && scope != RespecSkills && scope != RespecStats {
		return RespecResult{}, ErrRespecScope
	}
	if measuredNow(v.Measured) {
		return RespecResult{}, ErrRespecMeasured
	}
	reason := v.Reason
	if reason == "" {
		reason = "free Akara respec through the fork verb, scope " + scope
	}
	e := cheat.Entry{Time: time.Now().UTC(), Actor: v.Actor, Instance: v.Instance, Character: v.Character, Kind: KindD2DDebug,
		Params: map[string]any{"verb": "debug respec", "scope": scope}, Reason: reason}
	if err := v.Ledger.Append(e); err != nil { // before anything is sent
		return RespecResult{}, err
	}
	r, err := v.C.Do(ctx, "debug respec "+scope)
	var res RespecResult
	if err == nil {
		res, err = parseRespec(r)
		for _, l := range r.Lines {
			if strings.HasPrefix(strings.TrimSpace(l), "{") {
				v.LastReply = l
			}
		}
	} else {
		err = mapRespecErr(err)
	}
	e.Time, e.Success = time.Now().UTC(), err == nil
	e.After = map[string]any{"token_before": res.TokenBefore, "token_after": res.TokenAfter, "skill_pts_after": res.After.SkillPts, "stat_pts_after": res.After.StatPts}
	if err != nil {
		e.Error = err.Error()
	}
	if lerr := v.Ledger.Append(e); lerr != nil && err == nil {
		err = lerr
	}
	return res, err
}

func parseRespec(r *Reply) (RespecResult, error) {
	for _, l := range r.Lines {
		if !strings.HasPrefix(strings.TrimSpace(l), "{") {
			continue
		}
		var out struct {
			OK bool `json:"ok"`
			RespecResult
		}
		if err := json.Unmarshal([]byte(l), &out); err != nil {
			return RespecResult{}, fmt.Errorf("d2dctl: respec reply: %w", err)
		}
		if !out.OK {
			return RespecResult{}, errors.New("d2dctl: respec was not accepted")
		}
		return out.RespecResult, nil
	}
	return RespecResult{}, errors.New("d2dctl: respec reply holds no answer")
}

// mapRespecErr turns the fork's `err ...` lines into the kinds above.
func mapRespecErr(err error) error {
	var ce *CmdError
	if !errors.As(err, &ce) || errors.Is(err, ErrBusy) || errors.Is(err, ErrLineTooLong) {
		return err
	}
	msg := ce.Msg
	switch {
	case strings.HasPrefix(msg, "respec verb off") || strings.HasPrefix(msg, "lab verbs off") || strings.HasPrefix(msg, "unknown"):
		return fmt.Errorf("%w: %s", ErrRespecOff, msg)
	case strings.HasPrefix(msg, "no-token"):
		return fmt.Errorf("%w: %s", ErrRespecNoToken, msg)
	case strings.HasPrefix(msg, "measured-run"):
		return fmt.Errorf("%w: %s", ErrRespecMeasured, msg)
	case strings.HasPrefix(msg, "scope"):
		return fmt.Errorf("%w: %s", ErrRespecScope, msg)
	}
	return err
}

// RespecFake is the in-memory stand-in of a --respec-verb fork: a hero with skills, stats and a token, the same scopes and
// refusals as the verb. Tests set the fields and read them back.
type RespecFake struct {
	mu       sync.Mutex
	FlagOff  bool
	Measured bool
	Token    string // "open", "used" or "none"
	Pts      RespecPoints
	Base     RespecPoints // the class base: Str, Ene, Dex, Vit
	Calls    []string
}

// Respec mirrors the verb on the fake hero: skills return their levels to the skill points, attributes go back to Base and the
// difference to the stat points; the token is consumed for every scope.
func (f *RespecFake) Respec(_ context.Context, scope string) (RespecResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, scope)
	if scope == "" {
		scope = RespecBoth
	}
	switch {
	case f.FlagOff:
		return RespecResult{}, ErrRespecOff
	case f.Measured:
		return RespecResult{}, ErrRespecMeasured
	case scope != RespecBoth && scope != RespecSkills && scope != RespecStats:
		return RespecResult{}, ErrRespecScope
	case f.Token != "open":
		return RespecResult{}, fmt.Errorf("%w: token %s", ErrRespecNoToken, f.Token)
	}
	res := RespecResult{Scope: scope, GameBehaviour: scope == RespecBoth, TokenBefore: "open", TokenAfter: "used", WordBefore: 0x2002, WordAfter: 0x2001, Before: f.Pts}
	if scope != RespecStats {
		f.Pts.SkillPts += f.Pts.SkillLevels
		f.Pts.SkillLevels = 0
	}
	if scope != RespecSkills {
		f.Pts.StatPts += (f.Pts.Str - f.Base.Str) + (f.Pts.Ene - f.Base.Ene) + (f.Pts.Dex - f.Base.Dex) + (f.Pts.Vit - f.Base.Vit)
		f.Pts.Str, f.Pts.Ene, f.Pts.Dex, f.Pts.Vit = f.Base.Str, f.Base.Ene, f.Base.Dex, f.Base.Vit
	}
	f.Token = "used"
	res.After = f.Pts
	return res, nil
}

var (
	_ Respecer = (*RespecVerb)(nil)
	_ Respecer = (*RespecFake)(nil)
)
