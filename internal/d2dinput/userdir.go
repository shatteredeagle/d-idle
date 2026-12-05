package d2dinput

import (
	"runtime"
	"strings"
)

// UserDirEnv returns the extra environment that points the d2d at the instance home's config dir on macOS.
// V (fork userdir.hpp, read, card maclab): macOS d2d ignores XDG_CONFIG_HOME and uses ~/Library/Preferences/d2d unless
// D2D_USER_DIR is set; Linux and Windows are unchanged (nil), the path is the one d2scenario stages saves in
// (<XDG_CONFIG_HOME>/d2d). A D2D_USER_DIR already in env (the bundle launcher's data dir) always wins: nil is returned
// (card d2denvfix; the maclab default had overridden the bundle's value).
func UserDirEnv(goos, configDir string, env []string) []string {
	if goos != "darwin" || configDir == "" {
		return nil
	}
	for _, kv := range env {
		if strings.HasPrefix(kv, "D2D_USER_DIR=") {
			return nil
		}
	}
	return []string{"D2D_USER_DIR=" + configDir + "/d2d"}
}

// PlatformUserDirEnv is UserDirEnv for the running OS; configDir is the XDG_CONFIG_HOME handed to the d2d and env the
// environment built so far.
func PlatformUserDirEnv(configDir string, env []string) []string {
	return UserDirEnv(runtime.GOOS, configDir, env)
}
