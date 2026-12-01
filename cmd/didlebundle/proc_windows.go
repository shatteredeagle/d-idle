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
	createNewProcessGroup = 0x00000200 // CREATE_NEW_PROCESS_GROUP: the child can be sent CTRL_BREAK on its own
	ctrlBreakEvent        = 1
	processSetQuota       = 0x0100 // PROCESS_SET_QUOTA, with PROCESS_TERMINATE what AssignProcessToJobObject needs
)

// childAttrs puts each child in its own process group so a CTRL_BREAK reaches only that child.
func childAttrs(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewProcessGroup}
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

// securePath makes a file or folder private to the current user with icacls (Windows ignores the 0600 mode). Best
// effort: a failure is not fatal because the user profile folders are private already.
func securePath(path string, dir bool) {
	user := currentUser(os.Getenv)
	if user == "" {
		return
	}
	_ = exec.Command("icacls", aclArgs(path, user, dir)...).Run()
}
