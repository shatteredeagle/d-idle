//go:build !linux && !darwin && !freebsd && !windows

package didleupdate

import "errors"

// FreeBytes is unsupported here; staging then refuses rather than guessing.
func FreeBytes(dir string) (uint64, error) {
	return 0, errors.New("free space probe not available on this OS")
}
