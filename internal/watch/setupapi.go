package watch

import (
	"net/http"
	"os"
	"sync"

	"d2lod-bot/internal/gamecheck"
	"d2lod-bot/internal/plandata"
)

// The Setup page routes (read only, viewer listener): GET /api/setup/gamecheck says in plain words whether the game files
// are there and are 1.14d; GET /api/plans?class=X lists the vetted plans of any class for the new-hero form. Both are
// local-app answers: they carry no path, token or user name.

const (
	SetupGameCheckRoute = "/api/setup/gamecheck"
	PlansRoute          = "/api/plans"

	GameCheckSchema = "watch.setup.gamecheck/1"
	PlansSchema     = "watch.setup.plans/1"
)

// SetupAPI holds the one late-bound input of the routes: where the game folder is.
type SetupAPI struct {
	mu  sync.Mutex
	dir func() string
}

func NewSetupAPI() *SetupAPI { return &SetupAPI{} }

// BindGameDir sets the folder the check reads (the lab data dir or the configured Diablo II path); "" means none is set.
func (a *SetupAPI) BindGameDir(f func() string) { a.mu.Lock(); a.dir = f; a.mu.Unlock() }

func (a *SetupAPI) gameDir() string {
	a.mu.Lock()
	f := a.dir
	a.mu.Unlock()
	if f == nil {
		return ""
	}
	return f()
}

// GameCheckView is the reply of /api/setup/gamecheck.
type GameCheckView struct {
	Schema string `json:"schema"`
	// Installed: a readable game folder is configured and holds Diablo II archives.
	Installed bool `json:"installed"`
	// Ready: the files are complete and the version is 1.14d or could not be refuted.
	Ready bool `json:"ready"`
	gamecheck.Report
}

// GameCheckHandler serves GET /api/setup/gamecheck.
func (a *SetupAPI) GameCheckHandler() http.Handler {
	return readOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, a.gameCheck())
	}))
}

func (a *SetupAPI) gameCheck() GameCheckView {
	dir := a.gameDir()
	var rep gamecheck.Report
	if dir == "" {
		rep = gamecheck.Report{Version: "unverified", Verdict: gamecheck.VerdictNoFolder, Problems: []gamecheck.Problem{},
			Summary: "No Diablo II folder is set up yet.",
			Fix:     "Set the folder of your classic Diablo II 1.14d install (the one with the .mpq files)."}
	} else if t, err := gamecheck.LoadTables(); err != nil {
		rep = gamecheck.Report{Version: "unverified", Verdict: gamecheck.VerdictUnconfirmed, Problems: []gamecheck.Problem{},
			Summary: "The game files could not be checked.", Fix: "Update the app."}
	} else {
		rep = gamecheck.Check(os.DirFS(dir), t)
	}
	return GameCheckView{Schema: GameCheckSchema, Installed: rep.Found, Ready: rep.Ready(), Report: rep}
}

// PlanView is one vetted plan of the catalogue.
type PlanView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Class     string `json:"class"`
	Identity  string `json:"identity"`
	PlayStyle string `json:"playStyle"` // one plain line on how the hero fights; empty when not written
	Proof     string `json:"proof"`     // empty until a rating comes from a measured scenario
}

// PlansView is the reply of /api/plans.
type PlansView struct {
	Schema string     `json:"schema"`
	Class  string     `json:"class"`
	Plans  []PlanView `json:"plans"`
}

// planProof is the catalogue's proof line: empty until a rating is measured (same words as heroplan14001's ProofLine).
func planProof(b *plandata.Build) string {
	for _, r := range b.Ratings {
		if r.Source == plandata.SourceMeasured {
			return "Measured on played heroes."
		}
	}
	return ""
}

// PlansHandler serves GET /api/plans?class=Sorceress. An unknown class is a 400 that names it (no fallback class).
func (a *SetupAPI) PlansHandler() http.Handler {
	return readOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		class := r.URL.Query().Get("class")
		if class == "" {
			writeJSON(w, http.StatusBadRequest, policyReply{Code: "class", Error: "send ?class=<class name>"})
			return
		}
		cat, err := plandata.Catalog()
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, policyReply{Code: "off", Error: "the plan catalogue is not available"})
			return
		}
		bs, err := cat.ForClass(class)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, policyReply{Code: "bad_class", Error: "there is no class named " + class})
			return
		}
		v := PlansView{Schema: PlansSchema, Class: bs0class(bs, class), Plans: []PlanView{}}
		for _, b := range bs {
			v.Plans = append(v.Plans, PlanView{ID: b.ID, Name: b.Name, Class: b.Class, Identity: b.Identity, PlayStyle: b.PlayStyle, Proof: planProof(b)})
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, v)
	}))
}

func bs0class(bs []*plandata.Build, asked string) string {
	if len(bs) > 0 {
		return bs[0].Class
	}
	return asked
}
