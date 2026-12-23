package main

import (
	"fmt"
	"path/filepath"
)

// cmdNotify is `didle notify [list]`, `didle notify on|off KIND|all` and `didle notify test`. It edits the "notify"
// object of data/didle.json; a running launcher reads the file at its start, so a change applies from the next start.
func cmdNotify(d deps, dataDir string, args []string) int {
	file := filepath.Join(dataDir, "didle.json")
	set, err := LoadSettings(file)
	if err != nil {
		fmt.Fprintf(d.Stderr, "didle: %v\n", err)
		return exitSetup
	}
	switch {
	case len(args) == 0 || len(args) == 1 && args[0] == "list":
		fmt.Fprintln(d.Stdout, "desktop notifications (change with didle notify on|off KIND, or all):")
		for _, k := range NoticeKinds {
			on := "off"
			if set.Notify.Enabled(k.ID) {
				on = "on "
			}
			fmt.Fprintf(d.Stdout, "  %-16s %s  %s\n", k.ID, on, k.Desc)
		}
		return exitOK
	case len(args) == 1 && args[0] == "test":
		n := newNotifier(d, Settings{}, dataDir)
		if !n.Notify("crash", "test", "d.idle", "This is a test notification from didle notify test.") {
			fmt.Fprintln(d.Stderr, "didle: no way to show a notification on this system (Linux needs notify-send)")
			return exitFail
		}
		fmt.Fprintln(d.Stdout, "didle: test notification sent")
		return exitOK
	case len(args) == 2 && (args[0] == "on" || args[0] == "off"):
		on := args[0] == "on"
		if set.Notify == nil {
			set.Notify = &NotifyPrefs{}
		}
		if args[1] == "all" {
			set.Notify.Off = !on
			if on { // "on all" also switches every kind on
				set.Notify.Events = map[string]bool{}
				for _, k := range NoticeKinds {
					set.Notify.Events[k.ID] = true
				}
			}
		} else {
			k, ok := noticeKind(args[1])
			if !ok {
				fmt.Fprintf(d.Stderr, "didle: %q is not a notification kind; the choices are %s\n", args[1], noticeIDs())
				return exitSetup
			}
			if err := setNotifyEvent(file, k.ID, on); err != nil {
				fmt.Fprintf(d.Stderr, "didle: cannot save the settings: %v\n", err)
				return exitFail
			}
			if on && !k.Wired {
				fmt.Fprintf(d.Stderr, "didle: note: nothing sends %s yet (%s)\n", k.ID, k.Desc)
			}
			fmt.Fprintln(d.Stdout, "didle: saved; a running didle uses it from its next start")
			return exitOK
		}
		if err := SaveSettings(file, set); err != nil {
			fmt.Fprintf(d.Stderr, "didle: cannot save the settings: %v\n", err)
			return exitFail
		}
		fmt.Fprintln(d.Stdout, "didle: saved; a running didle uses it from its next start")
		return exitOK
	}
	fmt.Fprintln(d.Stderr, "didle: usage: didle notify [list] | on|off KIND|all | test")
	return exitSetup
}

// newNotifier is the notifier of this process: the real platform command unless a test supplied one.
func newNotifier(d deps, set Settings, dataDir string) *Notifier {
	start, look := d.NotifyStart, d.LookPath
	if start == nil {
		start = realNotifyStart
	}
	if look == nil {
		look = lookPath
	}
	usable, spool := helperHooks(d, set, dataDir)
	return &Notifier{GOOS: firstNonEmpty(d.GOOS, goosNow()), Prefs: set.Notify, Start: start, Look: look, Now: d.clock, Helper: usable, Spool: spool,
		Logf: func(f string, a ...any) { fmt.Fprintf(d.Stderr, "didle: "+f+"\n", a...) }}
}
