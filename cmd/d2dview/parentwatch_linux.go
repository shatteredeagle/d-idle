//go:build linux

package main

// Linux reparents an orphan to init or a subreaper, so a changed Getppid means the parent died.
const parentWatchSupported = true
