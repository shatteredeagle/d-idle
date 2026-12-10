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
	if on {
		obj["update_check"] = json.RawMessage("true")
	} else {
		delete(obj, "update_check") // absent means off, as the launcher writes it (omitempty)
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
