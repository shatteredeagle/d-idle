package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"
)

// data/state.json and data/last-exit.json: the contract a status command, a tray or a script reads (docs/standalone-bundle.md,
// "Status and stop"). Neither file ever holds the dashboard token.
const (
	stateSchema    = 2
	lastExitSchema = 1
	// HeartbeatEvery is how often the running launcher rewrites state.json; a reader calls a launcher whose pid is alive
	// but whose heartbeat is older than HeartbeatStale unresponsive.
	HeartbeatEvery = 5 * time.Second
	HeartbeatStale = 30 * time.Second
)

// Launcher states written by the launcher itself.
const (
	stStarting = "starting"
	stRunning  = "running"
	stStopping = "stopping"
)

// stateDoc is state.json. Schema 1 (no "schema" key) had pid, dashboard, ports and started only; those keys keep
// their names. Hero, Attention and Update are reserved for the launcher's dashboard probe (a later slice) and are
// left out until it exists.
type stateDoc struct {
	Schema    int    `json:"schema,omitempty"`
	State     string `json:"state,omitempty"`
	PID       int    `json:"pid"`
	Dashboard string `json:"dashboard"`
	Ports     Ports  `json:"ports"`
	Started   string `json:"started"`
	Updated   string `json:"updated,omitempty"` // heartbeat, RFC 3339 UTC
	Version   string `json:"version,omitempty"`
	Data      string `json:"data,omitempty"`
	Game      string `json:"game,omitempty"` // game folder verdict (ok, wrong-version, ...)
	Hero      string `json:"hero,omitempty"` // progress, stall, recovery, death
	Attention int    `json:"attention,omitempty"`
	// AttentionItems names each open row behind Attention (additive, same schema).
	AttentionItems []AttentionItem `json:"attention_items,omitempty"`
	Update         string          `json:"update,omitempty"` // "ready" when a staged update waits
}

// lastExit is last-exit.json, written by the launcher on every exit that gets as far as the lock.
type lastExit struct {
	Schema  int    `json:"schema"`
	Time    string `json:"time"`
	Code    int    `json:"code"`
	Reason  string `json:"reason"`
	PID     int    `json:"pid"`
	Version string `json:"version,omitempty"`
	Logs    string `json:"logs,omitempty"` // folder with the per-process logs (the tail is the reason in most crashes)
}

func writeJSONAtomic(file string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return retrySharing(func() error { return os.Rename(tmp, file) })
}

// Windows refuses to rename over a file a reader has open, and refuses to open one that is being renamed over
// ("being used by another process"). The heartbeat rewrites state.json while `didle status` and the tray read it, so
// both sides retry for a moment; without it status reported a false "crashed: state.json is unreadable" (found by
// the wintests unit run on Windows). Other systems get the plain call: their errors are real.
var sharingTries = func() int {
	if runtime.GOOS == "windows" {
		return 20
	}
	return 1
}()

const sharingWait = 10 * time.Millisecond

// retrySharing calls fn up to sharingTries times while it fails with an error that is not "does not exist".
func retrySharing(fn func() error) error {
	err := fn()
	for i := 1; i < sharingTries && err != nil && !missing(err); i++ {
		time.Sleep(sharingWait)
		err = fn()
	}
	return err
}

func readFileSharing(file string) (b []byte, err error) {
	err = retrySharing(func() error { b, err = os.ReadFile(file); return err })
	return b, err
}

// readState returns os.ErrNotExist-wrapping errors for a missing file and a plain error for unreadable JSON.
func readState(file string) (stateDoc, error) {
	var s stateDoc
	b, err := readFileSharing(file)
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, err
	}
	if s.Schema == 0 {
		s.Schema = 1
	}
	return s, nil
}

func readLastExit(file string) (lastExit, error) {
	var l lastExit
	b, err := readFileSharing(file)
	if err != nil {
		return l, err
	}
	return l, json.Unmarshal(b, &l)
}

func missing(err error) bool { return errors.Is(err, os.ErrNotExist) }

// stateKeeper owns state.json while the launcher runs. After close it never writes again, so a late heartbeat cannot
// bring the file back after the clean stop removed it.
type stateKeeper struct {
	mu     sync.Mutex
	file   string
	doc    stateDoc
	now    func() time.Time
	closed bool
}

func newStateKeeper(file string, doc stateDoc, now func() time.Time) *stateKeeper {
	doc.Schema = stateSchema
	if doc.State == "" {
		doc.State = stStarting
	}
	return &stateKeeper{file: file, doc: doc, now: now}
}

// write stamps the heartbeat and saves; a failure is not fatal (the next beat retries).
func (k *stateKeeper) write() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return
	}
	k.doc.Updated = k.now().UTC().Format(time.RFC3339)
	_ = writeJSONAtomic(k.file, k.doc)
}

// setState changes the launcher state and writes at once. A stopping launcher never goes back.
func (k *stateKeeper) setState(s string) {
	k.mu.Lock()
	if k.doc.State == stStopping || k.doc.State == s {
		k.mu.Unlock()
		return
	}
	k.doc.State = s
	k.mu.Unlock()
	k.write()
}

// close stops further writes and removes the file.
func (k *stateKeeper) close() {
	k.mu.Lock()
	k.closed = true
	k.mu.Unlock()
	_ = os.Remove(k.file)
}

func writeLastExit(dataDir string, l lastExit) error {
	l.Schema = lastExitSchema
	return writeJSONAtomic(filepath.Join(dataDir, "last-exit.json"), l)
}

// setProbe records what the dashboard probe saw (monitor.go); it writes only when something changed, the heartbeat
// carries the rest.
func (k *stateKeeper) setProbe(hero string, items []AttentionItem, update string) {
	k.mu.Lock()
	changed := k.doc.Hero != hero || !slices.Equal(k.doc.AttentionItems, items) || k.doc.Update != update
	k.doc.Hero, k.doc.Attention, k.doc.AttentionItems, k.doc.Update = hero, len(items), items, update
	k.mu.Unlock()
	if changed {
		k.write()
	}
}

// AttentionItem is one thing the player has to do: a question, a stuck hero, a blocked quest step. Hint is the
// one-line next step the dashboard shows under the text.
type AttentionItem struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Hint string `json:"hint,omitempty"`
}
