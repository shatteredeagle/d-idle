//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"
)

// Windows process control (docs/standalone-windows.md). U: none of this has run on Windows; it compiles (GOOS=windows
// go vet) and the layout of the one struct is pinned by a Linux test.

var (
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	procCreateJobObject     = kernel32.NewProc("CreateJobObjectW")
	procSetInformationJob   = kernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJob  = kernel32.NewProc("AssignProcessToJobObject")
	procGenerateConsoleCtrl = kernel32.NewProc("GenerateConsoleCtrlEvent")
)

const (
	detachedProcess       = 0x00000008 // DETACHED_PROCESS: no console, so no console control events
	createNewProcessGroup = 0x00000200 // CREATE_NEW_PROCESS_GROUP: the child can be sent CTRL_BREAK on its own
	ctrlBreakEvent        = 1
	processSetQuota       = 0x0100 // PROCESS_SET_QUOTA, with PROCESS_TERMINATE what AssignProcessToJobObject needs
)

// childAttrs puts each child in its own process group so a CTRL_BREAK reaches only that child. A child that takes no
// part in the graceful stop (the tap) gets no console at all: a Break sent to the whole console (a user's Ctrl+Break,
// a script) then cannot end it before the bot has saved through it (V on Windows 11, drill 2026-12-01 re-run).
func childAttrs(cmd *exec.Cmd, noConsole bool) {
	flags := uint32(createNewProcessGroup)
	if noConsole {
		flags |= detachedProcess
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
}

var (
	jobOnce sync.Once
	job     syscall.Handle
	jobErr  error
)

// theJob is one Job Object for the whole launcher, kill-on-close: when the launcher exits or is killed the handle
// closes and Windows kills every process in the job, d2d included (the orphan control Linux gets from Pdeathsig).
func theJob() (syscall.Handle, error) {
	jobOnce.Do(func() {
		h, _, e := procCreateJobObject.Call(0, 0)
		if h == 0 {
			jobErr = fmt.Errorf("CreateJobObject: %w", e)
			return
		}
		info := jobExtendedLimit{LimitFlags: jobObjectLimitKillOnJobClose}
		r, _, e := procSetInformationJob.Call(h, jobObjectExtendedLimitInfo, uintptr(unsafe.Pointer(&info)), jobExtendedLimitSize)
		if r == 0 {
			jobErr = fmt.Errorf("SetInformationJobObject: %w", e)
			return
		}
		job = syscall.Handle(h)
	})
	return job, jobErr
}

// afterStart assigns the started child to the job. A grandchild started before this call would escape the job (d2bot
// starts d2d only after it is up, so the window is closed in practice, U).
func afterStart(cmd *exec.Cmd) error {
	j, err := theJob()
	if err != nil {
		return err
	}
	h, err := syscall.OpenProcess(processSetQuota|syscall.PROCESS_TERMINATE, false, uint32(cmd.Process.Pid))
	if err != nil {
		return fmt.Errorf("OpenProcess: %w", err)
	}
	defer syscall.CloseHandle(h)
	if r, _, e := procAssignProcessToJob.Call(uintptr(j), uintptr(h)); r == 0 {
		return fmt.Errorf("AssignProcessToJobObject: %w", e)
	}
	return nil
}

// terminateProc is the graceful stop: CTRL_BREAK to the child's process group, which Go delivers as os.Interrupt
// (d2bot and d2dview both handle it; os.Process.Signal(Interrupt) is not implemented on Windows). It needs the
// launcher to own a console. Without one the call fails and the child is killed instead, which skips the hero save (U).
func terminateProc(p *os.Process) error {
	if r, _, e := procGenerateConsoleCtrl.Call(ctrlBreakEvent, uintptr(p.Pid)); r == 0 {
		if kerr := p.Kill(); kerr != nil {
			return kerr
		}
		return fmt.Errorf("no CTRL_BREAK (%v); killed the process", e)
	}
	return nil
}

// securePath makes a file or folder private to the current user (Windows ignores the 0600 mode). The ACL is set with
// SetNamedSecurityInfo and a PROTECTED dacl so no inherited entry survives (the icacls-only version left the inherited
// Administrators entry on watch.token in the 2026-12-01 drill); icacls /inheritance:r is the fallback. Best effort: a
// failure is not fatal because the user profile folders are private already.
func securePath(path string, dir bool) {
	if setPrivateACL(path, dir) == nil {
		return
	}
	user := currentUser(os.Getenv)
	if user == "" {
		return
	}
	_ = exec.Command("icacls", aclArgs(path, user, dir)...).Run()
}

var (
	advapi32                      = syscall.NewLazyDLL("advapi32.dll")
	procConvertStringSD           = advapi32.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
	procGetSecurityDescriptorDacl = advapi32.NewProc("GetSecurityDescriptorDacl")
	procSetNamedSecurityInfo      = advapi32.NewProc("SetNamedSecurityInfoW")
)

const (
	seFileObject              = 1
	daclSecurityInformation   = 0x4
	protectedDaclSecurityInfo = 0x80000000
	sddlRevision1             = 1
	currentProcess            = syscall.Handle(^uintptr(0)) // the pseudo handle -1
)

func setPrivateACL(path string, dir bool) error {
	var tok syscall.Token
	if err := syscall.OpenProcessToken(currentProcess, syscall.TOKEN_QUERY, &tok); err != nil {
		return err
	}
	defer tok.Close()
	u, err := tok.GetTokenUser()
	if err != nil {
		return err
	}
	sid, err := u.User.Sid.String()
	if err != nil {
		return err
	}
	sddl, err := syscall.UTF16PtrFromString(aclSDDL(sid, dir))
	if err != nil {
		return err
	}
	var sd uintptr
	if r, _, e := procConvertStringSD.Call(uintptr(unsafe.Pointer(sddl)), sddlRevision1, uintptr(unsafe.Pointer(&sd)), 0); r == 0 {
		return fmt.Errorf("ConvertStringSecurityDescriptor: %w", e)
	}
	defer syscall.LocalFree(syscall.Handle(sd))
	var present, defaulted uint32
	var dacl uintptr
	if r, _, e := procGetSecurityDescriptorDacl.Call(sd, uintptr(unsafe.Pointer(&present)), uintptr(unsafe.Pointer(&dacl)), uintptr(unsafe.Pointer(&defaulted))); r == 0 || present == 0 {
		return fmt.Errorf("GetSecurityDescriptorDacl: %v", e)
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// SetNamedSecurityInfo returns the Win32 error code itself, not a bool.
	if r, _, _ := procSetNamedSecurityInfo.Call(uintptr(unsafe.Pointer(p)), seFileObject, daclSecurityInformation|protectedDaclSecurityInfo, 0, 0, dacl, 0); r != 0 {
		return fmt.Errorf("SetNamedSecurityInfo: error %d", r)
	}
	return nil
}

// killTree: the kill-on-close job object ends the whole tree when the launcher exits; killing the child itself is
// the most a single stop can do here.
func killTree(p *os.Process) error { return p.Kill() }
