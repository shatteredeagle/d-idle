//go:build !linux && !darwin

package main

// Windows keeps the old parent pid and the launcher's job object ends the tap; macOS has parentwatch_darwin.go.
const parentWatchSupported = false
