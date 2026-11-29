package d2dctl

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// The UI cube's read-only fork verb (docs/design/loot-vault-player-agency-2026-11-28.md section 8.2, card forkcube; fork
// branch forkcube on the private remote, file apps/d2d/devctl/cube_verbs.hpp). Wire:
//
//	cube make owned=<0|1> [clvl=N] [diff=N] <hex> [<hex> ...]
//	  cube row=<n> det=1 n=<outputs> consumed=<0,1,..>     then one vault line per output (#0, #1, ...), then ok
//	  cube row=<n> det=0 why=random|portal consumed=..      a random-roll (or portal) row: no item
//	  err norecipe nothing happens | err nocube .. | err nogame .. | err parse .. | err version .. | err usage ..
//
// V (fork tests on the worker host, 2026-11-29): tests/test_cube_make (synthetic rows) and tests/cubemake_d2d.py (headless d2d
// on the game's own cubemain, no save): chipped to flawed to normal to flawless ruby, chipped sapphire, amethyst and skull,
// r01 and r05 answer det=1 and their one output; a random row answers det=0 and no item; owned=0 and a missing owned= are
// refused; the inputs and the hero's state are unchanged. U: the output bytes are not yet compared with an in-game
// transmute, and the verb is on fork branch forkcube (from itemgen-fix3), not yet in the lab binary the bot runs, whose
// `caps` will list cube.make once it carries the verb (until then an older build answers ErrVaultUnsupported).
//
// The fork does not check that the hero holds a Horadric Cube (d2d transmutes without one, a leniency kept as it is), so
// the caller states it: CubeMake refuses locally when CubeOwned is false and never asks the fork.

// CapCubeMake is the capability a fork build with the verb lists in `caps`.
const CapCubeMake = "cube.make"

// Refusal codes of `cube make` (besides the vault ones: nogame, parse, version, usage).
const (
	CubeErrNoCube   = "nocube"   // owned=0: the hero owns no Horadric Cube
	CubeErrNoRecipe = "norecipe" // no row takes these items ("Nothing happens")
)

// CubeCannotYet is what the panel says for a row the fork answers as not deterministic (user decision 2026-11-28).
const CubeCannotYet = "The cube cannot do this one yet"

// MaxCubeInputs is the most items the request takes (the classic Cube grid is 3 x 4).
const MaxCubeInputs = 12

var (
	ErrCubeNotOwned = errors.New("d2dctl: the hero owns no Horadric Cube")
	ErrCubeNoRecipe = errors.New("d2dctl: no cube recipe takes these items")
)

// CubeRequest is one Combine: the inputs' record bytes (norm or raw hex) and the hero's cube-owned flag. CLvl > 0
// overrides the hero's level; Diff is sent when above 0 or together with CLvl (0 is then Normal), and -1 never sends it.
// Outside a game the fork needs both.
type CubeRequest struct {
	Inputs    []string
	CubeOwned bool
	CLvl      int
	Diff      int
}

// CubeResult is the fork's answer for a row it found. Out is set only when Deterministic; Consumed are the input indexes
// the transmute takes (every item in the cube).
type CubeResult struct {
	Row           int
	Deterministic bool
	Why           string // when not deterministic: "random" or "portal"
	Out           []VaultRecord
	Consumed      []int
}

// CannotYet reports a row the panel refuses with CubeCannotYet (a random roll or a portal).
func (r CubeResult) CannotYet() bool { return !r.Deterministic }

// CubeMaker is the read-only cube verb; *Client and *VaultFake implement it.
type CubeMaker interface {
	CubeMake(ctx context.Context, req CubeRequest) (CubeResult, error)
}

var (
	_ CubeMaker = (*Client)(nil)
	_ CubeMaker = (*VaultFake)(nil)
)

// CubeLine checks the request and builds the verb line. A false CubeOwned answers ErrCubeNotOwned (a *VaultRefused).
func CubeLine(req CubeRequest) (string, error) {
	if !req.CubeOwned {
		return "", &VaultRefused{Code: CubeErrNoCube, Why: "the hero owns no Horadric Cube"}
	}
	if len(req.Inputs) == 0 || len(req.Inputs) > MaxCubeInputs {
		return "", &VaultRefused{Code: VaultErrUsage, Why: fmt.Sprintf("%d inputs (1..%d)", len(req.Inputs), MaxCubeInputs)}
	}
	var b strings.Builder
	b.WriteString("cube make owned=1")
	if req.CLvl > 0 {
		fmt.Fprintf(&b, " clvl=%d", req.CLvl)
	}
	if req.Diff >= 0 && (req.Diff > 0 || req.CLvl > 0) {
		fmt.Fprintf(&b, " diff=%d", req.Diff)
	}
	for _, h := range req.Inputs {
		if err := ValidHex(h); err != nil {
			return "", err
		}
		b.WriteString(" " + h)
	}
	if b.Len() >= MaxLine-1 {
		return "", &VaultRefused{Code: VaultErrUsage, Why: "request longer than a channel line"}
	}
	return b.String(), nil
}

// CubeMake asks the fork what the cube would make of the inputs. Nothing is created and nothing leaves the hero.
func (c *Client) CubeMake(ctx context.Context, req CubeRequest) (CubeResult, error) {
	line, err := CubeLine(req)
	if err != nil {
		return CubeResult{}, err
	}
	r, err := c.Do(ctx, line)
	if err != nil {
		return CubeResult{}, mapVaultErr(err)
	}
	return ParseCubeReply(r.Lines)
}

// ParseCubeReply parses the lines of a `cube make` answer (without the final ok).
func ParseCubeReply(lines []string) (CubeResult, error) {
	var res CubeResult
	head, n := false, 0
	for _, l := range lines {
		l = strings.TrimSpace(l)
		switch {
		case l == "":
		case strings.HasPrefix(l, "cube "):
			kv := ParseKV(strings.TrimPrefix(l, "cube "))
			row, ok := kv.Int("row")
			det, ok2 := kv.Int("det")
			if !ok || !ok2 || (det != 0 && det != 1) {
				return CubeResult{}, fmt.Errorf("d2dctl: bad cube head %q", l)
			}
			res.Row, res.Deterministic, head = row, det == 1, true
			res.Why, _ = kv.Get("why")
			n, _ = kv.Int("n")
			if s, ok := kv.Get("consumed"); ok && s != "" {
				for _, f := range strings.Split(s, ",") {
					i, err := strconv.Atoi(f)
					if err != nil {
						return CubeResult{}, fmt.Errorf("d2dctl: bad consumed in %q", l)
					}
					res.Consumed = append(res.Consumed, i)
				}
			}
		case isUnitTok(l):
			if !head {
				return CubeResult{}, fmt.Errorf("d2dctl: cube output before the head: %q", l)
			}
			rec, err := ParseVaultLine(l)
			if err != nil {
				return CubeResult{}, err
			}
			res.Out = append(res.Out, rec)
		}
	}
	switch {
	case !head:
		return CubeResult{}, fmt.Errorf("d2dctl: cube make answered no head line")
	case res.Deterministic && (len(res.Out) == 0 || len(res.Out) != n):
		return CubeResult{}, fmt.Errorf("d2dctl: cube make said n=%d and sent %d outputs", n, len(res.Out))
	case !res.Deterministic && len(res.Out) > 0:
		return CubeResult{}, fmt.Errorf("d2dctl: cube make sent outputs for a not deterministic row")
	}
	return res, nil
}

// CubeKey is the VaultFake.Cube key of a set of inputs: their hex, sorted, space separated (the order does not matter).
func CubeKey(inputs []string) string {
	s := slices.Clone(inputs)
	slices.Sort(s)
	return strings.Join(s, " ")
}

// CubeMake answers like the fork's `cube make`: from f.Cube (keyed by CubeKey), a missing key is norecipe. It reads only;
// the fake hero's items are never touched. CubeCalls counts the calls that reached the fake (a refused CubeOwned does not).
func (f *VaultFake) CubeMake(_ context.Context, req CubeRequest) (CubeResult, error) {
	if _, err := CubeLine(req); err != nil {
		return CubeResult{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.NoGame && (req.CLvl <= 0 || req.Diff < 0) {
		return CubeResult{}, &VaultRefused{Code: VaultErrNoGame, Why: "not in a game: give clvl= and diff="}
	}
	f.CubeCalls++
	res, ok := f.Cube[CubeKey(req.Inputs)]
	if !ok {
		return CubeResult{}, &VaultRefused{Code: CubeErrNoRecipe, Why: "nothing happens"}
	}
	if len(res.Consumed) == 0 {
		for i := range req.Inputs {
			res.Consumed = append(res.Consumed, i)
		}
	}
	if !res.Deterministic {
		res.Out = nil
	}
	res.Out = slices.Clone(res.Out)
	return res, nil
}
