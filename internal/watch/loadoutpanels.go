package watch

import (
	"encoding/json"
	"errors"
	"net/http"

	"d2lod-bot/internal/loadout"
)

// The Loadout tab's three panels (cards loadoutpreview, loadoutadvisor, loadoutsurvival; wireframe v2, user
// 2026-11-29). Preview and advisor notes read the edited list and change nothing: POST /api/loadout/preview is served on
// the viewer like a GET (JSON only, a body cap), GET gives the situations. The advisor setting and the survival choice
// are writes: PUT on the answer listener with the gates every control write has. Each desk is optional: an older bot
// binds none and every route answers 503 "off", and the page keeps working without the panels.

const (
	LoadoutPreviewRoute  = "/api/loadout/preview"
	LoadoutAdvisorRoute  = "/api/loadout/advisor"
	LoadoutSurvivalRoute = "/api/loadout/survival"

	LoadoutPreviewSchema  = "watch.loadoutpreview/1"
	LoadoutAdvisorSchema  = "watch.loadoutadvisor/1"
	LoadoutSurvivalSchema = "watch.loadoutsurvival/1"
)

// ErrLoadoutOff answers 503 "off": the bot has no such desk (an older bot).
var ErrLoadoutOff = errors.New("loadout: not available on this bot")

// ErrLoadoutMeasured refuses a survival change in a measured run (gate, soak, baseline).
var ErrLoadoutMeasured = errors.New("loadout: a measured run keeps its settings")

// LoadoutPreviewDesk is the preview (the loadout desk may implement it). file is the edited didle.loadout/1 list.
type LoadoutPreviewDesk interface {
	Preview(file []byte, preset string, tweaks map[string]string) (LoadoutPreviewView, error)
}

// LoadoutAdvisorDesk keeps the account's advisor setting and the hero's dismissed notes.
type LoadoutAdvisorDesk interface {
	Advisor() (LoadoutAdvisorView, error)
	SetAdvisor(c LoadoutAdvisorChange) (LoadoutAdvisorView, error)
}

// LoadoutSurvivalDesk keeps the hero's survival choice.
type LoadoutSurvivalDesk interface {
	Survival() (LoadoutSurvivalView, error)
	PutSurvival(rev string, c loadout.SurvivalChoice) (LoadoutSurvivalView, error)
}

// LoadoutSituations is GET /api/loadout/preview: the dropdowns and presets of the preview.
type LoadoutSituations struct {
	Schema  string              `json:"schema"`
	Intro   string              `json:"intro"`
	Tweaks  []loadout.Tweak     `json:"tweaks"`
	Presets []loadout.SitPreset `json:"presets"`
}

// LoadoutPreviewView answers a preview: the lanes of the edited list, the picks of the saved list beside them, and
// the advisor notes about the edited list (the page shows them only when the setting is on).
type LoadoutPreviewView struct {
	Schema    string                `json:"schema"`
	Preset    string                `json:"preset"`
	Tweaks    map[string]string     `json:"tweaks"`
	Lanes     []loadout.PreviewLane `json:"lanes"`
	Cast      string                `json:"cast"` // "" is the plain attack
	Aura      string                `json:"aura"` // "" is no aura
	Approach  bool                  `json:"approach,omitempty"`
	SavedCast string                `json:"savedCast"`
	SavedAura string                `json:"savedAura"`
	Same      bool                  `json:"same"`
	Notes     []loadout.Advice      `json:"notes"`
}

// LoadoutAdvisorView is the advisor's state: the account setting, this hero's dismissed notes and whether Apply is
// earned (the unlock row; locked: the caption and the teaser of how it is earned).
type LoadoutAdvisorView struct {
	Schema    string   `json:"schema"`
	Show      bool     `json:"show"`
	Dismissed []string `json:"dismissed"`
	Apply     bool     `json:"apply"`
	Caption   string   `json:"caption,omitempty"`
	Teaser    string   `json:"teaser,omitempty"`
	// Price and Have are the gold price of a locked Apply and the stash balance, when the unlock is for sale (card uifighting; 0 = earned by
	// playing, no price). An older bot sends neither and the page says how it is earned.
	Price int64 `json:"price,omitempty"`
	Have  int64 `json:"have,omitempty"`
	// Amounts is whether choosing a word's amount is earned (unlock row loadout_amounts); AmountsTeaser says how while
	// it is not. An older bot sends neither and the page hides the amount choice (card loadoutamounts).
	Amounts       bool   `json:"amounts"`
	AmountsTeaser string `json:"amountsTeaser,omitempty"`
}

// LoadoutAdvisorChange is one PUT: turn the notes on or off, dismiss a note, or bring every dismissed note back.
type LoadoutAdvisorChange struct {
	Show    *bool  `json:"show,omitempty"`
	Dismiss string `json:"dismiss,omitempty"`
	Restore bool   `json:"restore,omitempty"`
}

// LoadoutSurvivalView is the hero's survival choice and the words to draw it (no knob, no number).
type LoadoutSurvivalView struct {
	Schema string                 `json:"schema"`
	Rev    string                 `json:"rev"`
	Choice loadout.SurvivalChoice `json:"choice"`
	Table  SurvivalWords          `json:"table"`
}

// SurvivalWords is the table as the page needs it: the knob names and the end values stay on the bot.
type SurvivalWords struct {
	Intro   string            `json:"intro"`
	Always  string            `json:"always"`
	Dials   []SurvivalDial    `json:"dials"`
	Custom  string            `json:"custom"`
	Sliders []SurvivalSlider  `json:"sliders"`
	Ends    []string          `json:"ends"`
	Read    map[string]string `json:"read"`
}

// SurvivalDial is a dial word with the stop it stands for.
type SurvivalDial struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Stop  int    `json:"stop"`
}

// SurvivalSlider is a slider's words.
type SurvivalSlider struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Stops  []string `json:"stops"`
	Sooner string   `json:"sooner"`
	Later  string   `json:"later"`
}

// SurvivalWordsOf drops the knob side of the table.
func SurvivalWordsOf(t *loadout.SurvivalTable) SurvivalWords {
	w := SurvivalWords{Intro: t.Intro, Always: t.Always, Custom: t.Custom, Ends: t.Ends, Read: t.Read}
	for _, d := range t.Dials {
		w.Dials = append(w.Dials, SurvivalDial{ID: d.ID, Label: d.Label, Stop: d.Stop})
	}
	for _, s := range t.Sliders {
		w.Sliders = append(w.Sliders, SurvivalSlider{ID: s.ID, Title: s.Title, Stops: s.Stops, Sooner: s.Sooner, Later: s.Later})
	}
	return w
}

// BindPanels binds the advisor and survival desks (either may be nil).
func (a *LoadoutAPI) BindPanels(adv LoadoutAdvisorDesk, surv LoadoutSurvivalDesk) {
	a.mu.Lock()
	a.adv, a.surv = adv, surv
	a.mu.Unlock()
}

func (a *LoadoutAPI) panels() (LoadoutPreviewDesk, LoadoutAdvisorDesk, LoadoutSurvivalDesk) {
	if a == nil {
		return nil, nil, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	p, _ := a.d.(LoadoutPreviewDesk)
	return p, a.adv, a.surv
}

func panelOff(w http.ResponseWriter, what string) {
	writeJSON(w, http.StatusServiceUnavailable, loadoutReply{Code: "off", Error: what + " is not available on this bot"})
}

// previewGet is GET /api/loadout/preview: the situations (data, no desk needed beyond the preview itself).
func (a *LoadoutAPI) previewGet(w http.ResponseWriter, _ *http.Request) {
	if p, _, _ := a.panels(); p == nil {
		panelOff(w, "the preview")
		return
	}
	t, err := loadout.ShippedPreview()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, loadoutReply{Code: "table", Error: "the preview table does not load"})
		return
	}
	writeJSON(w, http.StatusOK, LoadoutSituations{Schema: LoadoutPreviewSchema, Intro: t.Intro, Tweaks: t.Tweaks, Presets: t.Presets})
}

// previewPost is POST /api/loadout/preview {loadout, preset, tweaks}: read-only, on the viewer.
func (a *LoadoutAPI) previewPost(w http.ResponseWriter, r *http.Request) {
	b, ok := loadoutBody(w, r)
	if !ok {
		return
	}
	var in struct {
		Loadout json.RawMessage   `json:"loadout"`
		Preset  string            `json:"preset"`
		Tweaks  map[string]string `json:"tweaks"`
	}
	if !loadoutDecode(w, b, &in) {
		return
	}
	p, _, _ := a.panels()
	if p == nil {
		panelOff(w, "the preview")
		return
	}
	if len(in.Loadout) == 0 {
		writeJSON(w, http.StatusBadRequest, loadoutReply{Code: "body", Error: "send {\"loadout\": {...}, \"preset\": \"...\"}"})
		return
	}
	v, err := p.Preview(in.Loadout, in.Preset, in.Tweaks)
	if err != nil {
		panelFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (a *LoadoutAPI) advisorGet(w http.ResponseWriter, _ *http.Request) {
	_, d, _ := a.panels()
	if d == nil {
		panelOff(w, "the advisor")
		return
	}
	v, err := d.Advisor()
	if err != nil {
		panelFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (a *LoadoutAPI) survivalGet(w http.ResponseWriter, _ *http.Request) {
	_, _, d := a.panels()
	if d == nil {
		panelOff(w, "survival")
		return
	}
	v, err := d.Survival()
	if err != nil {
		panelFail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// panelPut serves PUT /api/loadout/advisor and PUT /api/loadout/survival (the body is already through the gates).
func (a *LoadoutAPI) panelPut(w http.ResponseWriter, r *http.Request, b []byte) {
	_, adv, surv := a.panels()
	switch r.URL.Path {
	case LoadoutAdvisorRoute:
		var in LoadoutAdvisorChange
		if !loadoutDecode(w, b, &in) {
			return
		}
		if adv == nil {
			panelOff(w, "the advisor")
			return
		}
		v, err := adv.SetAdvisor(in)
		if err != nil {
			panelFail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, struct {
			OK   bool               `json:"ok"`
			View LoadoutAdvisorView `json:"view"`
		}{true, v})
	case LoadoutSurvivalRoute:
		var in struct {
			Rev    string `json:"rev"`
			Dial   string `json:"dial"`
			Base   string `json:"base"`
			Stops  []int  `json:"stops"`
			Schema string `json:"schema"`
		}
		if !loadoutDecode(w, b, &in) {
			return
		}
		if surv == nil {
			panelOff(w, "survival")
			return
		}
		v, err := surv.PutSurvival(in.Rev, loadout.SurvivalChoice{Schema: loadout.SurvivalChoiceSchema, Dial: in.Dial, Base: in.Base, Stops: in.Stops})
		if err != nil {
			panelFail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, struct {
			OK   bool                `json:"ok"`
			View LoadoutSurvivalView `json:"view"`
		}{true, v})
	}
}

// PanelError is a refused preview or advisor request with a stable code (an unknown situation, a note id).
type PanelError struct{ Code, Text string }

func (e *PanelError) Error() string { return "loadout: " + e.Text }

// panelFail maps the desks' errors to a status and a stable code; the loadout errors keep their own mapping.
func panelFail(w http.ResponseWriter, err error) {
	var (
		pe *PanelError
		se *loadout.SurvivalError
	)
	switch {
	case errors.As(err, &pe):
		writeJSON(w, http.StatusBadRequest, loadoutReply{Code: pe.Code, Error: pe.Text})
	case errors.As(err, &se):
		writeJSON(w, http.StatusBadRequest, loadoutReply{Code: se.Code, Error: se.Text})
	case errors.Is(err, ErrLoadoutOff):
		panelOff(w, "that")
	case errors.Is(err, ErrLoadoutMeasured):
		writeJSON(w, http.StatusConflict, loadoutReply{Code: "measured", Error: "a measured run keeps its settings"})
	default:
		loadoutFail(w, err)
	}
}

// loadoutBody is the viewer side's body check for the read-only POST: JSON only, the loadout body cap.
func loadoutBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if ct := r.Header.Get("Content-Type"); !jsonContent(ct) {
		writeJSON(w, http.StatusUnsupportedMediaType, loadoutReply{Code: "content-type", Error: "send application/json"})
		return nil, false
	}
	b, err := readCapped(r, loadoutMaxBody)
	if err != nil {
		writeJSON(w, http.StatusRequestEntityTooLarge, loadoutReply{Code: "body", Error: "the loadout is too large"})
		return nil, false
	}
	return b, true
}
