package didleupdate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// The opt-in automatic check (update_check in data/didle.json, default off) runs at most once a day (design
// docs/design/update-path-2026-12-08.md, D3). The time of the last automatic check lives in
// data/update/auto_check.json. A click on "Check now" is consent of its own: it neither reads nor moves this stamp.

// AutoCheckEvery is the minimum gap between two automatic checks.
const AutoCheckEvery = 24 * time.Hour

const autoCheckFile = "auto_check.json"

type autoCheckStamp struct {
	At time.Time `json:"at"`
}

// AutoCheckTake reports whether an automatic check may run now and, when it may, records the attempt (a failed
// check counts: a flaky network must not turn "once a day" into "every start"). Every caller of an automatic
// check (the launcher's start line and the dashboard's start check) goes through it, so together they are one a day.
// A missing or damaged stamp means due; a stamp in the future (clock moved back) also means due.
func AutoCheckTake(dataDir string, now time.Time) bool {
	p := filepath.Join(dataDir, "update", autoCheckFile)
	var st autoCheckStamp
	if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &st) == nil {
		if d := now.Sub(st.At); d >= 0 && d < AutoCheckEvery {
			return false
		}
	}
	b, _ := json.Marshal(autoCheckStamp{At: now.UTC()})
	if os.MkdirAll(filepath.Dir(p), 0o755) == nil {
		tmp := p + ".tmp"
		if os.WriteFile(tmp, b, 0o644) == nil {
			os.Rename(tmp, p)
		}
	}
	return true
}

// SetUpdateCheck writes update_check into data/didle.json and leaves every other key as it was (the launcher owns
// the file; a running launcher reads it at its next start). An absent file is created with the key alone.
func SetUpdateCheck(dataDir string, on bool) error {
	return editDidleJSON(dataDir, func(obj map[string]json.RawMessage) error {
		if on {
			obj["update_check"] = json.RawMessage("true")
		} else {
			delete(obj, "update_check") // absent means off, as the launcher writes it (omitempty)
		}
		return nil
	})
}

// editDidleJSON reads data/didle.json as a raw object (an absent file is an empty one), lets edit change it and
// writes it back atomically, so every key the edit does not touch stays as it was.
func editDidleJSON(dataDir string, edit func(map[string]json.RawMessage) error) error {
	p := filepath.Join(dataDir, "didle.json")
	obj := map[string]json.RawMessage{}
	b, err := os.ReadFile(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	default:
		if err := json.Unmarshal(b, &obj); err != nil {
			return fmt.Errorf("%s is damaged: %v", p, err)
		}
	}
	if err := edit(obj); err != nil {
		return err
	}
	out, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(out, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// The notify object of didle.json ({"off": bool, "events": {kind: bool}}, the launcher's NotifyPrefs) is edited
// here so that the dashboard process (internal/watch.NotifyDesk) and `didle notify` share one writer.

type notifyObj struct {
	Off    bool            `json:"off,omitempty"`
	Events map[string]bool `json:"events,omitempty"`
}

// NotifyDesk implements internal/watch.NotifyDesk on data/didle.json. Events returns only the stored values (a
// missing kind is the default, ON, for the caller); the master switch "off" reads as every stored kind off.
type NotifyDesk struct {
	DataDir string
	Kinds   []string // the kinds Events reports when the master switch is off
}

// notifyKinds are the kinds data/didle.json knows (the launcher's NoticeKinds); the master switch reads as all off.
var notifyKinds = []string{"crash", "update-ready", "hero-died", "needs-attention", "vault-full", "game-files"}

// NewNotifyDesk is the desk for GET/POST /api/notify (it satisfies internal/watch.NotifyDesk). didleJSONPath is the
// path of data/didle.json (the launcher's file; the desk reads and edits its directory's didle.json, so pass
// filepath.Join(dataDir, "didle.json")). cmd/d2bot binds it, so the bot and `didle notify` share one writer.
func NewNotifyDesk(didleJSONPath string) NotifyDesk {
	return NotifyDesk{DataDir: filepath.Dir(didleJSONPath), Kinds: notifyKinds}
}

func (d NotifyDesk) Events() map[string]bool {
	out := map[string]bool{}
	b, err := os.ReadFile(filepath.Join(d.DataDir, "didle.json"))
	if err != nil {
		return out
	}
	var doc struct {
		Notify *notifyObj `json:"notify"`
	}
	if json.Unmarshal(b, &doc) != nil || doc.Notify == nil {
		return out
	}
	if doc.Notify.Off {
		for _, k := range d.Kinds {
			out[k] = false
		}
		return out
	}
	for k, v := range doc.Notify.Events {
		out[k] = v
	}
	return out
}

func (d NotifyDesk) SetEvent(kind string, on bool) error {
	known := len(d.Kinds) == 0
	for _, k := range d.Kinds {
		known = known || k == kind
	}
	if !known {
		return fmt.Errorf("%q is not a notification kind", kind)
	}
	return SetNotifyEvent(d.DataDir, kind, on)
}

// SetNotifyEvent stores one per-kind value in the notify object and clears the master switch, leaving every other
// key of didle.json as it was.
func SetNotifyEvent(dataDir, kind string, on bool) error {
	if kind == "" {
		return errors.New("notify kind is empty")
	}
	return editDidleJSON(dataDir, func(obj map[string]json.RawMessage) error {
		var n notifyObj
		if raw, ok := obj["notify"]; ok {
			if err := json.Unmarshal(raw, &n); err != nil {
				return fmt.Errorf("notify in didle.json is damaged: %v", err)
			}
		}
		if n.Events == nil {
			n.Events = map[string]bool{}
		}
		n.Events[kind] = on
		n.Off = false
		raw, err := json.Marshal(n)
		if err != nil {
			return err
		}
		obj["notify"] = raw
		return nil
	})
}
