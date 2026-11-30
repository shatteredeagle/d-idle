//go:build !unix

package main

import "errors"

// AcquireLock: Windows needs LockFileEx, a later slice. Refusing is safer than running without the lock.
func AcquireLock(string) (func(), error) {
	return nil, errors.New("this system is not supported yet (Linux first)")
}
