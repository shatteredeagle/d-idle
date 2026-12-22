package bot

import (
	"reflect"
	"testing"
	"time"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
)

func friendCrowd(class d2.Class, n int) *d2.Snapshot {
	snap := &d2.Snapshot{Player: &d2.Player{ID: 1, Class: class}}
	for i := 0; i < n; i++ {
		u := d2.Unit{ID: uint32(100 + i), Type: d2.TypeMonster, Class: 10 + i%12}
		if i%5 == 0 {
			u.OwnerID = 1 // the player's summon
		} else if i%7 == 0 {
			u.OwnerID, u.OwnerType = uint32(100+i-i%5), 1 // a summon of a summon
		}
		snap.Monsters = append(snap.Monsters, u)
	}
	return snap
}

// The memoised friendCat gives the same friendly set as the allocating one, on a cold and a warm memo, and hands
// out one pointer per class.
func TestFriendCatMemoMatchesFresh(t *testing.T) {
	r := &Runner{d: Deps{Catalog: aiCatalog{}}}
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		snap := friendCrowd(class, 60)
		want := combat.Friendlies(snap, FriendCatalog(r.d.Catalog))
		for pass := 0; pass < 2; pass++ {
			if got := combat.Friendlies(snap, r.friendCat()); !reflect.DeepEqual(got, want) {
				t.Fatalf("%v pass %d: memo %v, fresh %v", class, pass, got, want)
			}
		}
	}
	if a, b := r.friendCat().Monster(20), r.friendCat().Monster(20); a == nil || a != b {
		t.Errorf("class 20 not memoised: %p %p", a, b)
	}
	if r.friendCat().Monster(99999) != nil {
		t.Error("unknown class must stay nil")
	}
}

func BenchmarkFriendCatFresh(b *testing.B) {
	snap := friendCrowd(d2.Sorceress, 53)
	cat := FriendCatalog(aiCatalog{})
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		combat.Friendlies(snap, cat)
	}
}

func BenchmarkFriendCatMemo(b *testing.B) {
	snap := friendCrowd(d2.Sorceress, 53)
	r := &Runner{d: Deps{Catalog: aiCatalog{}}}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		combat.Friendlies(snap, r.friendCat())
	}
}

// One snapshot observed twice is one look: a fall in xp is confirmed only by a second read, never by the same
// pointer again. A fresh snapshot with the same value confirms it. Two classes.
func TestObserveReusedSnapshotDoesNotConfirmXPFall(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		g := newRig(t)
		g.w.set(func(w *world) { w.class = class; w.exp = 5000 })
		now := time.Unix(1000, 0)
		g.observeAt(now)
		g.observeAt(now.Add(time.Second))
		g.w.set(func(w *world) { w.exp = 100 })
		s, _ := g.w.snapshot()
		observe := func(at time.Time) {
			g.r.obMu.Lock()
			g.r.observe(s, at)
			g.r.obMu.Unlock()
		}
		observe(now.Add(2 * time.Second))
		observe(now.Add(3 * time.Second)) // the same pointer: no confirmation
		g.r.obMu.Lock()
		lost, reused := g.r.ob.xpLost, g.r.ob.reused
		g.r.obMu.Unlock()
		if lost != 0 || reused != 1 {
			t.Fatalf("%v: lost %d reused %d, want 0 and 1", class, lost, reused)
		}
		g.observeAt(now.Add(4 * time.Second)) // a new snapshot with the same value confirms
		g.r.obMu.Lock()
		lost = g.r.ob.xpLost
		n := g.r.ob.takeReused()
		g.r.obMu.Unlock()
		if lost != 4900 || n != 1 {
			t.Fatalf("%v: after a fresh look lost %d reused %d, want 4900 and 1", class, lost, n)
		}
	}
}
