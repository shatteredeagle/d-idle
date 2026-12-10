package vaultkeep

import (
	"context"
	"fmt"
	"time"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaulttabs"
)

// The automatic Tidy (card vaulttab, ADR 0036): the earned automation auto_vault_tidy (knob loot.vaultTidyAuto, laid by the
// unlock layer) runs the SAME plan the Vault page's Tidy button previews (vaulttabs.PlanTidy), at a safe town visit from Run.
// It writes positions only: nothing is sold, discarded or revealed, every move is one `move` line of the vault ledger, and a
// vault that did not change since the last plan is never planned or touched again, so it cannot loop. Records an order holds
// stay where they are. Never in a measured run.

// tidyDue says whether an automatic tidy has something to do: the knob is on, tabs are on, the vault changed since the last
// plan and that plan moves something. It plans at most once per vault version (Pending polls it).
func (k *Keeper) tidyDue() bool {
	if k.TidyAuto == nil || !k.TidyAuto() || k.measured() || k.TidyPlacer == nil || k.TidySize == nil {
		return false
	}
	st := k.store()
	if st == nil || !st.TabsOn() {
		return false
	}
	ver := st.Version()
	k.mu.Lock()
	seen := k.tidyKnown && k.tidyVer == ver
	k.mu.Unlock()
	if seen {
		return false
	}
	if len(k.tidyPlan(st).Moves) == 0 {
		k.markTidy(ver)
		return false
	}
	return true
}

func (k *Keeper) markTidy(ver uint64) {
	k.mu.Lock()
	k.tidyVer, k.tidyKnown = ver, true
	k.mu.Unlock()
}

func (k *Keeper) tidyPlan(st *vault.Store) vaulttabs.TidyPlan {
	man := k.managed()
	return vaulttabs.PlanTidy(k.TidyPlacer, k.TidySize, st, func(r vault.Rec) bool { return heldByOrder(r, man) })
}

// runTidy applies the plan when it is due and the hero is ready (in town, no panel); it returns one log line.
func (k *Keeper) runTidy(ctx context.Context) []string {
	if ctx.Err() != nil || !k.tidyDue() {
		return nil
	}
	if k.Ready != nil && k.Ready() != "" {
		return nil
	}
	st := k.store()
	plan := k.tidyPlan(st)
	err := plan.Apply(st)
	k.NoteTidy(len(plan.Moves), len(plan.Left), err)
	k.markTidy(st.Version()) // a refusal waits for the next change of the vault: no retry loop
	if err != nil {
		return []string{fmt.Sprintf("vault tidy: not done, nothing moved (%v)", err)}
	}
	line := fmt.Sprintf("vault tidy: moved %d items to their tabs", len(plan.Moves))
	if n := len(plan.Left); n > 0 {
		line += fmt.Sprintf("; %d stay where they are", n)
	}
	return []string{line}
}

// tidyNote is the last tidy as the orders strip shows it.
type tidyNote struct {
	at          time.Time
	moved, left int
	err         string
}

// NoteTidy records a finished tidy (the page's order through the actor, or the automatic one) for the strip.
func (k *Keeper) NoteTidy(moved, left int, err error) {
	n := tidyNote{at: k.now(), moved: moved, left: left}
	if err != nil {
		n.err = err.Error()
	}
	k.mu.Lock()
	k.tidyLast = n
	k.mu.Unlock()
}

// tidyShown is how long an ended tidy stays on the strip.
const tidyShown = time.Hour

// tidyRows: the automatic tidy waiting for a town visit (it cannot be cancelled by a record; switch it off in the settings),
// and the last tidy that ran. A tidy is instant and never cancellable, so Cancel is never offered.
func (k *Keeper) tidyRows(now time.Time, hero string) []OrderRow {
	var out []OrderRow
	k.mu.Lock()
	last := k.tidyLast
	k.mu.Unlock()
	if k.tidyDue() {
		out = append(out, OrderRow{ID: "tidy-queue", Kind: KindTidy, State: RowQueued, Wait: k.queueWait(KindTidy, hero)})
	}
	if !last.at.IsZero() && now.Sub(last.at) < tidyShown {
		row := OrderRow{ID: "tidy-" + last.at.Format("150405.000"), Kind: KindTidy, State: RowDone, Items: last.moved, Done: last.moved, AgeSec: age(now, last.at)}
		if last.err != "" {
			row.State, row.Why, row.WhyCode = RowFailed, last.err, "other"
		}
		out = append(out, row)
	}
	return out
}
