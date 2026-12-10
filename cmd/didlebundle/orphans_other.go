//go:build !linux && !darwin

package main

// realOrphanOps: Windows kills the whole tree through the job object (jobobject.go); macOS has orphans_darwin.go (ps);
// other systems have no scan, so nothing is ever signalled.
func realOrphanOps(string) *orphanOps { return nil }
