package cuberecipes

import (
	"fmt"
	"slices"
)

// Error is a typed refusal; the page shows Text.
type Error struct{ Code, Text string }

func (e *Error) Error() string {
	if e.Text == "" {
		return "recipe book: " + e.Code
	}
	return e.Text
}

func (e *Error) Is(t error) bool { o, ok := t.(*Error); return ok && o.Code == e.Code }

var (
	ErrOff    = &Error{Code: "tabs_off", Text: "The recipe book is part of the vault tabs, which are off."}
	ErrNoHero = &Error{Code: "nohero", Text: "No hero is playing."}
	ErrNoBook = &Error{Code: "nobook", Text: "The game's recipes are not loaded."}
	ErrStore  = &Error{Code: "store", Text: "The hero's recipe file cannot be read."}
)

// Service is the hero's recipe book. Every hook is late-bound; a missing one refuses rather than guesses.
type Service struct {
	Book     func() *Book
	Store    *Store
	Hero     func() string
	On       func() bool   // loot.vaultTabs
	Pool     func() []Item // the hero's live vault records the cube could take
	Unlocked func() bool   // the ladder row Config.Unlock.ID is open
	Seen     func(what string)
	Log      func(string)
}

func (s *Service) log(format string, a ...any) {
	if s.Log != nil {
		s.Log("vault recipes: " + fmt.Sprintf(format, a...))
	}
}

func (s *Service) gate() (*Book, string, error) {
	if s.On != nil && !s.On() {
		return nil, "", ErrOff
	}
	h := ""
	if s.Hero != nil {
		h = s.Hero()
	}
	if h == "" {
		return nil, "", ErrNoHero
	}
	var b *Book
	if s.Book != nil {
		b = s.Book()
	}
	if b == nil {
		return nil, "", ErrNoBook
	}
	return b, h, nil
}

// Discovered is the seam the cube calls when a recipe has been worked out: it files the recipe for the hero and, the
// count has reached the unlock's threshold, sends the ladder's seen event. Calling it twice is harmless.
func (s *Service) Discovered(hero, recipeID string) error {
	var b *Book
	if s.Book != nil {
		b = s.Book()
	}
	if b == nil {
		return ErrNoBook
	}
	if _, ok := b.ByID(recipeID); !ok {
		return fmt.Errorf("cuberecipes: unknown recipe %q", recipeID)
	}
	fresh, err := s.Store.Discovered(hero, recipeID)
	if err != nil {
		return err
	}
	set, _ := s.Store.Set(hero)
	if fresh {
		s.log("%s worked out %s (%d of %d)", hero, recipeID, len(set), len(b.Recipes))
	}
	// Sent on every call once the threshold is met, not only on the fresh one: a restart between the file and the event
	// would otherwise lose it for good. The ladder ignores a repeat.
	if len(set) >= b.Cfg.Unlock.After && s.Seen != nil {
		s.Seen(b.Cfg.Unlock.Seen)
	}
	return nil
}

// OnCombine files the recipe a finished Combine worked out: the items the cube took and the base codes it made. A row
// the book cannot name (a random-roll row, a table without the recipe) files nothing.
func (s *Service) OnCombine(in []Item, outCodes []string) {
	b, hero, err := s.gate()
	if err != nil || len(in) == 0 {
		return
	}
	for _, r := range b.Recipes {
		if r.OutCode == "" || !slices.Contains(outCodes, r.OutCode) || !r.Takes(in) {
			continue
		}
		if err := s.Discovered(hero, r.ID); err != nil {
			s.log("%s: %v", r.ID, err)
		}
		return
	}
}

// View is the book as the page reads it.
type View struct {
	OK       bool        `json:"ok"`
	HideName bool        `json:"hide_name"`
	Mark     string      `json:"mark"`
	Count    int         `json:"count"`
	Total    int         `json:"total"`
	Unlock   UnlockView  `json:"unlock"`
	Groups   []GroupView `json:"groups"`
}

// UnlockView is the Can make now filter's state. Until Open the page shows the toggle locked with Caption.
type UnlockView struct {
	ID      string `json:"id"`
	Open    bool   `json:"open"`
	Caption string `json:"caption"`
	How     string `json:"how"`
}

type GroupView struct {
	Name    string       `json:"name"`
	Recipes []RecipeView `json:"recipes"`
}

// RecipeView is one row. An undiscovered recipe carries no ingredient text, no input list and no highlight: the server
// never sends what the page must not show.
type RecipeView struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Ingredients string   `json:"ingredients,omitempty"`
	Discovered  bool     `json:"discovered"`
	CanMake     bool     `json:"can_make,omitempty"`
	Uses        []string `json:"uses,omitempty"` // record ids the recipe would take; only for a discovered recipe
	Note        string   `json:"note,omitempty"` // the highlight line of an undiscovered recipe you could make
}

// HoldNote is the only line a hidden recipe says when its ingredients are all held.
const HoldNote = "You hold everything it needs"

// View builds the book for the hero. The pool is every live vault record: what sits in the page's cube is still a vault
// record until Combine, so the cube's contents are held too.
func (s *Service) View() (View, error) {
	b, hero, err := s.gate()
	if err != nil {
		return View{}, err
	}
	set, err := s.Store.Set(hero)
	if err != nil {
		return View{}, &Error{Code: ErrStore.Code, Text: ErrStore.Text + " (" + err.Error() + ")"}
	}
	cfg := b.Cfg
	open := s.Unlocked != nil && s.Unlocked()
	v := View{OK: true, HideName: cfg.HideName, Mark: cfg.LockedMark, Count: len(set), Total: len(b.Recipes),
		Unlock: UnlockView{ID: cfg.Unlock.ID, Open: open, Caption: cfg.Unlock.Caption, How: cfg.Unlock.How}}
	var pool []Item
	if open && s.Pool != nil {
		pool = s.Pool()
	}
	byGroup := map[string][]RecipeView{}
	for _, r := range b.Recipes {
		rv := RecipeView{ID: r.ID, Name: r.Name, Discovered: set[r.ID]}
		if rv.Discovered {
			rv.Ingredients = r.Ingredients
		} else if cfg.HideName {
			rv.Name = cfg.LockedMark
		}
		if open {
			if ids, ok, _ := r.Assign(pool); ok {
				rv.CanMake = true
				if rv.Discovered {
					rv.Uses = ids
				} else {
					rv.Note = HoldNote
				}
			}
		}
		byGroup[r.Group] = append(byGroup[r.Group], rv)
	}
	for _, g := range cfg.Groups {
		if rs := byGroup[g]; len(rs) > 0 {
			v.Groups = append(v.Groups, GroupView{Name: g, Recipes: rs})
		}
	}
	return v, nil
}
