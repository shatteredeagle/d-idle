//go:build linux

package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// gone: the process does not exist or is a zombie nobody has collected yet.
func gone(pid int) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return true
	}
	i := strings.LastIndexByte(string(b), ')')
	return i > 0 && strings.HasPrefix(strings.TrimSpace(string(b[i+1:])), "Z")
}

func waitGone(t *testing.T, pid int) bool {
	t.Helper()
	for i := 0; i < 500; i++ {
		if gone(pid) {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

// The helper process of TestPdeathsigKill9: starts a sleeper the way the launcher starts its children and prints its pid.
func TestMain(m *testing.M) {
	if os.Getenv("DIDLE_TEST_SLEEP") != "" {
		// A renamed copy of this test binary stands in for d2bot/d2d: /bin/sleep may be a multi-call binary that
		// refuses an unknown name (it does on the CI runner).
		time.Sleep(time.Hour)
		os.Exit(0)
	}
	if os.Getenv("DIDLE_TEST_PARENT") != "" {
		runtime.LockOSThread()
		cmd := exec.Command("/bin/sleep", "300")
		childAttrs(cmd, os.Getenv("DIDLE_TEST_PARENT") == "hard")
		if err := cmd.Start(); err != nil {
			os.Exit(2)
		}
		os.Stdout.WriteString(strconv.Itoa(cmd.Process.Pid) + "\n")
		time.Sleep(time.Hour)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func startParent(t *testing.T, mode string) (parent *exec.Cmd, child int) {
	t.Helper()
	parent = exec.Command(os.Args[0])
	parent.Env = append(os.Environ(), "DIDLE_TEST_PARENT="+mode)
	out, err := parent.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	child, err = strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatal(err)
	}
	return parent, child
}

// V on this machine: kill -9 of the parent ends a bot-style child (SIGTERM through Pdeathsig) and, by design, not a
// tap-style one (hard), which the orphan sweep ends instead.
func TestPdeathsigKill9(t *testing.T) {
	for _, mode := range []string{"bot", "hard"} {
		parent, child := startParent(t, mode)
		_ = parent.Process.Kill()
		_ = parent.Wait()
		died := waitGone(t, child)
		if mode == "bot" && !died {
			t.Errorf("the bot-style child survived kill -9 of the launcher")
		}
		if mode == "hard" {
			if died {
				t.Errorf("the tap-style child died with the launcher (it must outlive it so the bot can save through it)")
			}
			_ = syscall.Kill(child, syscall.SIGKILL)
		}
	}
}

// The real scan finds a program of this bundle by name AND data folder, and nothing else; the real sweep ends it.
func TestRealScanAndSweep(t *testing.T) {
	dir := t.TempDir()
	data := filepath.Join(dir, "data")
	self, err := os.Executable()
	if err != nil {
		t.Skip("no test binary path")
	}
	sleep, err := os.ReadFile(self)
	if err != nil {
		t.Skip("cannot read the test binary")
	}
	start := func(name, dataDir string) *exec.Cmd {
		exe := filepath.Join(dir, name)
		if _, err := os.Stat(exe); err != nil {
			if err := os.WriteFile(exe, sleep, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		c := exec.Command(exe)
		c.Env = append(os.Environ(), "DIDLE_DATA="+dataDir, "DIDLE_TEST_SLEEP=1")
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
		return c
	}
	mine := start("d2bot", data)
	start("d2d", filepath.Join(dir, "other-data")) // same program, another data folder
	start("tool", data)                            // this data folder, not one of our programs
	var reaped = make(chan struct{})
	go func() { _ = mine.Wait(); close(reaped) }()

	// The scan reads /proc, which can lag the fork on a loaded runner: poll with a bounded timeout, and say why
	// when it never shows (the child died, or /proc hides it).
	var ps []procInfo
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if ps = listBundleProcs(data); len(ps) > 0 {
			break
		}
	}
	if len(ps) == 0 {
		select {
		case <-reaped:
			t.Fatalf("scan: child %d exited early: %v", mine.Process.Pid, mine.ProcessState)
		default:
		}
		exe, e1 := os.Readlink("/proc/" + strconv.Itoa(mine.Process.Pid) + "/exe")
		_, e2 := os.ReadFile("/proc/" + strconv.Itoa(mine.Process.Pid) + "/environ")
		t.Fatalf("scan: [] with child %d alive (exe=%q err=%v, environ err=%v)", mine.Process.Pid, exe, e1, e2)
	}
	if len(ps) != 1 || ps[0].PID != mine.Process.Pid || ps[0].Name != "d2bot" || ps[0].Start == 0 {
		t.Fatalf("scan: %+v", ps)
	}
	left := realOrphanOps().sweep(data, 5*time.Second, t.Logf)
	if len(left) != 0 {
		t.Fatalf("left %+v", left)
	}
	<-reaped
	if len(listBundleProcs(data)) != 0 {
		t.Fatal("still listed")
	}
}
