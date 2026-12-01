package main

import "strings"

// Pure, OS-parameterised helpers behind the platform files (proc_*.go, lock_*.go, secure_*.go). They take the OS name
// as an argument so Linux tests cover the Windows branches (docs/standalone-windows.md); only the syscalls are in
// build-tagged files.

// exeSuffix is what an executable's file name ends with on goos.
func exeSuffix(goos string) string {
	if goos == "windows" {
		return ".exe"
	}
	return ""
}

// libPathVar is the environment variable the loader of goos reads for extra library folders. Windows also searches
// the folder of the exe first, which is why didlepack puts the DLLs next to d2d.exe; the variable is a second route.
func libPathVar(goos string) string {
	if goos == "windows" {
		return "PATH"
	}
	return "LD_LIBRARY_PATH" // U on macOS (DYLD_FALLBACK_LIBRARY_PATH): its own slice
}

// envKeyEqual compares variable names the way goos does: Windows ignores case ("Path" is the usual spelling).
func envKeyEqual(goos, a, b string) bool {
	if goos == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// browserCmd is the program and arguments that open url in the default browser. Windows uses the URL handler of
// url.dll, not "cmd /c start", so an & in the URL is not parsed by a shell.
func browserCmd(goos, url string) (string, []string) {
	switch goos {
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		return "open", []string{url}
	}
	return "xdg-open", []string{url}
}

// aclArgs are the icacls arguments that make path private to user: no inherited entries, full control for the user
// only. A folder gets inheritance flags so files created later in it are private too. Windows ignores the 0600 mode
// of os.WriteFile, so this is the equivalent (S icacls documentation; U not run on Windows).
func aclArgs(path, user string, dir bool) []string {
	grant := user + ":F"
	if dir {
		grant = user + ":(OI)(CI)F"
	}
	return []string{path, "/inheritance:r", "/grant:r", grant}
}

// currentUser is DOMAIN\USER from the environment ("" when unknown: the caller then skips the ACL step).
func currentUser(getenv func(string) string) string {
	u := getenv("USERNAME")
	if d := getenv("USERDOMAIN"); d != "" && u != "" {
		return d + `\` + u
	}
	return u
}
