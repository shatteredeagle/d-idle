//go:build windows

package main

// checkSocketOwner is a no-op: Windows has no Unix owner ids, the per-user %TEMP% is the guard there.
func checkSocketOwner(string) error { return nil }
