//go:build !linux

package main

// Windows keeps the old parent pid and the launcher's job object ends the tap; macOS has no sweep and no watch.
const parentWatchSupported = false
