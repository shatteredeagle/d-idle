package watch

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"d2lod-bot/internal/automation"
)

// The Automation section of the options (ADR 0036 item 5, docs/automation-unlocks.md): GET /api/automation on the viewer lists
// every earned automation, locked with its progress or unlocked with the hero's switch; POST /api/automation/switch
// {"id","on"} on the answer listener flips one switch of an unlocked automation. A locked one answers 409 "locked".

// AutomationRoutes are the viewer GET routes (the strings table is served beside the page's script).
var AutomationRoutes = []string{"/api/automation", "/watch/automation.json"}

// AutomationPostRoutes are the answer listener routes.
var AutomationPostRoutes = []string{"/api/automation/switch"}

// AutomationDesk is what the routes need from the unlock state of the hero (automation.Gate implements it).
type AutomationDesk interface {
	Statuses() []automation.Status
	SetSwitch(id string, on bool) (bool, error)
}

type automationView struct {
	Automations []automation.Status `json:"automations"`
	Dev         bool                `json:"dev,omitempty"`
}

// AutomationHandler serves the GET routes.
func AutomationHandler(d AutomationDesk) http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/api/automation", func(w http.ResponseWriter, r *http.Request) {
		v := automationView{Automations: d.Statuses()}
		for _, s := range v.Automations {
			if s.Scope == automation.ScopeDev {
				v.Dev = true
			}
		}
		writeJSON(w, 200, v)
	})
	m.HandleFunc("/watch/automation.json", func(w http.ResponseWriter, r *http.Request) {
		b, err := webFS.ReadFile("web/automation.json")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(b)
	})
	return readOnly(m)
}

// AutomationAnswerHandler serves the POST with the token and origin rules of the other writes.
func AutomationAnswerHandler(d AutomationDesk, o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := origin != "" && containsStr(o.Origins, origin)
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}
		fail := func(code int, c, msg string) { writeJSON(w, code, policyReply{Code: c, Error: msg}) }
		switch {
		case r.Method == http.MethodOptions && allowed:
			w.Header().Set("Access-Control-Allow-Methods", "POST")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.WriteHeader(http.StatusNoContent)
			return
		case r.Method != http.MethodPost:
			w.Header().Set("Allow", "POST, OPTIONS")
			fail(http.StatusMethodNotAllowed, "method", "POST only")
			return
		case origin != "" && !allowed:
			fail(http.StatusForbidden, "origin", "origin not allowed")
			return
		case !o.tokenOK(r):
			fail(http.StatusUnauthorized, "token", "unauthorized")
			return
		case !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json"):
			fail(http.StatusUnsupportedMediaType, "content-type", "send application/json")
			return
		}
		var b struct {
			ID string `json:"id"`
			On *bool  `json:"on"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, maxBody+1))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&b); err != nil || dec.More() || b.ID == "" || b.On == nil {
			fail(http.StatusBadRequest, "body", "send {\"id\": \"...\", \"on\": true or false}")
			return
		}
		ok, err := d.SetSwitch(b.ID, *b.On)
		switch {
		case err != nil:
			fail(http.StatusInternalServerError, "save", "the switch could not be saved")
		case !ok:
			fail(http.StatusConflict, "locked", "this automation is still locked or unknown")
		default:
			writeJSON(w, 200, map[string]any{"ok": true, "automations": d.Statuses()})
		}
	})
}
