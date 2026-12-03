package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// ExecRunner starts real processes; each child's output goes to <LogDir>/<name>.log (append, owner only), never to
// the terminal, so a token in a log line cannot scroll past a shared screen.
type ExecRunner struct{ LogDir string }

type execProc struct {
	cmd  *exec.Cmd
	log  *os.File
	red  *redactWriter
	hard bool // Cmd.HardStop
}

func (r ExecRunner) Start(c Cmd) (Proc, error) {
	if err := os.MkdirAll(r.LogDir, 0o700); err != nil {
		return nil, err
	}
	lf, err := os.OpenFile(filepath.Join(r.LogDir, c.Name+".log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(c.Path, c.Args...)
	cmd.Env = c.Env
	red := &redactWriter{w: lf} // d2bot prints the login link to its output once, when it makes the token file
	cmd.Stdout, cmd.Stderr = red, red
	childAttrs(cmd, c.HardStop) // the child ends with the launcher (platform file)
	if err := cmd.Start(); err != nil {
		lf.Close()
		return nil, err
	}
	if err := afterStart(cmd); err != nil { // Windows: join the kill-on-close job; a failure only loses orphan control
		fmt.Fprintf(lf, "didle: %s is not in the launcher's job: %v\n", c.Name, err)
	}
	return &execProc{cmd: cmd, log: lf, red: red, hard: c.HardStop}, nil
}

func (p *execProc) Wait() error {
	err := p.cmd.Wait()
	p.red.Flush()
	p.log.Close()
	return err
}

func (p *execProc) Signal(s os.Signal) error {
	if p.cmd.Process == nil {
		return fmt.Errorf("not started")
	}
	if s == syscall.SIGTERM && p.hard {
		return p.cmd.Process.Kill()
	}
	if s == syscall.SIGTERM { // the graceful stop; how it is sent depends on the OS (proc_*.go)
		return terminateProc(p.cmd.Process)
	}
	return p.cmd.Process.Signal(s)
}

func (p *execProc) Kill() error { return killTree(p.cmd.Process) }
