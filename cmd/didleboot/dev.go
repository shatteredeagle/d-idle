package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"d2lod-bot/internal/selfupdate"
)

// The dev loop (TASK-192, docs/dev-update.md). Only on a DEV image (DIDLE_DEV=1, build arg DEV=1); a normal image has
// none of this and `check-now` says so.
//
//	didleboot check-now      ask the dev source, verify, download, install, then make the shim restart the bot process
//	didleboot rollback-now   go back to the previous release (or the baked base) and restart the bot process
//
// Output is one line for the script tools/dev-update.sh: `UPDATE old new`, `CURRENT old`, `ROLLBACK from to`, or
// `REJECTED reason` (exit 3) / `ERROR reason` (exit 1).

func devOn() bool { return os.Getenv("DIDLE_DEV") == "1" }

func pidFile(layout selfupdate.Layout) string { return filepath.Join(layout.Root, "boot.pid") }

// signalShim sends SIGHUP to the running shim named by boot.pid (after checking that pid is a didleboot).
func signalShim(layout selfupdate.Layout) error {
	raw, err := os.ReadFile(pidFile(layout))
	if err != nil {
		return fmt.Errorf("no running shim (%v)", err)
	}
	// the file is "pid starttime" since the start-time guard (otherShimRunning reads it the same way)
	f := strings.Fields(string(raw))
	if len(f) == 0 {
		return errors.New("boot.pid is not a pid")
	}
	pid, err := strconv.Atoi(f[0])
	if err != nil || pid <= 1 {
		return errors.New("boot.pid is not a pid")
	}
	cmdline, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil || !strings.Contains(string(cmdline), "boot") {
		return fmt.Errorf("pid %d is not the boot shim", pid)
	}
	return sendHUP(pid)
}

// procView is the /proc access of the shim guard (a parameter for the tests).
type procView struct {
	cmdline func(pid int) ([]byte, error)
	// start is the process start time in clock ticks since host boot (field 22 of /proc/<pid>/stat) and the same as a
	// wall-clock time.
	start func(pid int) (ticks uint64, at time.Time, err error)
	ppid  func(pid int) (int, error)
}

func realProc() procView {
	var btime int64
	if raw, err := os.ReadFile("/proc/stat"); err == nil {
		for _, l := range strings.Split(string(raw), "\n") {
			if f := strings.Fields(l); len(f) == 2 && f[0] == "btime" {
				btime, _ = strconv.ParseInt(f[1], 10, 64)
			}
		}
	}
	stat := func(pid int) ([]string, error) {
		raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
		if err != nil {
			return nil, err
		}
		i := strings.LastIndexByte(string(raw), ')') // comm may hold spaces and parens
		if i < 0 {
			return nil, errors.New("bad stat")
		}
		return strings.Fields(string(raw)[i+1:]), nil // [0]=state [1]=ppid ... [19]=starttime
	}
	return procView{
		cmdline: func(pid int) ([]byte, error) { return os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid)) },
		start: func(pid int) (uint64, time.Time, error) {
			f, err := stat(pid)
			if err != nil || len(f) < 20 {
				return 0, time.Time{}, errors.New("no stat")
			}
			t, err := strconv.ParseUint(f[19], 10, 64)
			return t, time.Unix(btime+int64(t/100), 0), err // CLK_TCK is 100 on Linux
		},
		ppid: func(pid int) (int, error) {
			f, err := stat(pid)
			if err != nil || len(f) < 2 {
				return 0, errors.New("no stat")
			}
			return strconv.Atoi(f[1])
		},
	}
}

// writeShimPid records "pid starttime" so a later start can tell a live shim from a reused pid.
func writeShimPid(layout selfupdate.Layout, pid int, p procView) {
	line := strconv.Itoa(pid) + "\n"
	if t, _, err := p.start(pid); err == nil {
		line = strconv.Itoa(pid) + " " + strconv.FormatUint(t, 10) + "\n"
	}
	os.WriteFile(pidFile(layout), []byte(line), 0o644)
}

// otherShimRunning reports the pid of another running shim named by boot.pid. Drill finding (docs/friend-drills.md):
// a second `boot` started by hand in a running container overwrote boot.pid, after which check-now answered "pid N is not
// the boot shim" and the next update was rolled back. Canary finding: boot.pid survives `docker restart` and its pid
// is live again in the new pid namespace, so the pid alone is not proof. The file also holds the process start time;
// a live process with another start time is a reused pid. A legacy pid-only file counts as stale when the process
// started after the file was written. Our own pid and our ancestors are never "another shim".
func otherShimRunning(layout selfupdate.Layout, self int, p procView) (int, bool) {
	raw, err := os.ReadFile(pidFile(layout))
	if err != nil {
		return 0, false
	}
	f := strings.Fields(string(raw))
	if len(f) == 0 {
		return 0, false
	}
	pid, err := strconv.Atoi(f[0])
	if err != nil || pid <= 1 || pid == self {
		return 0, false
	}
	for a, n := self, 0; n < 64; n++ { // ancestors (the container init, a wrapper script)
		pp, err := p.ppid(a)
		if err != nil || pp <= 0 {
			break
		}
		if pp == pid {
			return 0, false
		}
		a = pp
	}
	c, err := p.cmdline(pid)
	if err != nil || !strings.Contains(string(c), "boot") {
		return 0, false
	}
	ticks, at, err := p.start(pid)
	if err != nil {
		return 0, false
	}
	if len(f) >= 2 {
		if want, err := strconv.ParseUint(f[1], 10, 64); err != nil || want != ticks {
			return 0, false
		}
	} else if st, err := os.Stat(pidFile(layout)); err == nil && at.After(st.ModTime().Add(2*time.Second)) {
		return 0, false
	}
	return pid, true
}

func devEngine(img Image, layout selfupdate.Layout) (*selfupdate.Engine, string, error) {
	src, err := selfupdate.DevFromEnv(os.Getenv)
	if err != nil {
		return nil, "", err
	}
	if src == nil {
		return nil, "", errors.New("no dev source: set D2BOT_UPDATE_URL (and D2BOT_UPDATE_PUBKEY) on a DEV image")
	}
	b := &Boot{Layout: layout, Image: img}
	st, _ := layout.LoadState()
	rel, _ := b.Select(st)
	e := selfupdate.New(selfupdate.Config{
		Layout:       layout,
		Client:       src.Client("didle-updater/dev"),
		Keys:         img.Keys,
		Running:      rel.Version,
		ImageABI:     img.ABI,
		Local:        img.Local,
		CheckEnabled: selfupdate.ParseCheckMode(os.Getenv("D2BOT_UPDATE_CHECK")) != selfupdate.CheckOff,
		Shutdown:     func() error { return signalShim(layout) },
	})
	return e, rel.Version, nil
}

// devCommand runs check-now or rollback-now and returns the exit code.
func devCommand(cmd string, img Image, layout selfupdate.Layout, out io.Writer) int {
	if !devOn() {
		fmt.Fprintln(out, "ERROR this is not a DEV image (build with DEV=1, docs/dev-update.md)")
		return 1
	}
	e, running, err := devEngine(img, layout)
	if err != nil {
		fmt.Fprintln(out, "ERROR", err)
		return 1
	}
	ctx := ctxBackground()
	switch cmd {
	case "rollback-now":
		to := layout.CurrentVersion()
		st, _ := layout.LoadState()
		if err := e.Rollback(); err != nil {
			fmt.Fprintln(out, "ERROR", err)
			return 1
		}
		if st.Previous == "" {
			st.Previous = img.BaseVersion
		}
		fmt.Fprintln(out, "ROLLBACK", to, st.Previous)
		return 0
	default: // check-now
		if err := e.Check(ctx); err != nil {
			fmt.Fprintln(out, "REJECTED", oneLine(err))
			return 3
		}
		a := e.Status().Available
		if a == nil {
			fmt.Fprintln(out, "CURRENT", running)
			return 0
		}
		if a.NeedsImage {
			fmt.Fprintln(out, "ERROR release", a.Version, "needs a newer image: rebuild")
			return 1
		}
		if err := e.Download(ctx); err != nil {
			fmt.Fprintln(out, "REJECTED", oneLine(err))
			return 3
		}
		if err := e.Apply(a.Version, true); err != nil {
			fmt.Fprintln(out, "ERROR", oneLine(err))
			return 1
		}
		fmt.Fprintln(out, "UPDATE", running, a.Version)
		return 0
	}
}

func oneLine(err error) string { return strings.Join(strings.Fields(err.Error()), " ") }
