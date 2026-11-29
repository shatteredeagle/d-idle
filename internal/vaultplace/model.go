package vaultplace

// Tab kinds. A currency tab's kind is its currency id from the table ("gems", "runes"). An affinity tab is a plain
// tab with an affinity.
const (
	KindMain  = "main"
	KindPlain = "plain"
)

// Tab is one vault tab as the store holds it (design 4.4, the `tab` log line). Cols and Rows 0 mean the table's grid.
type Tab struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"`
	Name    string    `json:"name,omitempty"`
	Cols    int       `json:"cols,omitempty"`
	Rows    int       `json:"rows,omitempty"`
	Aff     *Affinity `json:"aff,omitempty"`
	AffTier Tier      `json:"afftier,omitempty"`
	CapTier int       `json:"captier,omitempty"` // currency tabs; 0 counts as tier 1
}

// Item is what the placer knows of an item: the game item model, resolved by the caller (vault.Item.Chain or the
// game type tree). Types is the base type chain including ancestors ("swor", "weap"); Name is the ground label or
// base type name, never a true name; Quality is the game quality (0 unknown). No affix or usability field exists here
// on purpose (design 8).
type Item struct {
	Code    string
	Types   []string
	Name    string
	Quality int
	Hash    string // content hash; only units with the same hash share a stack
}

// Footprint is the item's size in cells from the game's item table.
type Footprint struct{ W, H int }

// At is a position (the `at` object of the log). Grid tabs use X, Y, W, H; currency tabs use Slot (the base code).
type At struct {
	Tab  string `json:"tab"`
	X    int    `json:"x,omitempty"`
	Y    int    `json:"y,omitempty"`
	W    int    `json:"w,omitempty"`
	H    int    `json:"h,omitempty"`
	Slot string `json:"slot,omitempty"`
}

// Unit is one placed record as the occupancy view reports it. Several units at the same grid At form a stack.
type Unit struct {
	ID    string
	At    At
	Hash  string
	Code  string
	Types []string
}

// Occupancy is the store's view of what lies in a tab (the store's Occupancy(tab), adapted by the caller).
type Occupancy interface {
	Units(tab string) []Unit
}

// Layout is a plain in-memory Occupancy keyed by tab id.
type Layout map[string][]Unit

// Units implements Occupancy.
func (l Layout) Units(tab string) []Unit { return l[tab] }

// Door is the main tab's filter. A nil Door, or a filter that is off, lets everything in.
type Door interface {
	Admit(it Item) bool
}

// Outcome of a placement.
type Outcome int

const (
	// Place: put the item at Decision.At.
	Place Outcome = iota
	// Ignore: the main tab's filter refused it; not walked to, not recorded, not counted as missed.
	Ignore
	// Nowhere: no tab can take it; the drop is lost and counted (the missed event, reason "nowhere").
	Nowhere
	// Shelf: a player-chain item with no room anywhere; it is recorded without a position.
	Shelf
)

func (o Outcome) String() string {
	switch o {
	case Place:
		return "place"
	case Ignore:
		return "ignore"
	case Nowhere:
		return "nowhere"
	case Shelf:
		return "shelf"
	}
	return "?"
}

// Decision is the placer's answer. Why is a short reason for the log ("claim t2", "main", "overflow t1", "filter",
// "no room for a 2 by 3 item"); Stack is true when At joins an existing stack.
type Decision struct {
	Outcome Outcome
	At      At
	Stack   bool
	Why     string
}
