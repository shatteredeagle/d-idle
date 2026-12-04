//go:build !windows && !linux && !darwin

package d2denv

import "os/exec"

func ownGroup(*exec.Cmd) {}
