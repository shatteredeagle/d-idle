//go:build !unix && !windows

package main

import "errors"

func realSpawn(string, []string, string) (int, error) {
	return 0, errors.New("background start is not available on this system")
}

func doubleClicked() bool { return false }
