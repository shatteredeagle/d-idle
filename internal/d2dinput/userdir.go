package d2dinput

import "runtime"

// userDirEnv returns the extra environment that points the d2d at the instance home's config dir on macOS.
// V (fork userdir.hpp, read, card macfleet): macOS d2d ignores XDG_CONFIG_HOME and uses ~/Library/Preferences/d2d unless
// D2D_USER_DIR is set; Linux and Windows are unchanged (nil), the path is the one d2scenario stages saves in
// (<XDG_CONFIG_HOME>/d2d). Card maclab.
func userDirEnv(goos, configDir string) []string {
	if goos != "darwin" || configDir == "" {
		return nil
	}
	return []string{"D2D_USER_DIR=" + configDir + "/d2d"}
}

// PlatformUserDirEnv is userDirEnv for the running OS; configDir is the XDG_CONFIG_HOME handed to the d2d.
func PlatformUserDirEnv(configDir string) []string { return userDirEnv(runtime.GOOS, configDir) }
