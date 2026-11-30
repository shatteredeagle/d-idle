//go:build !unix && !windows

package main

import "errors"

// AcquireLock: only Linux, macOS (unix) and Windows have a lock. Refusing is safer than running without it.
func AcquireLock(string) (func(), error) {
	return nil, errors.New("this system is not supported yet")
}
