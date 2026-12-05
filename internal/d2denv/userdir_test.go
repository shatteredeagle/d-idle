package d2denv

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2dinput"
)

// Guard for the macOS regression of card maclab: a D2D_USER_DIR from the caller (cmd/didlebundle sets it to <data>)
// must reach the d2d unchanged on every GOOS; only an unset value gets the per-instance default, and only on darwin.
func TestUserDirCallerValueWins(t *testing.T) {
	for _, goos := range []string{"darwin", "linux", "windows", "freebsd"} {
		caller := []string{"D2D_USER_DIR=/bundle/data"}
		env := append(caller, d2dinput.UserDirEnv(goos, "/inst/config", caller)...)
		if n := countKey(env, "D2D_USER_DIR="); n != 1 || env[0] != "D2D_USER_DIR=/bundle/data" {
			t.Errorf("%s: caller value lost: %v", goos, env)
		}
		got := d2dinput.UserDirEnv(goos, "/inst/config", nil)
		if (goos == "darwin") != (len(got) == 1 && got[0] == "D2D_USER_DIR=/inst/config/d2d") {
			t.Errorf("%s: unset default wrong: %v", goos, got)
		}
	}
}

func countKey(env []string, k string) int {
	n := 0
	for _, e := range env {
		if strings.HasPrefix(e, k) {
			n++
		}
	}
	return n
}
