package d2denv

import "runtime"

// userDirEnv returns the extra environment that points the d2d at the instance home's config dir on macOS.
// V (fork userdir.hpp, read, card macfleet): macOS d2d ignores XDG_CONFIG_HOME and uses ~/Library/Preferences/d2d unless
// D2D_USER_DIR is set; Linux and Windows are unchanged (nil), the path is the one d2scenario stages saves in
// (<home>/config/d2d). Card maclab.
func userDirEnv(goos, home string) []string {
	if goos != "darwin" || home == "" {
		return nil
	}
	return []string{"D2D_USER_DIR=" + home + "/config/d2d"}
}

func platformUserDirEnv(home string) []string { return userDirEnv(runtime.GOOS, home) }
