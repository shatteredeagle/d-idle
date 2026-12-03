package d2dmerc

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/merc"
)

// scripted is a hireDriver whose menu, purse and merc are set by the test. A click on the hire line opens the window;
// a click on a row takes the price of the row now shown (priceAt), or nothing when stuck is set.
type scripted struct {
	class      string // hero class for the state line
	npc        string
	menu       []string // "text x y"
	noOpen     bool
	gold       int
	merc       string // "state merc=" after a purchase ("-" = none visible)
	rowsNow    []merc.HireOffer
	clicks     []string
	stuck      bool
	windowOpen bool
	mercNow    string
}

func line(text string, y int) d2dctl.MenuLine { return d2dctl.MenuLine{Text: text, X: 300, Y: y} }

func (s *scripted) State(context.Context) (d2dctl.State, *d2dctl.Reply, error) {
	return d2dctl.State{KV: d2dctl.KV{M: map[string]string{"merc": s.mercNow}}, Class: s.class, Gold: s.gold}, nil, nil
}

func (s *scripted) NPCs(context.Context) (d2dctl.List[d2dctl.NPC], error) {
	return d2dctl.List[d2dctl.NPC]{Items: []d2dctl.NPC{{Name: s.npc, Index: 7}}}, nil
}

func (s *scripted) OpenNPCMenu(context.Context, int, time.Duration) ([]d2dctl.MenuLine, error) {
	if s.noOpen {
		return nil, errors.New("opened a panel, not a dialog")
	}
	var out []d2dctl.MenuLine
	for i, t := range s.menu {
		out = append(out, line(t, 100+30*i))
	}
	return out, nil
}

func (s *scripted) HoverClick(_ context.Context, x, y int, _ bool) error {
	if x == hireRowX {
		row := (y - 3 - hireRowY0) / hireRowPitch
		s.clicks = append(s.clicks, "row"+strconv.Itoa(row))
		if !s.stuck {
			for _, o := range s.rowsNow {
				if o.Row == row {
					s.gold -= o.Price
					s.mercNow = s.merc
				}
			}
		}
		return nil
	}
	for i, t := range s.menu {
		if y == 100+30*i {
			s.clicks = append(s.clicks, t)
			if strings.Contains(strings.ToLower(t), "hire") && !strings.Contains(strings.ToLower(t), "resurrect") {
				s.windowOpen = true
			}
		}
	}
	return nil
}

func (s *scripted) PickMenuLine(_ context.Context, text string) error {
	s.clicks = append(s.clicks, "pick:"+text)
	return nil
}

func (s *scripted) clicked(text string) bool {
	for _, c := range s.clicks {
		if c == text {
			return true
		}
	}
	return false
}

var rows = []merc.HireOffer{{Row: 0, Name: "Aliza", Class: merc.ClassRogue, Aura: "Cold Arrow", Level: 12, Price: 350}, {Row: 1, Name: "Han", Class: merc.ClassDesert, Aura: "Defiance", Level: 12, Price: 400}}

func newHirer(s *scripted) *Hirer {
	return &Hirer{C: s, Settle: time.Millisecond, Timeout: time.Second,
		Rows: func(context.Context) ([]merc.HireOffer, error) { return s.rowsNow, nil }}
}

// The actor is class-blind, so the two builds differ only in who stands where: the Sorceress rehires at Kashya in
// Act 1, the Paladin at Greiz in Act 2. UNVERIFIED: both menus, see docs/merc-rehire.md.
var builds = []struct{ class, npc string }{{"Sorceress", "Kashya"}, {"Paladin", "Greiz"}}

func TestHireClicksHireNotResurrect(t *testing.T) {
	for _, b := range builds {
		for _, menu := range [][]string{
			{b.npc, "Resurrect Aliza: 1080", "hire", "talk", "cancel"}, // dead merc: Resurrect sits before hire
			{b.npc, "hire", "Resurrect Aliza: 1080", "talk", "cancel"},
			{b.npc, "talk", "hire", "cancel"}, // no Resurrect line
		} {
			s := &scripted{class: b.class, npc: b.npc, menu: menu, gold: 2000, merc: "271", mercNow: "-", rowsNow: rows}
			h := newHirer(s)
			offers, err := h.Window(context.Background())
			if err != nil || len(offers) != 2 {
				t.Fatalf("%s %v: window %v %v", b.class, menu, offers, err)
			}
			paid, err := h.Hire(context.Background(), 0)
			if err != nil || paid != 350 {
				t.Fatalf("%s %v: hire %d %v", b.class, menu, paid, err)
			}
			if s.clicked("Resurrect Aliza: 1080") || !s.clicked("hire") || !s.clicked("row0") {
				t.Errorf("%s %v: clicks %v", b.class, menu, s.clicks)
			}
			wantQ := 0
			for _, m := range menu {
				if strings.HasPrefix(m, "Resurrect") {
					wantQ = 1080
				}
			}
			if h.LastResurrectQuote != wantQ {
				t.Errorf("quote %d, want %d", h.LastResurrectQuote, wantQ)
			}
		}
	}
}

func TestHireDialogNeverOpens(t *testing.T) {
	for _, b := range builds {
		s := &scripted{class: b.class, npc: b.npc, noOpen: true, gold: 2000, mercNow: "-", rowsNow: rows}
		if _, err := newHirer(s).Window(context.Background()); err == nil || len(s.clicks) != 0 {
			t.Errorf("%s: %v %v", b.class, err, s.clicks)
		}
		// no hireling in the npcs list at all
		s2 := &scripted{class: b.class, npc: "Akara", gold: 2000, rowsNow: rows}
		if _, err := newHirer(s2).Window(context.Background()); !errors.Is(err, ErrNoHireling) {
			t.Errorf("%s: %v", b.class, err)
		}
		// a menu with only Resurrect: never click it
		s3 := &scripted{class: b.class, npc: b.npc, menu: []string{b.npc, "Resurrect Aliza: 1080", "talk", "cancel"}, gold: 2000, rowsNow: rows}
		if _, err := newHirer(s3).Window(context.Background()); !errors.Is(err, ErrNoHireLine) || s3.clicked("Resurrect Aliza: 1080") {
			t.Errorf("%s: %v %v", b.class, err, s3.clicks)
		}
	}
}

func TestHireNotEnoughGold(t *testing.T) {
	for _, b := range builds {
		s := &scripted{class: b.class, npc: b.npc, menu: []string{b.npc, "hire", "cancel"}, gold: 300, merc: "271", mercNow: "-", rowsNow: rows}
		h := newHirer(s)
		if _, err := h.Window(context.Background()); err != nil {
			t.Fatal(err)
		}
		if _, err := h.Hire(context.Background(), 0); !errors.Is(err, ErrCantAfford) || s.clicked("row0") || s.gold != 300 {
			t.Errorf("%s: %v %v", b.class, err, s.clicks)
		}
	}
}

func TestHirePriceChangesBetweenReadAndClick(t *testing.T) {
	for _, b := range builds {
		s := &scripted{class: b.class, npc: b.npc, menu: []string{b.npc, "hire", "cancel"}, gold: 2000, merc: "271", mercNow: "-", rowsNow: rows}
		h := newHirer(s)
		if _, err := h.Window(context.Background()); err != nil {
			t.Fatal(err)
		}
		s.rowsNow = []merc.HireOffer{{Row: 0, Class: merc.ClassRogue, Level: 12, Price: 900}, rows[1]} // list rolled anew
		if _, err := h.Hire(context.Background(), 0); !errors.Is(err, ErrPriceChanged) || s.clicked("row0") || s.gold != 2000 {
			t.Errorf("%s: %v %v", b.class, err, s.clicks)
		}
	}
}

func TestHireUnconfirmed(t *testing.T) {
	s := &scripted{class: "Sorceress", npc: "Kashya", menu: []string{"Kashya", "hire", "cancel"}, gold: 2000, merc: "271", mercNow: "-", rowsNow: rows, stuck: true}
	h := newHirer(s)
	if _, err := h.Window(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Hire(context.Background(), 0); !errors.Is(err, ErrNotHired) {
		t.Errorf("stuck click: %v", err)
	}
	// gold paid but no merc in state: the paid sum comes back with the error
	s2 := &scripted{class: "Paladin", npc: "Greiz", menu: []string{"Greiz", "hire", "cancel"}, gold: 2000, merc: "-", mercNow: "-", rowsNow: rows}
	h2 := newHirer(s2)
	if _, err := h2.Window(context.Background()); err != nil {
		t.Fatal(err)
	}
	if paid, err := h2.Hire(context.Background(), 1); paid != 400 || !errors.Is(err, ErrNoNewMerc) {
		t.Errorf("no merc: %d %v", paid, err)
	}
}

func TestHireGuards(t *testing.T) {
	// no row reader (production today): nothing is opened or clicked
	s := &scripted{class: "Sorceress", npc: "Kashya", menu: []string{"Kashya", "hire", "cancel"}, gold: 2000, rowsNow: rows}
	h := &Hirer{C: s}
	if _, err := h.Window(context.Background()); !errors.Is(err, ErrNoOffers) || len(s.clicks) != 0 {
		t.Errorf("no reader: %v %v", err, s.clicks)
	}
	h = newHirer(s)
	if _, err := h.Hire(context.Background(), 0); !errors.Is(err, ErrNotOpen) {
		t.Errorf("not open: %v", err)
	}
	if h.Unequip(context.Background(), merc.SlotWeapon) == nil {
		t.Error("unequip must be refused")
	}
}
