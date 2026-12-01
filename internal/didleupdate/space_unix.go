//go:build linux || darwin || freebsd

package didleupdate

import (
	"fmt"
	"syscall"
)

// FreeBytes reports the bytes an unprivileged writer can still use on the
// volume holding dir (Statfs; V the field names exist on these three, U on a
// Mac or BSD box).
func FreeBytes(dir string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, fmt.Errorf("free space of %s: %w", dir, err)
	}
	return uint64(st.Bavail) * uint64(st.Bsize), nil
}
