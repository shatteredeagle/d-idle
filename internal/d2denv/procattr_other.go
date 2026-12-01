//go:build !windows

package d2denv

import "os/exec"

func ownGroup(*exec.Cmd) {}
