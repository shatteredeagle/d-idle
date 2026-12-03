//go:build linux

package d2denv

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The helper of TestSpawnPdeathsig: starts a sleeper through the same path d2d takes and prints its pid.
func TestSpawnHelper(t *testing.T) {
	switch os.Getenv("D2DENV_TEST_ROLE") {
	case "parent":
		cmd := exec.Command(os.Args[0], "-test.run=TestSpawnHelper")
		cmd.Env = append(os.Environ(), "D2DENV_TEST_ROLE=sleeper")
		ownGroup(cmd)
		if err := startPinned(cmd); err != nil {
			fmt.Println("ERR", err)
			os.Exit(1)
		}
		fmt.Println("PID", cmd.Process.Pid)
		select {} // wait to be killed
	case "sleeper":
		time.Sleep(time.Hour)
	}
}

// V on this machine: kill -9 of the parent ends a child started like d2d (SIGTERM through Pdeathsig). The wait is a
// bounded poll for the process to be gone, no timing assertion.
func TestSpawnPdeathsig(t *testing.T) {
	parent := exec.Command(os.Args[0], "-test.run=TestSpawnHelper")
	parent.Env = append(os.Environ(), "D2DENV_TEST_ROLE=parent")
	out, err := parent.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 64)
	n, _ := out.Read(buf)
	f := strings.Fields(string(buf[:n]))
	if len(f) < 2 || f[0] != "PID" {
		_ = parent.Process.Kill()
		t.Fatalf("helper said %q", buf[:n])
	}
	child, _ := strconv.Atoi(f[1])
	t.Cleanup(func() { _ = syscall.Kill(child, syscall.SIGKILL) })
	_ = parent.Process.Kill()
	_ = parent.Wait()
	for i := 0; i < 500; i++ {
		if syscall.Kill(child, 0) != nil || isZombie(child) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("d2d-style child %d survived kill -9 of its parent", child)
}

// The sleeper is reparented, not our child, so a dead one may be listed as a zombie until init reaps it.
func isZombie(pid int) bool {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return true
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	return i >= 0 && len(s) > i+2 && s[i+2] == 'Z'
}
