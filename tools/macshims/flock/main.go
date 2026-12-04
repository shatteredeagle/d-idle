// Command flock is a minimal macOS stand-in for util-linux flock(1), enough for tools/d2dslot.sh and the
// Proving Ground scripts: `flock [-n] [-E CODE] FILE CMD...` and `flock [-n] FILE true`. It takes an exclusive
// flock(2) on FILE (created if missing), runs CMD holding it, and exits with CMD's status. With -n it does not wait;
// a busy lock exits with CODE (default 1). Not a general replacement (no -s, -w, -c, fd form).
// Card macfleet. V: builds and runs on macOS arm64 (docs/research/mac-lab-fleet-2026-12-04.md).
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

func main() {
	args := os.Args[1:]
	nb, conflict := false, 1
	for len(args) > 0 {
		switch args[0] {
		case "-n", "--nb", "--nonblock":
			nb = true
			args = args[1:]
			continue
		case "-E", "--conflict-exit-code":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "flock: -E needs a code")
				os.Exit(64)
			}
			c, err := strconv.Atoi(args[1])
			if err != nil {
				fmt.Fprintln(os.Stderr, "flock: bad -E code")
				os.Exit(64)
			}
			conflict = c
			args = args[2:]
			continue
		}
		break
	}
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: flock [-n] [-E CODE] FILE CMD...")
		os.Exit(64)
	}
	f, err := os.OpenFile(args[0], os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		fmt.Fprintln(os.Stderr, "flock:", err)
		os.Exit(1)
	}
	how := syscall.LOCK_EX
	if nb {
		how |= syscall.LOCK_NB
	}
	if err := syscall.Flock(int(f.Fd()), how); err != nil {
		os.Exit(conflict)
	}
	// the child inherits the open file (the lock lives on the open file description) and keeps it past our exit
	c := exec.Command(args[1], args[2:]...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			os.Exit(ee.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "flock:", err)
		os.Exit(127)
	}
}
