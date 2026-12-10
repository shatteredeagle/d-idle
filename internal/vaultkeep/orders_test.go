package vaultkeep

import (
	"testing"
	"time"
)

func rowOf(t *testing.T, rows []OrderRow, kind string) OrderRow {
	t.Helper()
	for _, r := range rows {
		if r.Kind == kind {
			return r
		}
	}
	t.Fatalf("no %s row in %+v", kind, rows)
	return OrderRow{}
}

// A queued Keep waits for town, says why per hero state, has an age, can be cancelled, and leaves the list once it ran.
func TestOrdersKeepLifecycle(t *testing.T) {
	for _, class := range classes {
		t.Run(class, func(t *testing.T) {
			r := newRig(t, class)
			a, b := r.add(1, "wsp", 6), r.add(2, "uap", 7)
			r.ready = "not in town"
			r.enq(a, b)
			r.now = r.now.Add(90 * time.Second)
			row := rowOf(t, r.k.Orders(), KindKeep)
			if row.State != RowQueued || row.Wait != WaitTown || row.Items != 2 || !row.Cancel || len(row.IDs) != 2 || row.AgeSec != 90 {
				t.Fatalf("away: %+v", row)
			}
			if r.k.Hero() != WaitTown {
				t.Fatalf("hero %q", r.k.Hero())
			}
			for ready, want := range map[string]string{ReasonDead: WaitDead, "a panel is open": WaitPanel, "an item is on the cursor": WaitCursor, ReasonNoGame: WaitNoGame} {
				r.ready = ready
				if got := rowOf(t, r.k.Orders(), KindKeep).Wait; got != want {
					t.Fatalf("%q: wait %q, want %q", ready, got, want)
				}
			}
			r.ready = ""
			if got := rowOf(t, r.k.Orders(), KindKeep).Wait; got != WaitSafe {
				t.Fatalf("home and ready, not yet run: %q", got)
			}
			r.run()
			for _, o := range r.k.Orders() {
				if o.Kind == KindKeep {
					t.Fatalf("a finished keep is still listed: %+v", o)
				}
			}
		})
	}
}

func TestOrdersCancelTakesTheRowAway(t *testing.T) {
	r := newRig(t, "Sorceress")
	a := r.add(1, "wsp", 6)
	r.ready = "not in town"
	r.enq(a)
	row := rowOf(t, r.k.Orders(), KindKeep)
	if res := r.k.Cancel(row.IDs); len(res) != 1 || !res[0].OK {
		t.Fatalf("cancel: %+v", res)
	}
	if len(r.k.Orders()) != 0 {
		t.Fatalf("rows after cancel: %+v", r.k.Orders())
	}
}

// A sale shows done with its age counted from when it ended; the codes of a failed order name the page's cause entry.
func TestOrdersSaleDoneAndFailCodes(t *testing.T) {
	r := newSaleRig(t, "Paladin", 1000)
	a := r.item(1, 3, 9, 200)
	r.now = r.now.Add(time.Minute)
	if _, v := r.sellNow(false, a); v == nil || v.State != SaleDone {
		t.Fatalf("sale %+v", v)
	}
	r.now = r.now.Add(2 * time.Minute)
	row := rowOf(t, r.k.Orders(), KindSale)
	if row.State != RowDone || row.Items != 1 || row.Gold != 200 || row.AgeSec != 120 || row.Cancel {
		t.Fatalf("sale row %+v", row)
	}
	for note, want := range map[string]string{ReasonGoldMeasured: "measured", ReasonGoldNoFlag: "payoff", "short of gold: the stash holds less than the order costs": "short", "x": "other"} {
		if got := goldWhyCode(note); got != want {
			t.Errorf("goldWhyCode(%q) = %q, want %q", note, got, want)
		}
	}
}
