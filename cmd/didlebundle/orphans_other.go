//go:build !linux

package main

// realOrphanOps: Windows kills the whole tree through the job object (jobobject.go); macOS has no /proc and the
// bundle is not supported there. No scan, so nothing is ever signalled.
func realOrphanOps(string) *orphanOps { return nil }
