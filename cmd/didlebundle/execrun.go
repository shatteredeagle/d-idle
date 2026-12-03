package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"d2lod-bot/internal/logx"
)

// A child's log is capped: when a write would pass LogMaxBytes the file becomes name.log.1 (older ones shift) and
// LogKeep rotated files are kept besides the live one, so 3 files of 10 MB in all. The soaks grew d2bot.log by 1.6
// to 1.8 MB an hour, so the default keeps about 17 hours of text.
const (
	LogMaxBytes = 10 << 20
	LogKeep     = 2
)

// ExecRunner starts real processes; each child's output goes to <LogDir>/<name>.log (append, owner only, size
// capped, tokens in login links redacted), never to the terminal, so a token in a log line cannot scroll past a
// shared screen.
type ExecRunner struct{ LogDir string }

type execProc struct {
	cmd  *exec.Cmd
	log  *logx.Rotating
	red  *logx.RedactWriter
	hard bool // Cmd.HardStop
}

func (r ExecRunner) Start(c Cmd) (Proc, error) {
	if err := os.MkdirAll(r.LogDir, 0o700); err != nil {
		return nil, err
	}
	lf, err := logx.OpenRotatingPerm(filepath.Join(r.LogDir, c.Name+".log"), LogMaxBytes, LogKeep, 0o600)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(c.Path, c.Args...)
	cmd.Env = c.Env
	red := logx.NewRedactWriter(lf) // d2bot prints the login link to its output once, when it makes the token file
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
