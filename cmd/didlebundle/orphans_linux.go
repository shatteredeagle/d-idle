//go:build linux

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func realOrphanOps(root string) *orphanOps {
	return &orphanOps{
		List:   func(dataDir string) []procInfo { return listBundleProcs(dataDir, root) },
		Signal: func(pid int, sig syscall.Signal) error { return syscall.Kill(pid, sig) },
		After:  time.After,
	}
}

// insideRoot reports whether exe lies below the bundle folder. root is resolved through symlinks (the launcher may
// have been started through one); /proc/<pid>/exe already is.
func insideRoot(exe, root string) bool {
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	rel, err := filepath.Rel(filepath.Clean(root), filepath.Clean(exe))
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// listBundleProcs walks /proc for the launcher's own programs: named d2bot, d2dview or d2d, running a file inside
// the bundle folder root, whose environment names this data folder. DIDLE_DATA alone is not enough: it is also the
// user-facing setting, so a foreign program of that name in a shell that exports it must be left alone (security
// review F7). The process environment is readable only for the same user, which is exactly the set we may signal.
// V /proc/<pid>/environ, exe and stat on Linux (proc(5)).
func listBundleProcs(dataDir, root string) []procInfo {
	want := "DIDLE_DATA=" + filepath.Clean(dataDir)
	self := os.Getpid()
	ents, _ := os.ReadDir("/proc")
	var out []procInfo
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == self {
			continue
		}
		exe, err := os.Readlink("/proc/" + e.Name() + "/exe")
		if err != nil {
			continue
		}
		exe = strings.TrimSuffix(exe, " (deleted)") // an update swaps the files under a running process
		name := filepath.Base(exe)
		if !insideRoot(exe, root) {
			continue
		}
		if name != "d2bot" && name != "d2dview" && name != "d2d" {
			continue
		}
		env, err := os.ReadFile("/proc/" + e.Name() + "/environ")
		if err != nil {
			continue
		}
		found := false
		for _, kv := range bytes.Split(env, []byte{0}) {
			if string(kv) == want {
				found = true
				break
			}
		}
		if !found {
			continue
		}
		start, ok := procStart(pid)
		if !ok {
			continue
		}
		out = append(out, procInfo{PID: pid, Name: name, Start: start})
	}
	return out
}

// procStart is field 22 (starttime) of /proc/<pid>/stat; the command name in field 2 may hold spaces and
// parentheses, so the fields are counted after the last ")".
func procStart(pid int) (uint64, bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, false
	}
	i := bytes.LastIndexByte(b, ')')
	if i < 0 {
		return 0, false
	}
	f := strings.Fields(string(b[i+1:]))
	if len(f) < 20 { // field 3 is f[0], so field 22 is f[19]
		return 0, false
	}
	v, err := strconv.ParseUint(f[19], 10, 64)
	return v, err == nil
}
