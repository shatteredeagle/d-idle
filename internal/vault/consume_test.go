package vault

import (
	"errors"
	"testing"
)

// Card cubewire: Consume discards the held records it names and releases the rest of the order in one batch, so a
// consumed record is never free in between; a replay skips what is gone; a record the order does not hold refuses all.
func TestConsumeEndsTheHoldInOneBatch(t *testing.T) {
	for _, hero := range []string{"sorc", "pala"} {
		t.Run(hero, func(t *testing.T) {
			dir := t.TempDir()
			s := open(t, dir, hero, 50)
			a, _ := s.Add(mk(1, "gcv", 1, 10))
			b, _ := s.Add(mk(2, "gcv", 1, 10))
			c, _ := s.Add(mk(3, "rin", 4, 10))
			free, _ := s.Add(mk(4, "cap", 4, 10))
			if bad, err := s.Reserve([]string{a.ID, b.ID, c.ID}, "vc-1", 0); err != nil {
				t.Fatalf("reserve: %s %v", bad, err)
			}
			if n, bad, err := s.Consume("vc-1", []string{a.ID, free.ID}, "cubed: order vc-1"); !errors.Is(err, ErrState) || bad != free.ID || n != 0 {
				t.Fatalf("an unheld record was consumed: %d %q %v", n, bad, err)
			}
			if r, _ := s.Get(a.ID); r.State != Recorded || r.Hold != "vc-1" {
				t.Fatalf("a refused Consume changed a record: %+v", r)
			}
			if err := s.Discard(a.ID, "x"); !errors.Is(err, ErrHeld) {
				t.Fatalf("plain Discard of a held record: %v", err)
			}
			if n, bad, err := s.Consume("vc-1", []string{a.ID, b.ID}, "cubed: order vc-1"); n != 2 || bad != "" || err != nil {
				t.Fatalf("consume: %d %q %v", n, bad, err)
			}
			for _, id := range []string{a.ID, b.ID} {
				if r, _ := s.Get(id); r.State != Discarded || r.Hold != "" || r.Reason != "cubed: order vc-1" {
					t.Fatalf("consumed record: %+v", r)
				}
			}
			if r, _ := s.Get(c.ID); r.State != Recorded || r.Hold != "" {
				t.Fatalf("the unused input stayed held: %+v", r)
			}
			arch, err := s.Archived()
			if err != nil || len(arch) != 2 {
				t.Fatalf("archive: %d %v", len(arch), err)
			}
			// a replay (the desk crashed after the batch) finds nothing to do; the state survives a reopen
			if n, bad, err := s.Consume("vc-1", []string{a.ID, b.ID}, "cubed: order vc-1"); n != 0 || bad != "" || err != nil {
				t.Fatalf("replay: %d %q %v", n, bad, err)
			}
			must(t, s.Close())
			s = open(t, dir, hero, 50)
			if r, _ := s.Get(a.ID); r.State != Discarded || r.Hold != "" {
				t.Fatalf("after reopen: %+v", r)
			}
			if len(s.Held()) != 0 {
				t.Fatalf("held after reopen: %v", s.Held())
			}
			if _, _, err := s.Consume("", []string{c.ID}, "x"); !errors.Is(err, ErrInvalid) {
				t.Fatalf("empty order: %v", err)
			}
			if _, bad, err := s.Consume("vc-2", []string{"v-nope"}, "x"); !errors.Is(err, ErrNotFound) || bad != "v-nope" {
				t.Fatalf("missing id: %q %v", bad, err)
			}
		})
	}
}
