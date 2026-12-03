package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

// Proc is one running child. Wait is called once by the supervisor.
type Proc interface {
	Wait() error
	Signal(os.Signal) error
	Kill() error
}

// Runner starts children; ExecRunner is the real one, tests use a fake.
type Runner interface {
	Start(c Cmd) (Proc, error)
}

// The stop chain, innermost first (security review F6; the same rule as internal/fleet/bot.go): the bot's own
// shutdown worst case (bot.ShutdownWorstCase, 50 s) is below the d2bot supervisor's wait for its worker
// (SupervisorWait, 100 s, mirrored from cmd/d2bot/supervise.go and pinned by TestStopChain), which is below the
// launcher's grace. Only then is "stopped" true when the launcher is gone: the supervisor has either seen the worker
// end or killed it before the launcher gives up on the supervisor.
const (
	SupervisorWait = 100 * time.Second
	DefaultGrace   = SupervisorWait + 10*time.Second
)

type RunOpts struct {
	Grace time.Duration
	// After is time.After in production; a fake clock in tests (no wall-clock ceilings in unit tests).
	After func(time.Duration) <-chan time.Time
	Logf  func(format string, a ...any)
	// Watch, when set, runs beside the bot until Run returns (the d2d memory watchdog, ProcWatch).
	Watch func(ctx context.Context, bot Proc)
}

type child struct {
	name string
	p    Proc
	done chan error
}

func spawn(r Runner, c Cmd) (*child, error) {
	p, err := r.Start(c)
	if err != nil {
		return nil, fmt.Errorf("cannot start %s: %w", c.Name, err)
	}
	ch := &child{name: c.Name, p: p, done: make(chan error, 1)}
	go func() { ch.done <- p.Wait() }()
	return ch, nil
}

// Run starts the tap first (the bot dials its socket), then the bot, and supervises both until ctx ends or one of
// them exits. Stop order is the entrypoint's (TASK-25 live: a TERM to the tap at the same time as the bot made the
// save-and-quit fail): the bot first and alone, because it saves and quits d2d THROUGH the tap; then the tap. The
// bot gets Grace to finish, then is killed. A nil result means a clean stop (ctx ended or the bot exited 0).
func Run(ctx context.Context, r Runner, p Plan, o RunOpts) error {
	if o.Grace <= 0 {
		o.Grace = DefaultGrace
	}
	if o.After == nil {
		o.After = time.After
	}
	if o.Logf == nil {
		o.Logf = func(string, ...any) {}
	}
	tap, err := spawn(r, p.Tap)
	if err != nil {
		return err
	}
	bot, err := spawn(r, p.Bot)
	if err != nil {
		o.stop(tap)
		return err
	}
	if o.Watch != nil {
		wctx, cancel := context.WithCancel(ctx)
		defer cancel()
		go o.Watch(wctx, bot.p)
	}
	select {
	case <-ctx.Done():
		o.Logf("stopping: the bot saves the hero first")
		killed := o.stop(bot)
		o.stop(tap)
		if killed {
			return errNotStopped
		}
		return nil
	case err := <-bot.done:
		o.stop(tap)
		if err != nil {
			return fmt.Errorf("d2bot exited: %w", err)
		}
		return nil
	case err := <-tap.done:
		o.Logf("the tap exited (%v); stopping the bot", err)
		o.stop(bot)
		return fmt.Errorf("d2dview exited unexpectedly: %v", err)
	}
}

// errNotStopped is Run's result when the bot had to be killed after the grace: the hero may not be saved and the
// bot's own children may have outlived it, so the launcher must not record a clean stop or remove the run folder.
var errNotStopped = errors.New("the bot did not stop in time and was killed; its processes may still run (didle status, didle stop)")

// stop asks a child to end and kills it (with its whole process group, Proc.Kill) when Grace runs out; it reports
// whether it had to kill. A child that already exited is a no-op: its result was consumed by the select above or is
// waiting in done.
func (o RunOpts) stop(c *child) (killed bool) {
	_ = c.p.Signal(syscall.SIGTERM)
	select {
	case <-c.done:
	case <-o.After(o.Grace):
		o.Logf("%s did not stop in time; killing it", c.name)
		_ = c.p.Kill()
		<-c.done
		killed = true
	}
	return killed
}
