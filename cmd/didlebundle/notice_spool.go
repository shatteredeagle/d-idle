package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// macOS notices go through the menu bar helper (release/macos/menubar), so they come from d.idle itself and a click opens the
// dashboard. A notice is one small JSON file in <data>/notices/ (mode 0600); the helper polls the folder, posts the notice with
// UNUserNotificationCenter and deletes the file. A file is simpler than a socket or a distributed notification: it survives a
// helper that is not up yet, needs no protocol and is trivial to test with a temp folder. Design:
// docs/research/mac-notifications-2026-12-05.md.

const (
	noticeDirName = "notices"
	noticeKeep    = time.Hour // a spool file older than this is removed by the writer (the helper drops those older than 10 minutes)
)

// spooledNotice is the content of one spool file.
type spooledNotice struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Time  int64  `json:"time"` // unix seconds
}

// menubarHelper returns the helper's path, "" when none is known. The app's launcher writes the path to <support folder>/menubar-path
// on every start (the working copy lives outside the app, so it cannot find the app by itself); DIDLE_MENUBAR overrides it.
func menubarHelper(exe string, getenv func(string) string) string {
	if getenv != nil {
		if p := getenv("DIDLE_MENUBAR"); p != "" {
			return p
		}
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(exe)), "menubar-path"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// helperLockHeld says whether a menu bar helper runs: it holds <support>/menubar.lock for its whole life.
func helperLockHeld(exe string) bool {
	file := filepath.Join(filepath.Dir(filepath.Dir(exe)), "menubar.lock")
	if _, err := os.Stat(file); err != nil {
		return false
	}
	release, err := AcquireLock(file)
	if err != nil {
		return true
	}
	release()
	return false
}

// spoolNotice writes one notice for the helper and removes spool files that nobody picked up for an hour.
func spoolNotice(dataDir string, now time.Time, title, body string) error {
	dir := filepath.Join(dataDir, noticeDirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	pruneNotices(dir, now)
	b, err := json.Marshal(spooledNotice{Title: title, Body: body, Time: now.Unix()})
	if err != nil {
		return err
	}
	var r [4]byte
	_, _ = rand.Read(r[:])
	name := time.Unix(0, now.UnixNano()).UTC().Format("20060102T150405.000000000") + "-" + hex.EncodeToString(r[:])
	tmp := filepath.Join(dir, name+".tmp") // the helper reads only *.json, so it never sees a half-written file
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name+".json"))
}

func pruneNotices(dir string, now time.Time) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range ents {
		fi, err := e.Info()
		if err != nil || e.IsDir() || now.Sub(fi.ModTime()) < noticeKeep {
			continue
		}
		_ = os.Remove(filepath.Join(dir, e.Name()))
	}
}

// helperHooks gives the notifier its macOS path: usable when the app's helper is known and exists and the tray is on (the
// helper ends by itself when the tray is off, so a notice would wait for nothing); spool writes the file and starts the helper when none runs.
func helperHooks(d deps, set Settings, dataDir string) (usable func() bool, spool func(title, body string) error) {
	usable = func() bool {
		if !trayEnabled(set, d.Getenv) {
			return false
		}
		h := menubarHelper(d.Exe, d.Getenv)
		if h == "" {
			return false
		}
		fi, err := os.Stat(h)
		return err == nil && !fi.IsDir()
	}
	spool = func(title, body string) error {
		if err := spoolNotice(dataDir, d.clock(), title, body); err != nil {
			return err
		}
		if d.StartTray != nil && !helperLockHeld(d.Exe) {
			d.StartTray(d.Exe, dataDir) // a helper that is not up reads the folder when it starts
		}
		return nil
	}
	return usable, spool
}
