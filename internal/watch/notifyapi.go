package watch

import (
	"net/http"
	"sync"
)

// The notify toggles (card notifyapi, owner decision 2026-12-22: hero-died, needs-attention and vault-full all default
// ON). GET /api/notify on the viewer lists the three events with their on/off value, POST /api/notify {kind, on} on
// the answer listener sets one. The desk is late-bound like the labels desk: it persists the values (the launcher's
// didle.json "notify" object, card notifyship) and supplies the stored values; a kind it has no value for reads as
// ON here. Without a desk both methods answer 503 "off".

const NotifyRoute = "/api/notify"

// NotifyEvent is one toggleable event. The three below are the whole set; the list only grows.
type NotifyEvent struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	On    bool   `json:"on"`
}

// NotifyEventsView is the reply of both methods (and of a refused POST, with Code and Error set).
type NotifyEventsView struct {
	OK     bool          `json:"ok"`
	Events []NotifyEvent `json:"events,omitempty"`
	Code   string        `json:"code,omitempty"`
	Error  string        `json:"error,omitempty"`
}

var notifyKinds = []struct{ id, label string }{
	{"hero-died", "The hero died"},
	{"needs-attention", "The hero has a question or a task for you"},
	{"vault-full", "The vault is full"},
}

// NotifyDesk is what the route needs from the persistence side. Events returns the stored value per kind (a missing
// kind means the default, ON); SetEvent stores one value for one of the kinds above.
type NotifyDesk interface {
	Events() map[string]bool
	SetEvent(kind string, on bool) error
}

// NotifyAPI holds the desk once it exists.
type NotifyAPI struct {
	mu sync.Mutex
	d  NotifyDesk
}

func NewNotifyAPI() *NotifyAPI { return &NotifyAPI{} }

func (a *NotifyAPI) Bind(d NotifyDesk) { a.mu.Lock(); a.d = d; a.mu.Unlock() }

func (a *NotifyAPI) desk() NotifyDesk { a.mu.Lock(); defer a.mu.Unlock(); return a.d }

func notifyEventsOf(d NotifyDesk) NotifyEventsView {
	stored := d.Events()
	v := NotifyEventsView{OK: true}
	for _, k := range notifyKinds {
		on, ok := stored[k.id]
		v.Events = append(v.Events, NotifyEvent{ID: k.id, Label: k.label, On: !ok || on})
	}
	return v
}

var notifyOff = NotifyEventsView{Code: "off", Error: "notification settings are not available"}

// Handler serves the viewer GET.
func (a *NotifyAPI) Handler() http.Handler {
	return readOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, notifyOff)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, notifyEventsOf(d))
	}))
}

// PostHandler serves POST /api/notify {kind, on}; both fields are required and kind must be one of the three.
func (a *NotifyAPI) PostHandler(o AnswerOptions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Kind string `json:"kind"`
			On   *bool  `json:"on"`
		}
		if !policyGate(o, w, r, &b) {
			return
		}
		known := false
		for _, k := range notifyKinds {
			known = known || k.id == b.Kind
		}
		if !known || b.On == nil {
			writeJSON(w, http.StatusBadRequest, NotifyEventsView{Code: "body", Error: "send kind (hero-died, needs-attention or vault-full) and on (true or false)"})
			return
		}
		d := a.desk()
		if d == nil {
			writeJSON(w, http.StatusServiceUnavailable, notifyOff)
			return
		}
		if err := d.SetEvent(b.Kind, *b.On); err != nil {
			writeJSON(w, http.StatusInternalServerError, NotifyEventsView{Code: "save", Error: err.Error()})
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, notifyEventsOf(d))
	})
}
