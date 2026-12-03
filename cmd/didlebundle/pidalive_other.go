//go:build !unix && !windows

package main

// pidAlive: no process check on this system (it cannot run the launcher either, see lock_other.go).
func pidAlive(int) bool { return false }
