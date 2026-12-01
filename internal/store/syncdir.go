//go:build !windows

package store

import "os"

// syncDir makes the rename durable: fsync of the folder that holds the new name.
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
