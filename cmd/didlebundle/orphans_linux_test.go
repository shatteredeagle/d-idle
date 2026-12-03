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
		if mode := os.Getenv("DIDLE_TEST_PARENT"); mode != "plain" { // plain: stays in the parent's group, no Pdeathsig
			childAttrs(cmd, mode == "hard")
		}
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
	parent.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // the parent leads a group, as every launcher child does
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
	root := filepath.Join(dir, "bundle")
	foreign := filepath.Join(dir, "foreign")
	for _, p := range []string{root, foreign} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	startIn := func(where, name, dataDir string) *exec.Cmd {
		exe := filepath.Join(where, name)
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
	start := func(name, dataDir string) *exec.Cmd { return startIn(root, name, dataDir) }
	mine := start("d2bot", data)
	start("d2d", filepath.Join(dir, "other-data")) // same program, another data folder
	start("tool", data)                            // this data folder, not one of our programs
	// F7: same name, same DIDLE_DATA (the user's shell exports it), but a file outside the bundle: not ours.
	startIn(foreign, "d2bot", data)
	startIn(foreign, "d2d", data)
	// A bundle entry that is a symlink to a foreign file runs the foreign file (/proc/<pid>/exe resolves): not ours.
	if err := os.Symlink(filepath.Join(foreign, "d2bot"), filepath.Join(root, "d2dview")); err == nil {
		c := exec.Command(filepath.Join(root, "d2dview"))
		c.Env = append(os.Environ(), "DIDLE_DATA="+data, "DIDLE_TEST_SLEEP=1")
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	}
	// The launcher may know the bundle through a symlink spelling.
	link := filepath.Join(dir, "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	var reaped = make(chan struct{})
	go func() { _ = mine.Wait(); close(reaped) }()

	// The scan reads /proc, which can lag the fork on a loaded runner: poll with a bounded timeout, and say why
	// when it never shows (the child died, or /proc hides it).
	var ps []procInfo
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if ps = listBundleProcs(data, link); len(ps) > 0 {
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
	left := realOrphanOps(link).sweep(data, 5*time.Second, t.Logf)
	if len(left) != 0 {
		t.Fatalf("left %+v", left)
	}
	<-reaped
	if len(listBundleProcs(data, link)) != 0 {
		t.Fatal("still listed")
	}
}

func TestInsideRoot(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "b")
	_ = os.MkdirAll(filepath.Join(root, "bin"), 0o755)
	link := filepath.Join(dir, "l")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	for exe, want := range map[string]bool{
		filepath.Join(root, "bin", "d2d"):            true,
		filepath.Join(root, ".upd", "prev-1", "d2d"): true,
		filepath.Join(dir, "b2", "d2d"):              false, // a sibling with the same prefix
		filepath.Join(dir, "d2d"):                    false,
		root:                                         false,
	} {
		for _, r := range []string{root, link} {
			if got := insideRoot(exe, r); got != want {
				t.Errorf("insideRoot(%s, %s) = %v", exe, r, got)
			}
		}
	}
}

// F6: killing a child kills its whole process group (the d2bot supervisor's worker and d2d would outlive a kill of the
// supervisor alone). The test binary stands in for both: DIDLE_TEST_PARENT=plain makes a parent that starts a sleeping
// child in its own group and prints its pid; without the group kill that child would survive.
func TestKillTreeEndsGroup(t *testing.T) {
	parent, child := startParent(t, "plain")
	defer func() { _ = syscall.Kill(child, syscall.SIGKILL) }()
	if err := killTree(parent.Process); err != nil {
		t.Fatal(err)
	}
	_ = parent.Wait()
	if !waitGone(t, child) {
		t.Fatal("the grandchild survived killTree of its parent")
	}
}
