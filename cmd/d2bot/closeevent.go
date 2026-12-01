package main

import (
	"os"
	"os/signal"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
)

// closeEvent is set when SIGTERM arrives on Windows. There Go raises SIGTERM only for CTRL_CLOSE_EVENT,
// CTRL_LOGOFF_EVENT and CTRL_SHUTDOWN_EVENT (V: Go runtime os_windows.go ctrlHandler); the launcher's stop is CTRL_BREAK,
// which is os.Interrupt. After such an event Windows ends the process about 5 s later (S Microsoft HandlerRoutine
// documentation; V drill 2, docs/probes/bundle-windows-drill2-2026-12-01.md: the hero since the last save was lost),
// so the shutdown skips the walk home and goes straight to Save and Exit. U: whether that fits in 5 s on a slow PC.
var closeEvent atomic.Bool

func watchCloseEvent(goos string) {
	if goos != "windows" {
		return
	}
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGTERM)
	go func() {
		<-ch
		closeEvent.Store(true)
	}()
}

// settleWait is the finish-in-town budget of the shutdown sequence; none after a Windows close event.
func settleWait(base time.Duration) time.Duration {
	if runtime.GOOS == "windows" {
		time.Sleep(100 * time.Millisecond) // the watcher goroutine and the context both got the same signal; let it set the flag
	}
	if closeEvent.Load() {
		return 0
	}
	return base
}
