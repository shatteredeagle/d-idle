package watch

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"sync"

	"d2lod-bot/internal/loadout"
)

// The combat loadout routes (docs/design/combat-loadout-2026-11-28.md section 5.7, card loadoutwire; docs/loadout.md):
// GET /api/loadout on the viewer (schema watch.loadout/1), PUT /api/loadout and POST /api/loadout/undo on the answer
// listener with the gates every control write has (origin list, token, JSON only, a body cap). A write names the
// revision it was made against; a stale one is a 409. Late-bound: 503 "off" until the bot side exists.

const LoadoutSchema = "watch.loadout/1"

var (
	LoadoutRoutes = []string{"/api/loadout", "/watch/loadout", "/watch/loadout.js", "/watch/loadoutlanes.js", "/watch/loadout.css", "/watch/loadoutpanels.js",
		LoadoutWordsRoute, LoadoutPreviewRoute, LoadoutAdvisorRoute, LoadoutSurvivalRoute}
	LoadoutPutRoutes  = []string{"/api/loadout", LoadoutAdvisorRoute, LoadoutSurvivalRoute}
	LoadoutPostRoutes = []string{"/api/loadout/undo", LoadoutWordsRoute}
	loadoutMaxBody    = int64(16 << 10)
)

// LoadoutView is what the Loadout tab draws. Slots is the list the hero plays now in order (the own list, or the stage
// of the followed preset the hero is in); lanes are a property of each row. Tray is every skill the hero has.
type LoadoutView struct {
	Schema   string             `json:"schema"`
	Rev      string             `json:"rev"`   // revision of the stored file, "" when none is stored
	Saved    bool               `json:"saved"` // a file is stored (without one the hero follows its example)
	CanUndo  bool               `json:"canUndo"`
	Hero     string             `json:"hero"`
	Class    string             `json:"class"`
	Level    int                `json:"level"`
	Follow   string             `json:"follow"` // example, auto, preset:<id> or "" (own)
	Origin   string             `json:"origin"` // what the hero plays: example, preset, auto, own
	Editable bool               `json:"editable"`
	Ceiling  string             `json:"ceiling,omitempty"` // the plain line when the class cannot have an own list yet
	Slots    []LoadoutRow       `json:"slots"`
	Tray     []LoadoutSkill     `json:"tray"`
	Presets  []LoadoutPreset    `json:"presets"`
	Notes    []loadout.Note     `json:"notes,omitempty"`
	Problem  string             `json:"problem,omitempty"` // the stored file could not be played; the hero plays its example
	Survival string             `json:"survival"`          // the one plain line of what the hero always does to stay alive, whatever the list says
	Merc     *LoadoutMerc       `json:"merc,omitempty"`    // the hired mercenary as the desk read it; nil: not read yet (card fightmerc)
	Gear     *LoadoutGear       `json:"gear,omitempty"`    // weapon, armor and gear tier as the desk read them; nil: not read yet
	Summary  []string           `json:"summary"`           // how the hero fights, in sentences (loadoutSummary; card uifighting)
	Sealed   map[string]string  `json:"sealed,omitempty"`  // word -> its one-line meaning, for the tooltip of a sealed word
	Lanes    []LoadoutLaneLabel `json:"lanes"`
}

// LoadoutMerc is the mercenary line of the Fighting summary. None says the hero has none hired; a field left empty (or Alive nil) is
// not read and is left out of the sentence, never guessed.
type LoadoutMerc struct {
	None  bool   `json:"none,omitempty"`
	Name  string `json:"name,omitempty"`
	Type  string `json:"type,omitempty"`
	Level int    `json:"level,omitempty"`
	Alive *bool  `json:"alive,omitempty"`
}

// LoadoutGear is the gear line of the Fighting summary; empty fields are left out.
type LoadoutGear struct {
	Weapon string `json:"weapon,omitempty"`
	Armor  string `json:"armor,omitempty"`
	Tier   string `json:"tier,omitempty"`
}

// LoadoutRow is one slot as the tab shows it. State is usable, not-learned or unsupported; Sealed are the words of a
// preset row the player cannot edit yet (greyed with a dotted underline); When is the delivery-type default.
type LoadoutRow struct {
	Skill  string   `json:"skill"`
	Lane   string   `json:"lane"`
	Label  string   `json:"label"`
	State  string   `json:"state"`
	When   string   `json:"when"`
	Sealed []string `json:"sealed,omitempty"`
	Words  []string `json:"words,omitempty"` // an own slot's words (card wordsreveal; not active yet)
	// Amounts are the chosen amounts of those words, by word id (card loadoutamounts); a word not here has its default.
	Amounts map[string]int `json:"amounts,omitempty"`
}

// LoadoutSkill is one skill of the hero in the tray: usable (can be slotted), unsupported or passive.
type LoadoutSkill struct {
	Skill  string `json:"skill"`
	Points int    `json:"points"`
	State  string `json:"state"`
	Lane   string `json:"lane,omitempty"`
	Label  string `json:"label,omitempty"`
	When   string `json:"when,omitempty"`
}

// LoadoutPreset is one entry of the preset picker.
type LoadoutPreset struct {
	Follow string `json:"follow"`
	Label  string `json:"label"`
}

// LoadoutLaneLabel names a lane for the tab.
type LoadoutLaneLabel struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Hint  string `json:"hint"`
}

// LoadoutDesk is what the routes need from the bot side (cmd/d2bot/loadoutwire.go). Put takes the revision the
// player was looking at and the file; errors are *loadout.Error, LoadoutConflict, ErrLoadoutCeiling,
// ErrLoadoutNotReady, ErrLoadoutNoUndo or another error.
type LoadoutDesk interface {
	View() (LoadoutView, error)
	Put(rev string, file []byte) (LoadoutView, error)
	Undo(rev string) (LoadoutView, error)
}

var (
	ErrLoadoutNotReady = errors.New("loadout: the hero is not in a game yet")
	ErrLoadoutNoUndo   = errors.New("loadout: nothing to undo")
	ErrLoadoutCeiling  = errors.New("loadout: your hero follows its example for now")
)

// LoadoutConflict is a write made against an older revision.
type LoadoutConflict struct{ Rev string }

func (c LoadoutConflict) Error() string { return "loadout: the loadout changed since you loaded it" }

// LoadoutAPI holds the desk once it exists.
type LoadoutAPI struct {
	mu sync.Mutex
	d  LoadoutDesk
	w  LoadoutWordsDesk // the account's words (loadoutwordsapi.go); nil answers 503 "off"
	// the panels (loadoutpanels.go); nil answers 503 "off"
	adv  LoadoutAdvisorDesk
	surv LoadoutSurvivalDesk
}

func NewLoadoutAPI() *LoadoutAPI { return &LoadoutAPI{} }

func (a *LoadoutAPI) Bind(d LoadoutDesk) { a.mu.Lock(); a.d = d; a.mu.Unlock() }

// Desk is the bound desk (nil none), for a wrapper that adds to it.
func (a *LoadoutAPI) Desk() LoadoutDesk { return a.desk() }

func (a *LoadoutAPI) desk() LoadoutDesk {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.d
}

type loadoutReply struct {
	OK       bool              `json:"ok"`
	Code     string            `json:"code,omitempty"`
	Error    string            `json:"error,omitempty"`
	Rev      string            `json:"rev,omitempty"`
	Problems []loadout.Problem `json:"problems,omitempty"`
	View     *LoadoutView      `json:"view,omitempty"`
}

// Handler serves the viewer routes: the page, its two assets and GET /api/loadout.
func (a *LoadoutAPI) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/api/loadout", func(w http.ResponseWriter, r *http.Request) {
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, loadoutReply{Code: "off", Error: "the loadout is not available on this bot"})
			return
		}
		v, err := d.View()
		if err != nil {
			loadoutFail(w, err)
			return
		}
		writeJSON(w, 200, withSummary(v))
	})
	m.HandleFunc(LoadoutWordsRoute, a.wordsGet)
	m.HandleFunc(LoadoutPreviewRoute, a.previewGet)
	m.HandleFunc(LoadoutAdvisorRoute, a.advisorGet)
	m.HandleFunc(LoadoutSurvivalRoute, a.survivalGet)
	mountLoadoutPage(m)
	ro := readOnly(m)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == LoadoutPreviewRoute && r.Method == http.MethodPost { // reads the edited list, changes nothing
			a.previewPost(w, r)
			return
		}
		ro.ServeHTTP(w, r)
	})
}

// PutHandler serves PUT /api/loadout (body {"rev": "...", "loadout": {didle.loadout/1}}).
func (a *LoadoutAPI) PutHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := loadoutGate(o, http.MethodPut, w, r)
		if !ok {
			return
		}
		if r.URL.Path != "/api/loadout" {
			a.panelPut(w, r, b)
			return
		}
		var in struct {
			Rev     string          `json:"rev"`
			Loadout json.RawMessage `json:"loadout"`
		}
		if loadoutDecode(w, b, &in) && a.ready(w) {
			if len(in.Loadout) == 0 {
				writeJSON(w, http.StatusBadRequest, loadoutReply{Code: "body", Error: "send {\"rev\": \"...\", \"loadout\": {...}}"})
				return
			}
			v, err := a.desk().Put(in.Rev, in.Loadout)
			loadoutDone(w, v, err)
		}
	})
}

// PostHandler serves POST /api/loadout/undo (body {"rev": "..."}): back to the previous file, one step.
func (a *LoadoutAPI) PostHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := loadoutGate(o, http.MethodPost, w, r)
		if !ok {
			return
		}
		if r.URL.Path == LoadoutWordsRoute {
			a.wordsPost(w, r, b)
			return
		}
		var in struct {
			Rev string `json:"rev"`
		}
		if loadoutDecode(w, b, &in) && a.ready(w) {
			v, err := a.desk().Undo(in.Rev)
			loadoutDone(w, v, err)
		}
	})
}

func (a *LoadoutAPI) ready(w http.ResponseWriter) bool {
	if a.desk() == nil {
		writeJSON(w, http.StatusServiceUnavailable, loadoutReply{Code: "off", Error: "the loadout is not available on this bot"})
		return false
	}
	return true
}

func loadoutDecode(w http.ResponseWriter, b []byte, v any) bool {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.More() {
		writeJSON(w, http.StatusBadRequest, loadoutReply{Code: "body", Error: "body must be one JSON object with known fields"})
		return false
	}
	return true
}

func loadoutDone(w http.ResponseWriter, v LoadoutView, err error) {
	if err != nil {
		loadoutFail(w, err)
		return
	}
	v = withSummary(v)
	writeJSON(w, 200, loadoutReply{OK: true, Rev: v.Rev, View: &v})
}

// loadoutFail maps the desk's errors to a status and a stable code.
func loadoutFail(w http.ResponseWriter, err error) {
	var (
		le *loadout.Error
		cf LoadoutConflict
	)
	switch {
	case errors.As(err, &le):
		writeJSON(w, http.StatusBadRequest, loadoutReply{Code: "invalid", Error: "the loadout has problems", Problems: le.Problems})
	case errors.As(err, &cf):
		writeJSON(w, http.StatusConflict, loadoutReply{Code: "conflict", Error: cf.Error(), Rev: cf.Rev})
	case errors.Is(err, ErrLoadoutNoUndo):
		writeJSON(w, http.StatusConflict, loadoutReply{Code: "no-undo", Error: "nothing to undo"})
	case errors.Is(err, ErrLoadoutCeiling):
		writeJSON(w, http.StatusConflict, loadoutReply{Code: "ceiling", Error: "your hero follows its example for now"})
	case errors.Is(err, ErrLoadoutNotReady):
		writeJSON(w, http.StatusServiceUnavailable, loadoutReply{Code: "not-ready", Error: "the hero is not in a game yet"})
	default:
		writeJSON(w, http.StatusInternalServerError, loadoutReply{Code: "save", Error: "could not complete that"})
	}
}

// loadoutGate runs the gates every control write shares (CORS preflight, method, origin, token, JSON, body size) and
// returns the body, or ok=false after answering.
func loadoutGate(o AnswerOptions, method string, w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	origin := r.Header.Get("Origin")
	allowed := origin != "" && containsStr(o.Origins, origin)
	if allowed {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Vary", "Origin")
	}
	fail := func(code int, c, msg string) { writeJSON(w, code, loadoutReply{Code: c, Error: msg}) }
	switch {
	case r.Method == http.MethodOptions && allowed:
		w.Header().Set("Access-Control-Allow-Methods", method)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.WriteHeader(http.StatusNoContent)
		return nil, false
	case r.Method != method:
		w.Header().Set("Allow", method+", OPTIONS")
		fail(http.StatusMethodNotAllowed, "method", method+" only")
		return nil, false
	case origin != "" && !allowed:
		fail(http.StatusForbidden, "origin", "origin not allowed")
		return nil, false
	case !o.tokenOK(r):
		fail(http.StatusUnauthorized, "token", "unauthorized")
		return nil, false
	}
	if !jsonContent(r.Header.Get("Content-Type")) {
		fail(http.StatusUnsupportedMediaType, "content-type", "send application/json")
		return nil, false
	}
	b, err := readCapped(r, loadoutMaxBody)
	if err != nil {
		fail(http.StatusRequestEntityTooLarge, "body", "the loadout is too large")
		return nil, false
	}
	return b, true
}

func jsonContent(ct string) bool {
	mt, _, err := mime.ParseMediaType(ct)
	return err == nil && mt == "application/json"
}

// readCapped reads the body; one byte over max is an error.
func readCapped(r *http.Request, max int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r.Body, max+1))
	if err == nil && int64(len(b)) > max {
		err = errors.New("body too large")
	}
	return b, err
}
