package d2denv

import (
	"os"
	"time"
)

// ParentWatchEnv is set by the launcher on systems without a parent-death signal (macOS): a duration is the poll
// interval. The process ends itself the gentle way (SIGTERM to itself, the path that saves the hero) once its parent
// pid changed, which is how an orphan shows up there (it is re-parented to launchd). Unset: no watch.
const ParentWatchEnv = "DIDLE_PARENT_WATCH"

// WatchParent calls gone once, the first time getppid differs from its value at the call. Seams for the test.
func WatchParent(getppid func() int, tick <-chan time.Time, gone func()) {
	start := getppid()
	for range tick {
		if getppid() != start {
			gone()
			return
		}
	}
}

// StartParentWatch starts the watch when ParentWatchEnv holds a positive duration; gone runs on the watcher's
// goroutine. It reports whether a watch was started.
func StartParentWatch(getenv func(string) string, getppid func() int, gone func()) bool {
	every, err := time.ParseDuration(getenv(ParentWatchEnv))
	if err != nil || every <= 0 || getppid() <= 1 {
		return false // pid 1: already orphaned or a container's init, nothing to compare with
	}
	t := time.NewTicker(every)
	go func() {
		defer t.Stop()
		WatchParent(getppid, t.C, gone)
	}()
	return true
}

// StartParentWatchSelf is StartParentWatch with the real process: gone is the real parent's absence.
func StartParentWatchSelf(gone func()) bool {
	return StartParentWatch(os.Getenv, os.Getppid, gone)
}
