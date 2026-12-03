//go:build !windows && !linux

package d2denv

import "os/exec"

func ownGroup(*exec.Cmd) {}
