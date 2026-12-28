package watch

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"d2lod-bot/internal/automation"
	"d2lod-bot/internal/playcap"
)

// The unlock tree (card unlocktreeapi, docs/ui-unlock-tree.md section 4, additive): GET /api/automation/tree on the viewer
// lists every node of the tech tree (the automation rows, the planned teasers and the play-cap steps) with its cell,
// prerequisites, state, price and feat progress; POST /api/automation/buy {id, currency?} on the answer listener buys an open
// buy row through automation.Gate.Buy (ADR 0046 item 2, ADR 0029 payment path). GET /api/automation and /api/playcap are
// unchanged. The view never computes a price or a state: it draws what this answers.

const (
	AutomationTreeRoute = "/api/automation/tree"
	AutomationBuyRoute  = "/api/automation/buy"
)

// Node states on the wire. planned is a node with no engine behind it (Catalog.Planned); locked, available, owned and off are
// the live states; kind "teaser" rows are planned ones.
const (
	TreeLocked    = "locked"
	TreeAvailable = "available"
	TreeOwned     = "owned"
	TreeOff       = "off"
	TreePlanned   = automation.StatePlanned
	treeTeaser    = "teaser"
)

// TreeAPI serves the tree and the buy route. Gate is the hero's gate; Steps and CapBase are the play-cap table
// (playcap.Steps, playcap.Minutes); Payer is read at each buy so one wired after the screen is used (nil result: 503).
type TreeAPI struct {
	Gate    *automation.Gate
	Steps   []playcap.Step
	CapBase int
	Payer   func() automation.Payer
	Now     func() time.Time // nil: time.Now
}

// TreeBranch is a tab.
type TreeBranch struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// TreePos is the grid cell of a node.
type TreePos struct {
	Col int `json:"col"`
	Row int `json:"row"`
}

// TreePrice is one way to pay for a node.
type TreePrice struct {
	Currency string `json:"currency"` // gold | ether
	Amount   int    `json:"amount"`
	Scope    string `json:"scope"` // hero | account
}

// TreeFeat is the feat that opens a node, with the account progress "have of need".
type TreeFeat struct {
	Text string `json:"text"`
	Have int    `json:"have"`
	Need int    `json:"need"`
}

// TreeNode is one node of the tree.
type TreeNode struct {
	ID         string      `json:"id"`
	Title      string      `json:"title"`
	Branch     string      `json:"branch"`
	Kind       string      `json:"kind"` // grant | buy | teaser
	Pos        *TreePos    `json:"pos,omitempty"`
	Prereq     []string    `json:"prereq"`
	State      string      `json:"state"`
	Text       string      `json:"text,omitempty"`   // not for a teaser row
	Teaser     string      `json:"teaser,omitempty"` // planned rows only
	Price      *TreePrice  `json:"price,omitempty"`  // the gold price when there is one, else the first
	Prices     []TreePrice `json:"prices,omitempty"` // every way to pay
	PricesNote string      `json:"pricesNote,omitempty"`
	CanBuy     bool        `json:"canBuy"`
	Why        string      `json:"why,omitempty"` // the bot's answer while canBuy is false for a buy row
	Feat       TreeFeat    `json:"feat"`
	Scope      string      `json:"scope,omitempty"` // hero | account | dev, when owned or off
	CapMinutes int         `json:"capMinutes,omitempty"`
}

// TreeCap is the cap branch's summary; the live clock stays on GET /api/playcap.
type TreeCap struct {
	BaseMinutes int    `json:"baseMinutes"`
	Minutes     int    `json:"minutes"`            // the cap the hero has now
	Current     string `json:"current,omitempty"`  // id of the highest step held; empty: still at the base
	NextStep    string `json:"nextStep,omitempty"` // id of the first step not yet held
}

// TreeView is the reply of GET /api/automation/tree.
type TreeView struct {
	Schema   string       `json:"schema"`
	Branches []TreeBranch `json:"branches"`
	Nodes    []TreeNode   `json:"nodes"`
	Cap      TreeCap      `json:"cap"`
	Dev      bool         `json:"dev,omitempty"`
}

// TreeSchema is the schema string of the tree reply.
const TreeSchema = "watch.automation-tree/1"

var treeBranches = []TreeBranch{
	{ID: automation.BranchAutomation, Title: "Automation"},
	{ID: automation.BranchCap, Title: "Play time"},
	{ID: automation.BranchView, Title: "Views"},
}

var bossNames = map[string]string{"andariel": "Andariel", "duriel": "Duriel", "mephisto": "Mephisto", "diablo": "Diablo", "baal": "Baal"}
var diffNames = []string{"Normal", "Nightmare", "Hell"}

func featText(f automation.Feat) string {
	b := bossNames[f.Boss]
	if b == "" {
		b = f.Boss
	}
	d := "Normal"
	if f.Difficulty >= 0 && f.Difficulty < len(diffNames) {
		d = diffNames[f.Difficulty]
	}
	return "Kill " + b + " on " + d
}

func treePrices(ps []automation.Price) (*TreePrice, []TreePrice) {
	if len(ps) == 0 {
		return nil, nil
	}
	out := make([]TreePrice, len(ps))
	for i, p := range ps {
		out[i] = TreePrice{Currency: p.Currency, Amount: p.Amount, Scope: p.Scope}
	}
	main := out[0]
	for _, p := range out {
		if p.Currency == "gold" {
			main = p
			break
		}
	}
	return &main, out
}

func treePos(p *automation.Pos) *TreePos {
	if p == nil {
		return nil
	}
	return &TreePos{Col: p.Col, Row: p.Row}
}

func strList(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}

// View builds the tree for the current hero.
func (t *TreeAPI) View() TreeView {
	g := t.Gate
	v := TreeView{Schema: TreeSchema, Branches: treeBranches, Nodes: []TreeNode{}}
	var entries []automation.Entry
	if g.Ledger != nil {
		entries, _ = g.Ledger.Entries()
	}
	points := func(f automation.Feat) int { return automation.Points(entries, f, g.Cat.HardcoreWeight) }
	need := g.Cat.AccountHeroes

	for _, s := range g.Statuses() {
		a, ok := g.Cat.Find(s.ID)
		if !ok {
			continue
		}
		n := TreeNode{ID: a.ID, Title: a.Title, Branch: orBranch(a.Branch), Kind: a.Kind, Pos: treePos(a.Pos), Prereq: strList(a.Prereq),
			Text: a.Text, PricesNote: a.PricesNote, Feat: TreeFeat{Text: featText(a.Feat), Have: s.Have, Need: s.Need}}
		n.Price, n.Prices = treePrices(a.Prices)
		switch {
		case s.Unlocked && s.On:
			n.State, n.Scope = TreeOwned, s.Scope
		case s.Unlocked:
			n.State, n.Scope = TreeOff, s.Scope
		case a.Kind == automation.KindBuy && s.Open:
			n.State = TreeAvailable
			n.CanBuy = true
		default:
			n.State = TreeLocked
		}
		if s.Scope == automation.ScopeDev {
			v.Dev = true
		}
		if a.Kind == automation.KindBuy && !n.CanBuy && n.State != TreeOwned && n.State != TreeOff {
			n.Why = automation.ErrNotOpen.Error()
		}
		v.Nodes = append(v.Nodes, n)
	}
	for _, p := range g.Cat.Planned {
		n := TreeNode{ID: p.ID, Title: p.Title, Branch: orBranch(p.Branch), Kind: treeTeaser, Pos: treePos(p.Pos), Prereq: strList(p.Prereq),
			State: TreePlanned, Teaser: p.Teaser, PricesNote: p.PricesNote,
			Feat: TreeFeat{Text: featText(p.Feat), Have: points(p.Feat), Need: need}}
		n.Price, n.Prices = treePrices(p.Prices)
		v.Nodes = append(v.Nodes, n)
	}

	v.Cap = TreeCap{BaseMinutes: t.CapBase, Minutes: t.CapBase}
	prev := ""
	for i, st := range t.Steps {
		f := automation.Feat{Kind: st.Feat.Kind, Boss: st.Feat.Boss, Difficulty: st.Feat.Difficulty}
		have := g.HasFeat(f)
		n := TreeNode{ID: st.ID, Title: "Play time " + minutesText(st.Minutes), Branch: automation.BranchCap, Kind: automation.KindGrant,
			Pos: &TreePos{Col: i, Row: 0}, Prereq: []string{}, State: TreeLocked, CapMinutes: st.Minutes,
			Text: "After your last action the hero plays on for " + minutesText(st.Minutes) + " before he parks in town.",
			Feat: TreeFeat{Text: featText(f), Have: points(f), Need: need}}
		if prev != "" {
			n.Prereq = []string{prev}
		}
		if have && t.CapBase > 0 {
			n.State = TreeOwned
			if st.Minutes > v.Cap.Minutes {
				v.Cap.Minutes, v.Cap.Current = st.Minutes, st.ID
			}
		} else if v.Cap.NextStep == "" {
			v.Cap.NextStep = st.ID
		}
		prev = st.ID
		v.Nodes = append(v.Nodes, n)
	}
	return v
}

func orBranch(b string) string {
	if b == "" {
		return automation.BranchAutomation
	}
	return b
}

func minutesText(m int) string {
	if m%60 == 0 {
		return strconv.Itoa(m/60) + " h"
	}
	return strconv.Itoa(m) + " min"
}

// Handler serves GET /api/automation/tree.
func (t *TreeAPI) Handler() http.Handler {
	return readOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if t == nil || t.Gate == nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the unlock tree is not available"})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, t.View())
	}))
}

type treeBuyBody struct {
	ID       string `json:"id"`
	Currency string `json:"currency"`
}

type treeBuyReply struct {
	OK           bool   `json:"ok"`
	NeedsConfirm bool   `json:"needsConfirm,omitempty"`
	Why          string `json:"why,omitempty"`
	Code         string `json:"code,omitempty"`
	Error        string `json:"error,omitempty"`
	Bought       any    `json:"bought,omitempty"` // automation.BuyResult on success
	Node         any    `json:"node,omitempty"`   // the node after the buy
}

// BuyHandler serves POST /api/automation/buy {id, currency?}. Same gate as the other answer routes (origin list, token, JSON
// only, small body). A row with two prices and no currency named answers 200 {ok:false, needsConfirm:true, why} and pays
// nothing: the client asks which one. Refusals: 400 body or no price in that currency, 404 unknown row, 409 locked, already
// owned, not for sale or dev mode, 402 the payer refused (the pot, the stash or the reserve fell short: why is its sentence),
// 503 no payer or no hero.
func (t *TreeAPI) BuyHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b treeBuyBody
		if !policyGate(o, w, r, &b) {
			return
		}
		fail := func(code int, c string, err error) {
			writeJSON(w, code, treeBuyReply{Code: c, Error: err.Error(), Why: err.Error()})
		}
		if b.ID == "" || (b.Currency != "" && b.Currency != "gold" && b.Currency != "ether") {
			fail(http.StatusBadRequest, "body", errors.New(`send {"id": "<node>", "currency": "gold" or "ether" (optional)}`))
			return
		}
		if t == nil || t.Gate == nil {
			fail(http.StatusServiceUnavailable, "off", automation.ErrNoPayer)
			return
		}
		cur := b.Currency
		if cur == "" {
			if a, ok := t.Gate.Cat.Find(b.ID); ok && len(a.Prices) > 1 {
				writeJSON(w, 200, treeBuyReply{NeedsConfirm: true, Why: "Choose how to pay: gold for this hero or Ether for every hero."})
				return
			} else if ok && len(a.Prices) == 1 {
				cur = a.Prices[0].Currency
			}
		}
		var p automation.Payer
		if t.Payer != nil {
			p = t.Payer()
		}
		now := time.Now
		if t.Now != nil {
			now = t.Now
		}
		res, err := t.Gate.Buy(r.Context(), b.ID, cur, p, now())
		var ref *automation.Refusal
		switch {
		case err == nil:
			rep := treeBuyReply{OK: true, Bought: res}
			for _, n := range t.View().Nodes {
				if n.ID == b.ID {
					rep.Node = n
				}
			}
			writeJSON(w, 200, rep)
		case errors.Is(err, automation.ErrUnknownRow):
			fail(http.StatusNotFound, "not-found", err)
		case errors.Is(err, automation.ErrNoPrice):
			fail(http.StatusBadRequest, "no-price", err)
		case errors.Is(err, automation.ErrNotBuyable), errors.Is(err, automation.ErrNotOpen), errors.Is(err, automation.ErrAlreadyOwn), errors.Is(err, automation.ErrDevUnlocked):
			fail(http.StatusConflict, "locked", err)
		case errors.Is(err, automation.ErrNoPayer), errors.Is(err, automation.ErrNoHero):
			fail(http.StatusServiceUnavailable, "buy-off", err)
		case errors.As(err, &ref):
			fail(http.StatusPaymentRequired, "insufficient", err)
		default:
			fail(http.StatusInternalServerError, "internal", err)
		}
	})
}

// treeAPI is the tree for the options' gate, or nil when the desk is not an automation.Gate (a fake desk of a test) or the
// play-cap table cannot be read.
func (o ServeOptions) treeAPI() *TreeAPI {
	g, ok := o.Automation.(*automation.Gate)
	if !ok || g == nil {
		return nil
	}
	steps, err := playcap.Steps()
	if err != nil {
		return nil
	}
	base, _ := playcap.Minutes()
	return &TreeAPI{Gate: g, Steps: steps, CapBase: base, Payer: o.AutomationPayer}
}
