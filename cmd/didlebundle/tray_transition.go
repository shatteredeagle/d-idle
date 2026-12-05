package main

import (
	"runtime"
	"sync"
	"time"
)

// What the tray shows between a click and the new state (card trayquit; docs/tray-model.md). The owner clicks Start or Stop,
// the tray says "Starting..." or "Stopping..." at once, refreshes every 500 ms and stops doing so when the status has
// reached the wanted state or after 30 seconds, whichever is first. Pure logic with an injected clock; the platforms only
// ask for the interval.

const (
	pendStart = "start"
	pendStop  = "stop"

	traySettleEvery = 500 * time.Millisecond
	traySettleMax   = 30 * time.Second
	trayQuitWait    = 15 * time.Second
	trayStopFailed  = "Could not stop d.idle. Open the logs folder"
)

// pendingKind names the transition an argv starts, "" for any other command.
func pendingKind(argv []string) string {
	switch {
	case len(argv) == 1 && argv[0] == "--background":
		return pendStart
	case len(argv) == 1 && argv[0] == "stop":
		return pendStop
	}
	return ""
}

// settled: the status is where the transition was going.
func settled(kind string, s Status) bool {
	switch kind {
	case pendStart:
		return s.Running && s.Level != lvStarting
	case pendStop:
		return !s.Running && s.Level != lvStopping
	}
	return true
}

// transition is the owner's last Start or Stop until it settles.
type transition struct {
	mu    sync.Mutex
	kind  string
	since time.Time
	note  string
}

func (t *transition) begin(kind string, now time.Time) {
	if kind == "" {
		return
	}
	t.mu.Lock()
	t.kind, t.since, t.note = kind, now, ""
	t.mu.Unlock()
}

func (t *transition) clear(kind string) {
	t.mu.Lock()
	if t.kind == kind {
		t.kind = ""
	}
	t.mu.Unlock()
}

func (t *transition) setNote(n string) {
	t.mu.Lock()
	t.note = n
	t.mu.Unlock()
}

// current returns the pending kind and the note for this status and time; a settled or expired transition is dropped here.
func (t *transition) current(s Status, now time.Time) (kind, note string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.kind != "" && (settled(t.kind, s) || now.Sub(t.since) >= traySettleMax) {
		t.kind = ""
	}
	if t.note != "" && !s.Running && s.Level != lvStopping { // the stop did finish after all
		t.note = ""
	}
	return t.kind, t.note
}

// interval is how long to wait before the next status read.
func (t *transition) interval(s Status, now time.Time) time.Duration {
	if k, _ := t.current(s, now); k != "" {
		return traySettleEvery
	}
	return trayPoll
}

// withPending is the model while a transition runs: the status line says what is going on, Start, Stop and the dashboard
// are off (a second click would only queue), the icon is the busy one. Quit stays on.
func (m TrayModel) withPending(kind string) TrayModel {
	if kind != pendStart && kind != pendStop {
		return m
	}
	word, tip := "Starting...", "d.idle: starting"
	if kind == pendStop {
		word, tip = "Stopping...", "d.idle: stopping"
	}
	out := m
	out.Items = append([]ModelItem(nil), m.Items...)
	for i := range out.Items {
		switch out.Items[i].ID {
		case mStatus:
			out.Items[i].Label = word
		case mStart, mStop, mOpen:
			out.Items[i].Enabled = false
		}
	}
	out.State.Icon, out.State.Status, out.State.Tooltip = iconBusy, "Active", tip
	out.Activate = nil
	return out
}

// withNote replaces the status line with a short message of the tray itself (a stop that did not complete).
func (m TrayModel) withNote(note string) TrayModel {
	if note == "" {
		return m
	}
	out := m
	out.Items = append([]ModelItem(nil), m.Items...)
	for i := range out.Items {
		if out.Items[i].ID == mStatus {
			out.Items[i].Label = note
		}
	}
	out.State.Icon, out.State.Status, out.State.Tooltip = iconError, "NeedsAttention", clip("d.idle: "+note, trayTipMax)
	return out
}

// Model is what the tray draws now: the status files, plus the pending transition and any note.
func (a *trayApp) Model() TrayModel {
	s := a.D.status(a.Data)
	a.setLast(s)
	return a.decorate(buildModel(s, firstNonEmpty(a.D.GOOS, runtime.GOOS), a.D.autostartInfo(a.Data)), s)
}

func (a *trayApp) decorate(m TrayModel, s Status) TrayModel {
	kind, note := a.tr.current(s, a.D.clock())
	return m.withPending(kind).withNote(note)
}

// Interval is the wait before the next poll: 500 ms while a transition settles, else trayPoll.
func (a *trayApp) Interval() time.Duration { return a.tr.interval(a.lastStatus(), a.D.clock()) }

func (a *trayApp) begin(kind string)        { a.tr.begin(kind, a.D.clock()) }
func (a *trayApp) clearPending(kind string) { a.tr.clear(kind) }
func (a *trayApp) setNote(n string)         { a.tr.setNote(n) }

// State is the icon's side with the pending transition and note applied (the Windows tray draws only this).
func (a *trayApp) State(s Status) ModelState {
	kind, note := a.tr.current(s, a.D.clock())
	m := TrayModel{State: ModelState{Level: s.Level, Icon: iconFor(s.Level), Status: sniStatus(s.Level), Tooltip: trayTip(s)}}
	return m.withPending(kind).withNote(note).State
}

func (a *trayApp) setLast(s Status) { a.lastMu.Lock(); a.last = s; a.lastMu.Unlock() }
func (a *trayApp) lastStatus() Status {
	a.lastMu.Lock()
	defer a.lastMu.Unlock()
	return a.last
}
