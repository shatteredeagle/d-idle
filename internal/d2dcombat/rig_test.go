package d2dcombat

import (
	"reflect"
	"testing"

	"d2lod-bot/internal/combat"
	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
)

// The fighter's input offers BeltPut (combat.beltPutter) and sends the d2d verb (fake server, no game).
func TestInputBeltPut(t *testing.T) {
	in, srv := newInput(t)
	var _ interface {
		BeltPut(id uint32, box int) error
	} = in
	if err := in.BeltPut(77, 3); err != nil {
		t.Fatal(err)
	}
	if got, want := srv.Lines(), []string{"cmd belt put 77 3"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("lines %q, want %q", got, want)
	}
}

func friendlyCrowd(class d2.Class, n int) *d2.Snapshot {
	snap := &d2.Snapshot{Player: &d2.Player{ID: 1, Class: class}}
	for i := 0; i < n; i++ {
		u := d2.Unit{ID: uint32(100 + i), Class: 1 + i%3, Type: d2.TypeMonster}
		switch {
		case i%5 == 0:
			u.OwnerID, u.OwnerType = 1, 0
		case i%7 == 0:
			u.OwnerID, u.OwnerType = uint32(100+i-i%5), 1
		case i%11 == 0:
			u.Class = 271
		}
		snap.Monsters = append(snap.Monsters, u)
	}
	return snap
}

var friendlyTestCat = combat.MapCatalog{Monsters: map[int]*data.Monster{2: {AI: "NecroPet", Killable: true}}}

// FriendlyFn (one Friendlies per snapshot) answers like the per-unit combat.IsFriendly, for two builds and across a
// snapshot change.
func TestFriendlyFnMatchesIsFriendly(t *testing.T) {
	for _, class := range []d2.Class{d2.Sorceress, d2.Paladin} {
		fn := FriendlyFn(friendlyTestCat)
		hostile := hostileFn(friendlyTestCat)
		for _, n := range []int{60, 20, 60} {
			snap := friendlyCrowd(class, n)
			for _, u := range snap.Monsters {
				want := combat.IsFriendly(snap, u, friendlyTestCat)
				if got := fn(snap, u); got != want {
					t.Fatalf("%v n=%d unit %d: FriendlyFn %v, IsFriendly %v", class, n, u.ID, got, want)
				}
				if hostile(snap, u) == want {
					t.Fatalf("%v unit %d: hostile not the inverse", class, u.ID)
				}
			}
		}
	}
}

func benchFriendly(b *testing.B, mk func() func(*d2.Snapshot, d2.Unit) bool) {
	snap := friendlyCrowd(d2.Sorceress, 60)
	fn := mk()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, u := range snap.Monsters {
			fn(snap, u)
		}
	}
}

func BenchmarkFriendlyPerUnit(b *testing.B) {
	benchFriendly(b, func() func(*d2.Snapshot, d2.Unit) bool {
		return func(s *d2.Snapshot, u d2.Unit) bool { return combat.IsFriendly(s, u, friendlyTestCat) }
	})
}

func BenchmarkFriendlyPerSnapshot(b *testing.B) {
	benchFriendly(b, func() func(*d2.Snapshot, d2.Unit) bool { return FriendlyFn(friendlyTestCat) })
}
