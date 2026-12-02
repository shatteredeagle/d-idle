package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// regExe is runKey through reg.exe (no registry package in the standard library; the plan, section 7.2, chose it).
// Run is the command runner: the real one starts reg.exe with a hidden window, tests pass a fake. U: not run on
// Windows; the argument lists and the output parsing are tested offline.
type regExe struct {
	Run func(args ...string) (out string, code int, err error)
}

const (
	runKeyPath      = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	approvedKeyPath = `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
)

func realReg(args ...string) (string, int, error) {
	cmd := exec.Command("reg.exe", args...)
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode(), nil
	}
	return string(out), 0, err
}

func (r regExe) Get() (string, bool, error) {
	out, code, err := r.Run("query", runKeyPath, "/v", runValueName)
	if err != nil {
		return "", false, err
	}
	if code != 0 { // reg.exe exits 1 when the value (or the key) is absent
		return "", false, nil
	}
	if _, v, ok := regValue(out, "REG_SZ"); ok {
		return v, true, nil
	}
	return "", false, fmt.Errorf("reg query printed no REG_SZ value: %q", strings.TrimSpace(out))
}

func (r regExe) Set(value string) error {
	out, code, err := r.Run("add", runKeyPath, "/v", runValueName, "/t", "REG_SZ", "/d", value, "/f")
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("reg add failed: %s", strings.TrimSpace(out))
	}
	return nil
}

func (r regExe) Delete() error {
	out, code, err := r.Run("delete", runKeyPath, "/v", runValueName, "/f")
	if err != nil {
		return err
	}
	if code != 0 && !strings.Contains(strings.ToLower(out), "unable to find") { // already gone is fine
		return fmt.Errorf("reg delete failed: %s", strings.TrimSpace(out))
	}
	return nil
}

// UserDisabled reads StartupApproved\Run: the first byte of the 12-byte value is even (02, 06) for enabled and odd
// (03, 07) for disabled (S community documentation, U: not checked on Windows 11).
func (r regExe) UserDisabled() (bool, error) {
	out, code, err := r.Run("query", approvedKeyPath, "/v", runValueName)
	if err != nil || code != 0 {
		return false, err
	}
	_, v, ok := regValue(out, "REG_BINARY")
	if !ok || len(v) < 2 {
		return false, nil
	}
	var b byte
	if _, err := fmt.Sscanf(v[:2], "%02x", &b); err != nil {
		return false, nil
	}
	return b&1 == 1, nil
}

// regValue finds the line "    name    TYPE    data" of reg query output and returns the data.
func regValue(out, typ string) (name, data string, ok bool) {
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimRight(ln, "\r")
		i := strings.Index(ln, typ)
		if i < 0 || !strings.HasPrefix(ln, "    ") {
			continue
		}
		return strings.TrimSpace(ln[:i]), strings.TrimSpace(ln[i+len(typ):]), true
	}
	return "", "", false
}
