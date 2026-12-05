//go:build !windows

package main

// scheduleSelfDelete: only Windows cannot delete a running exe; elsewhere the launcher-start cleanup is enough.
func scheduleSelfDelete(string) {}
