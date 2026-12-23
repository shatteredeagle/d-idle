package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"d2lod-bot/internal/didleupdate"
)

// Desktop notifications from the launcher (slice didlebg of docs/research/tray-monitoring-plan-2026-12-02.md). No
// library: Linux runs notify-send when it is installed, macOS the menu bar helper (osascript when there is none), Windows a hidden PowerShell that shows a balloon tip. The
// launcher never waits for one (the process is started and reaped in the background), the same event is shown once
// (dedupe) and a burst is cut off (rate limit).

// NoticeKind is one thing the launcher can tell the user about. Add a row to add an event; the settings accept its ID.
type NoticeKind struct {
	ID      string
	Default bool   // on without any setting (user decision 2026-12-02: crash and update ready only)
	Wired   bool   // something in the launcher sends it today
	Desc    string // one line for `didle notify list`
}

var NoticeKinds = []NoticeKind{
	{"crash", true, true, "d.idle crashed or stopped unexpectedly"},
	{"update-ready", true, true, "an update is downloaded and waits to be applied"},
	{"hero-died", true, true, "the hero died"},
	{"needs-attention", true, true, "the hero has a question or a task for you"},
	{"vault-full", true, true, "the vault is full (nothing more fits in the stash)"},
	{"game-files", false, true, "the Diablo II folder is missing files or is not 1.14d"},
}

// retiredKinds are kinds an older didle.json may still name; they are ignored, not an error. None today: vault-full
// was retired 2026-12-03 and came back (default on, owner decision 2026-12-22) with the glance field vaultFull.
var retiredKinds = map[string]bool{}

func noticeKind(id string) (NoticeKind, bool) {
	for _, k := range NoticeKinds {
		if k.ID == id {
			return k, true
		}
	}
	return NoticeKind{}, false
}

func noticeIDs() string {
	var ids []string
	for _, k := range NoticeKinds {
		ids = append(ids, k.ID)
	}
	return strings.Join(ids, ", ")
}

// NotifyPrefs is the "notify" object of didle.json: Off silences everything, Events overrides a default per kind.
type NotifyPrefs struct {
	Off    bool            `json:"off,omitempty"`
	Events map[string]bool `json:"events,omitempty"`
}

// Enabled applies the master switch, then the per-kind override, then the kind's default. Unknown kinds are off.
func (p *NotifyPrefs) Enabled(kind string) bool {
	k, ok := noticeKind(kind)
	if !ok {
		return false
	}
	if p == nil {
		return k.Default
	}
	if p.Off {
		return false
	}
	if v, ok := p.Events[kind]; ok {
		return v
	}
	return k.Default
}

// Validate names the first unknown event.
func (p *NotifyPrefs) Validate() error {
	if p == nil {
		return nil
	}
	var bad []string
	for id := range p.Events {
		if _, ok := noticeKind(id); !ok && !retiredKinds[id] {
			bad = append(bad, id)
		}
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		return fmt.Errorf("notify event %q is not known; the choices are %s", bad[0], noticeIDs())
	}
	return nil
}

const (
	notifyDedupe   = 6 * time.Hour // the same kind+key is not shown again within this
	notifyBurstMax = 5             // at most this many notifications ...
	notifyBurstIn  = 10 * time.Minute
)

// notifyStart starts a program and returns once it runs; it never waits for it to finish.
type notifyStart func(name string, args, env []string) error

// Notifier decides whether to show a notice and starts the platform's command for it.
type Notifier struct {
	GOOS  string
	Prefs *NotifyPrefs
	Start notifyStart
	Look  func(string) (string, error) // exec.LookPath
	Now   func() time.Time
	Logf  func(string, ...any)

	// macOS only: Helper says the d.idle menu bar helper can post the notice (so it comes from d.idle and a click opens the
	// dashboard); Spool hands it over. Without them, or when Helper is false, the osascript command below is used.
	Helper func() bool
	Spool  func(title, body string) error

	mu   sync.Mutex
	seen map[string]time.Time
	sent []time.Time
}

// Notify shows one notice and says whether it started a command. key tells repeats of one event apart ("hero-died",
// a question id, an update version).
func (n *Notifier) Notify(kind, key, title, body string) bool {
	if n == nil || !n.Prefs.Enabled(kind) {
		return false
	}
	viaHelper := n.GOOS == "darwin" && n.Helper != nil && n.Spool != nil && n.Helper()
	var name string
	var args, env []string
	if !viaHelper {
		var ok bool
		if name, args, env, ok = notifyCommand(n.GOOS, n.Look, title, body); !ok {
			return false
		}
	}
	now := n.Now()
	n.mu.Lock()
	if n.seen == nil {
		n.seen = map[string]time.Time{}
	}
	id := kind + "\x00" + key
	if t, dup := n.seen[id]; dup && now.Sub(t) < notifyDedupe {
		n.mu.Unlock()
		return false
	}
	keep := n.sent[:0]
	for _, t := range n.sent {
		if now.Sub(t) < notifyBurstIn {
			keep = append(keep, t)
		}
	}
	n.sent = keep
	if len(n.sent) >= notifyBurstMax {
		n.mu.Unlock()
		return false
	}
	n.seen[id] = now
	n.sent = append(n.sent, now)
	n.mu.Unlock()
	if viaHelper {
		if err := n.Spool(clip(title, 80), clip(body, 300)); err != nil && n.Logf != nil {
			n.Logf("notification not shown: %v", err)
		}
		return true
	}
	if err := n.Start(name, args, env); err != nil && n.Logf != nil {
		n.Logf("notification not shown: %v", err)
	}
	return true
}

// notifyCommand is the command line that shows a notice. ok is false when this system has no way (no notify-send): the notice is then skipped without a message. Text goes in as arguments or environment variables, never
// through a shell string.
func notifyCommand(goos string, look func(string) (string, error), title, body string) (name string, args, env []string, ok bool) {
	switch goos {
	case "linux":
		p, err := look("notify-send")
		if err != nil || p == "" {
			return "", nil, nil, false
		}
		return p, []string{"-a", "d.idle", "-i", "dialog-information", "--", clip(title, 80), clip(body, 300)}, nil, true
	case "windows":
		return "powershell.exe", []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-Command", balloonScript},
			[]string{"DIDLE_NOTE_TITLE=" + clip(title, 60), "DIDLE_NOTE_BODY=" + clip(body, 250)}, true
	case "darwin":
		p, err := look("osascript")
		if err != nil || p == "" {
			return "", nil, nil, false
		}
		return p, osascriptArgs(title, body), nil, true
	}
	return "", nil, nil, false
}

// osascriptArgs shows a notification through AppleScript. The text is passed as the script's own arguments (argv),
// never spliced into the script, so quotes and backslashes in it cannot break out. A word that starts with "-" could
// be read as an option, so it gets a leading space. This is the fallback (no helper, tray off);
// the helper path is preferred (notice_spool.go).
func osascriptArgs(title, body string) []string {
	safe := func(s string) string {
		if strings.HasPrefix(s, "-") {
			s = " " + s
		}
		return s
	}
	return []string{
		"-e", "on run argv",
		"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
		"-e", "end run",
		safe(clip(title, 80)), safe(clip(body, 300)),
	}
}

// balloonScript shows a balloon tip from a notification-area icon that lives for the balloon's time (U: not run on
// Windows; the drill checks that it appears and the process ends).
const balloonScript = `Add-Type -AssemblyName System.Windows.Forms,System.Drawing; ` +
	`$n = New-Object System.Windows.Forms.NotifyIcon; $n.Icon = [System.Drawing.SystemIcons]::Information; $n.Visible = $true; ` +
	`$n.ShowBalloonTip(10000, $env:DIDLE_NOTE_TITLE, $env:DIDLE_NOTE_BODY, [System.Windows.Forms.ToolTipIcon]::Info); ` +
	`Start-Sleep -Seconds 12; $n.Dispose()`

// clip removes control characters and cuts to n runes.
func clip(s string, n int) string {
	r := make([]rune, 0, len(s))
	for _, c := range s {
		if c < 0x20 || c == 0x7f {
			c = ' '
		}
		r = append(r, c)
	}
	if len(r) > n {
		r = append(r[:n-1], '…')
	}
	return string(r)
}

// setNotifyEvent stores one per-kind value in the "notify" object of file and clears the master switch (as
// `didle notify on|off KIND` does). It goes through didleupdate.SetNotifyEvent, the writer the dashboard's notify desk
// (didleupdate.NotifyDesk) uses too: one persistence path.
func setNotifyEvent(file, kind string, on bool) error {
	if _, ok := noticeKind(kind); !ok {
		return fmt.Errorf("%q is not a notification kind; the choices are %s", kind, noticeIDs())
	}
	return didleupdate.SetNotifyEvent(filepath.Dir(file), kind, on)
}

// newNotifyDesk is the desk for the dashboard process (lane-bot binds it with watch.NotifyAPI.Bind).
func newNotifyDesk(dataDir string) didleupdate.NotifyDesk {
	var ids []string
	for _, k := range NoticeKinds {
		ids = append(ids, k.ID)
	}
	return didleupdate.NotifyDesk{DataDir: dataDir, Kinds: ids}
}
