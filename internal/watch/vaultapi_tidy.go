package watch

import (
	"net/http"

	"d2lod-bot/internal/vault"
	"d2lod-bot/internal/vaulttabs"
)

// VaultTidyRoute: POST {} answers the PREVIEW of the Tidy order (what would move where; nothing is written); POST
// {ver, confirm: true} runs the plan the preview showed. The plan is made on the vault version ver; a vault that changed since
// answers 409 `stale` and moves nothing (the page asks for a new preview). One all-or-none batch, one ledger line; Tidy never
// sells, discards or reveals anything. It is a player Order (no unlock); the automatic version is the earned automation
// auto_vault_tidy (docs/automation-unlocks.md).
const VaultTidyRoute = "/api/vault/tidy"

const vaultTidyShown = 40 // moves listed in the reply (the counts are of all of them); the answer body stays small

// VaultTidyMove is one planned move: the item and the tab it leaves and enters ("" from: the shelf).
type VaultTidyMove struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	From string `json:"from,omitempty"`
	To   string `json:"to"`
}

// VaultTidyTab counts the moves into one tab.
type VaultTidyTab struct {
	Tab  string `json:"tab"`
	Name string `json:"name,omitempty"`
	N    int    `json:"n"`
}

// VaultTidyLeft is a record the plan leaves where it is.
type VaultTidyLeft struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Why  string `json:"why"`
}

// VaultTidyReply is the preview (Applied false) or the result of a confirmed Tidy (Applied true).
type VaultTidyReply struct {
	OK      bool            `json:"ok"`
	Applied bool            `json:"applied"`
	Ver     uint64          `json:"ver"`  // the version the plan was made on: send it back with confirm
	N       int             `json:"n"`    // records that move
	Same    int             `json:"same"` // records already where the plan puts them
	Tabs    []VaultTidyTab  `json:"tabs,omitempty"`
	Moves   []VaultTidyMove `json:"moves,omitempty"` // the first vaultTidyShown
	Left    []VaultTidyLeft `json:"left,omitempty"`
	Code    string          `json:"code,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// VaultTidyNoter is the optional part of a VaultActor that shows a finished page Tidy as a row of the orders strip.
type VaultTidyNoter interface {
	NoteTidy(moved, left int, err error)
}

type vaultTidyBody struct {
	Ver     *uint64 `json:"ver"`
	Confirm bool    `json:"confirm"`
}

func (a *VaultAPI) tidyPost(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b vaultTidyBody
		if !policyGate(o, w, r, &b) {
			return
		}
		d := a.desk()
		var st *vault.Store
		if d != nil && d.on() {
			st = d.store()
		}
		if st == nil {
			writeJSON(w, http.StatusConflict, policyReply{Code: "off", Error: "the vault is read only (it is switched off in this setup or there is no vault yet)"})
			return
		}
		var gate error
		if !st.TabsOn() {
			gate = refuse(http.StatusConflict, VaultCodeTabsOff, "", "vault tabs are off in this setup")
		} else if b.Confirm {
			gate = gateTabs(st, b.Ver)
		}
		if gate != nil {
			tr := tabStoreErr(gate)
			writeJSON(w, tr.status, VaultTidyReply{Code: tr.code, Error: tr.text, Ver: st.Version()})
			return
		}
		if d.Placer == nil || d.Footprint == nil {
			writeJSON(w, http.StatusConflict, VaultTidyReply{Code: "off", Error: "this bot cannot tidy: it has no item size table", Ver: st.Version()})
			return
		}
		plan := vaulttabs.PlanTidy(d.Placer, d.Footprint, st, nil)
		rep := tidyReply(st, plan)
		if b.Confirm {
			if err := plan.Apply(st); err != nil {
				tr := tabStoreErr(err)
				rep = VaultTidyReply{Code: tr.code, Error: tr.text, Ver: st.Version()}
				writeJSON(w, tr.status, rep)
				return
			}
			if tn, ok := d.Act.(VaultTidyNoter); ok {
				tn.NoteTidy(len(plan.Moves), len(plan.Left), nil)
			}
			rep.Applied = true
			rep.Ver = st.Version()
		}
		rep.OK = true
		writeJSON(w, http.StatusOK, rep)
	})
}

func tidyReply(st *vault.Store, plan vaulttabs.TidyPlan) VaultTidyReply {
	rep := VaultTidyReply{Ver: plan.Ver, N: len(plan.Moves), Same: plan.Same}
	by := plan.ByTab()
	for _, t := range st.Tabs() { // in the player's tab order
		if n := by[t.ID]; n > 0 {
			rep.Tabs = append(rep.Tabs, VaultTidyTab{Tab: t.ID, Name: t.Name, N: n})
		}
	}
	for i, m := range plan.Moves {
		if i >= vaultTidyShown {
			break
		}
		rep.Moves = append(rep.Moves, VaultTidyMove{ID: m.ID, Name: m.Name, From: m.From.Tab, To: m.To.Tab})
	}
	for _, l := range plan.Left {
		rep.Left = append(rep.Left, VaultTidyLeft{ID: l.ID, Name: l.Name, Why: l.Why})
	}
	return rep
}
