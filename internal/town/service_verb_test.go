package town_test

import (
	"context"
	"errors"
	"testing"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/gear/geartest"
	"d2lod-bot/internal/town"
)

// The imbue by verb picks the same item as the click flow and never clicks the NPC; the World's serve is simulated by
// apply (the item turns rare and goes back to the pack, as the fork's test sees it). Two builds: the pick reads each
// class's slot weights and worn gear.
func TestImbueVerbServesThePickedItem(t *testing.T) {
	geartest.Need(t)
	for _, c := range []struct {
		class d2.Class
		worn  string
		pack  []string
		want  string
	}{
		{d2.Paladin, "dgr", []string{"lbt", "ssd"}, "ssd"},
		{d2.Sorceress, "", []string{"lbt", "wnd"}, "wnd"},
	} {
		r := charsiRig(t)
		r.W.Player.Class = c.class
		if c.worn != "" {
			r.W.Add(c.worn, d2.ContEquipment, 0, 0).Item.Body = d2.BodyRHand
		}
		ids := map[uint32]string{}
		for i, code := range c.pack {
			ids[packItem(r, code, d2.QualityNormal, i*2, 0).ID] = code
		}
		var asked []uint32
		rep, err := r.T.ImbueVerb(context.Background(), town.ImbueWant{}, func(_ context.Context, npc int, item uint32) error {
			if npc != town.ImbueFlow.NPC {
				t.Fatalf("%v: service asked of class %d", c.class, npc)
			}
			asked = append(asked, item)
			packBy(r, item).Item.Quality = d2.QualityRare
			return nil
		})
		if err != nil {
			t.Fatalf("%v: %v %+v", c.class, err, rep)
		}
		if len(asked) != 1 || ids[asked[0]] != c.want || rep.Item.ID != asked[0] {
			t.Fatalf("%v: asked %v (%v), want the %s; rep %+v", c.class, asked, ids, c.want, rep)
		}
		if len(r.W.Clicks) != 0 {
			t.Fatalf("%v: the verb path clicked: %v", c.class, r.W.Clicks)
		}
	}
}

// A refusal of the verb comes back as is (the talk layer tells a rule refusal from a reason to click); an item the
// World did not change is ErrNotApplied.
func TestImbueVerbRefusalAndNoChange(t *testing.T) {
	geartest.Need(t)
	r := charsiRig(t)
	packItem(r, "qui", d2.QualityNormal, 0, 0)
	no := errors.New("refused")
	if _, err := r.T.ImbueVerb(context.Background(), town.ImbueWant{}, func(context.Context, int, uint32) error { return no }); !errors.Is(err, no) {
		t.Fatalf("want the refusal, got %v", err)
	}
	if _, err := r.T.ImbueVerb(context.Background(), town.ImbueWant{}, func(context.Context, int, uint32) error { return nil }); !errors.Is(err, town.ErrNotApplied) {
		t.Fatalf("want ErrNotApplied, got %v", err)
	}
}
