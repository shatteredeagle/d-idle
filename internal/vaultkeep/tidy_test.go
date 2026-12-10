package vaultkeep

import (
	"context"
	"strings"
	"testing"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaultplace"
)

// The automatic tidy (card vaulttab): the earned automation lays loot.vaultTidyAuto; the keeper then runs the page's Tidy plan at
// a ready town visit, once per vault change, never under an order, never in a measured run, never when the knob is off.
func tidyRig(t *testing.T, class string) (*drig, *bool) {
	d := directRig(t, class)
	d.tabsOn(t)
	cfg, err := vaultplace.LoadFile("../../data/vault/tabs.json")
	if err != nil {
		t.Fatal(err)
	}
	d.k.TidyPlacer, d.k.TidySize = vaultplace.New(cfg), func(string) (int, int, bool) { return 2, 2, true }
	on := true
	d.k.TidyAuto = func() bool { return on }
	return d, &on
}

func (d *drig) at(id string) *vault.At {
	r, _ := d.st.Get(id)
	return r.At
}

func TestAutoTidyRunsOnceAtAReadyVisit(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			d, on := tidyRig(t, class)
			a, b := d.add(1, "cap", "a"), d.add(2, "cap", "b") // both on the shelf (recorded without a place)
			ctx := context.Background()
			*on = false
			if d.k.Pending() != 0 || len(d.k.Run(ctx)) != 0 || d.at(a) != nil {
				t.Fatal("knob off: the keeper must not tidy")
			}
			*on = true
			d.k.Measured = func() bool { return true }
			if d.k.Pending() != 0 || d.at(a) != nil {
				t.Fatal("measured run: no tidy")
			}
			d.k.Measured = nil
			if d.k.Pending() != 1 {
				t.Fatalf("a tidy is waiting: pending %d", d.k.Pending())
			}
			d.k.Ready = func() string { return "not in town" }
			if len(d.k.Run(ctx)) != 0 || d.at(a) != nil {
				t.Fatal("not ready: nothing moves")
			}
			d.k.Ready = nil
			ver := d.st.Version()
			lines := d.k.Run(ctx)
			if len(lines) != 1 || !strings.Contains(lines[0], "vault tidy: moved 2 items") || d.at(a) == nil || d.at(b) == nil || d.st.Version() <= ver {
				t.Fatalf("lines %v, a %v b %v, version %d -> %d", lines, d.at(a), d.at(b), ver, d.st.Version())
			}
			ver = d.st.Version()
			if d.k.Pending() != 0 || len(d.k.Run(ctx)) != 0 || d.st.Version() != ver {
				t.Fatal("idempotent: a tidied vault is not touched again")
			}
			if n := d.live(""); n != 2 {
				t.Fatalf("tidy changed the record count: %d", n)
			}
		})
	}
}

func TestAutoTidyLeavesOrderedRecords(t *testing.T) {
	d, _ := tidyRig(t, "sorceress")
	a, b := d.add(1, "cap", "a"), d.add(2, "cap", "b")
	d.k.mu.Lock()
	d.k.bookLocked().orders[a] = &EquipOrder{ID: a, State: EqQueued}
	d.k.mu.Unlock()
	d.k.runTidy(context.Background())
	if d.at(a) != nil || d.at(b) == nil {
		t.Fatalf("the record under an Equip order stays, the other moves: a %v b %v", d.at(a), d.at(b))
	}
}

// The strip shows the tidy: queued while the automatic one waits (never cancellable), then done with the count.
func TestTidyRowsOnTheOrdersStrip(t *testing.T) {
	d, _ := tidyRig(t, "sorceress")
	d.add(1, "cap", "a")
	d.add(2, "cap", "b")
	find := func() *OrderRow {
		for _, r := range d.k.Orders() {
			if r.Kind == KindTidy {
				return &r
			}
		}
		return nil
	}
	if r := find(); r == nil || r.State != RowQueued || r.Cancel || r.Wait == "" {
		t.Fatalf("queued row %+v", r)
	}
	d.k.Run(context.Background())
	if r := find(); r == nil || r.State != RowDone || r.Items != 2 || r.Cancel {
		t.Fatalf("done row %+v", r)
	}
}
