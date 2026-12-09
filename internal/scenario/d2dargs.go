package scenario

import (
	"slices"
	"strconv"
	"strings"
)

// The d2d argument builders of the Proving Ground runner (cmd/d2scenario) live here so that `effcfg` prints the same
// argv the runner starts (docs/process/effective-config.md). Pure functions of the row's needs.

// NeedsPay is true for a scenario that needs a stash write of the fork: the gold reveal's paygold or the instant sale's
// creditgold (both behind --vault-pay, both refused under --lockstep). The direct equip verbs (item.equipdirect, ADR 0029
// amended 2026-11-25) are the same kind of player-ordered write and are refused under --lockstep too, so they run
// unmeasured with --vault-verbs (which gates them); --vault-pay is harmless there.
func NeedsPay(needs []string) bool {
	return slices.Contains(needs, "vault.paygold") || slices.Contains(needs, "vault.creditgold") || slices.Contains(needs, "item.equipdirect")
}

// SetupD2DArgs are the arguments of the SETUP d2d (lab verbs on). --vault-pay is added when the row needs a pay capability
// so the SETUP d2d lists it in `caps` (it pays nothing: the fork refuses the verb under --lockstep).
func SetupD2DArgs(needs []string, vaultVerbs bool) []string {
	args := []string{"--lockstep", "--lab-verbs", "--toggle", "autoloot=off,autoparty=off"}
	if vaultVerbs {
		args = append(args, "--vault-verbs")
	}
	if NeedsPay(needs) {
		args = append(args, "--vault-pay")
	}
	return withItemVerbs(args, needs)
}

// BotD2DArgs are the d2d arguments of the bot phase. A scenario that needs `vault.paygold` is an UNMEASURED run (the stash
// payment is a player-paid write, ADR 0029, which the fork refuses under --lockstep): d2d then runs in real time with
// --vault-pay, and the scenario's provenance names the write. Every other scenario keeps --lockstep.
func BotD2DArgs(needs []string, vaultVerbs bool) []string {
	if NeedsPay(needs) {
		return []string{"--vault-verbs", "--vault-pay"}
	}
	args := []string{"--lockstep"}
	if vaultVerbs {
		args = append(args, "--vault-verbs")
	}
	return withItemVerbs(withRead(args, needs), needs)
}

// withItemVerbs adds --item-verbs (the fork's `item equip` and the other player item verbs) when the scenario lists the
// marker need "flag.item-verbs" (not a capability name: missingCaps ignores it). The sandbox runs with the flag.
func withItemVerbs(args, needs []string) []string {
	if slices.Contains(needs, "flag.item-verbs") {
		return append(args, "--item-verbs")
	}
	return args
}

// withRead adds the fork's combat read verbs (`debug minions`, skillstate, combatlog: reads, never writes, ADR 0022) when the
// scenario needs a read.* capability. --lab-verbs implies it already, so a field start needs nothing.
func withRead(args, needs []string) []string {
	for _, n := range needs {
		if strings.HasPrefix(n, "read.") {
			return append(args, "--read-combat")
		}
	}
	return args
}

// EnvKnobs layers "k=v,k=v" (env D2SCEN_KNOBS, numbers only) over the scenario's tuning, so one scenario runs with and
// without a knob (A/B probes) without a second scenario file. Anything that is not a number is ignored.
func EnvKnobs(base map[string]any, spec string) map[string]any {
	for _, kv := range strings.Split(spec, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(kv), "=")
		f, err := parseFloat(v)
		if !ok || err != nil || k == "" {
			continue
		}
		if base == nil {
			base = map[string]any{}
		}
		base[k] = f
	}
	return base
}

func parseFloat(s string) (float64, error) { return strconv.ParseFloat(s, 64) }
