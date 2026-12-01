//go:build windows

package store

// syncDir is a no-op on Windows: FlushFileBuffers on a directory handle fails with "Access is denied" (V real
// Windows 11 drill 2026-12-01: "ledger not saved: sync <dir>: Access is denied"), and NTFS journals the rename
// itself. The file was fsynced before the rename.
func syncDir(string) error { return nil }
