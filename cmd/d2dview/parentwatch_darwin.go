//go:build darwin

package main

// macOS re-parents an orphan to launchd (pid 1), so a changed Getppid means the parent died, as on Linux.
// U: not run on a Mac.
const parentWatchSupported = true
