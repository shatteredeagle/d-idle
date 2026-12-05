//go:build windows

package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// The Windows tray (tray.go): a hidden top-level window owns one notification-area icon (Shell_NotifyIconW), a 2 s timer reads
// the status, a right click shows the menu. Standard library only: user32 and shell32 through syscall. The icons are the system's
// stock icons (no resource in the bundle). U: written and cross-compiled only, never run on Windows; the drill checklist in
// docs/standalone-windows.md section 11 says what to look at.

var (
	trayUser32  = syscall.NewLazyDLL("user32.dll")
	trayShell32 = syscall.NewLazyDLL("shell32.dll")
	trayKernel  = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClassEx   = trayUser32.NewProc("RegisterClassExW")
	pCreateWindowEx    = trayUser32.NewProc("CreateWindowExW")
	pDefWindowProc     = trayUser32.NewProc("DefWindowProcW")
	pGetMessage        = trayUser32.NewProc("GetMessageW")
	pTranslateMessage  = trayUser32.NewProc("TranslateMessage")
	pDispatchMessage   = trayUser32.NewProc("DispatchMessageW")
	pPostQuitMessage   = trayUser32.NewProc("PostQuitMessage")
	pPostMessage       = trayUser32.NewProc("PostMessageW")
	pDestroyWindow     = trayUser32.NewProc("DestroyWindow")
	pSetTimer          = trayUser32.NewProc("SetTimer")
	pLoadIcon          = trayUser32.NewProc("LoadIconW")
	pCreatePopupMenu   = trayUser32.NewProc("CreatePopupMenu")
	pAppendMenu        = trayUser32.NewProc("AppendMenuW")
	pTrackPopupMenu    = trayUser32.NewProc("TrackPopupMenu")
	pDestroyMenu       = trayUser32.NewProc("DestroyMenu")
	pGetCursorPos      = trayUser32.NewProc("GetCursorPos")
	pSetForeground     = trayUser32.NewProc("SetForegroundWindow")
	pRegisterWinMsg    = trayUser32.NewProc("RegisterWindowMessageW")
	pShellNotifyIcon   = trayShell32.NewProc("Shell_NotifyIconW")
	pGetModuleHandleEx = trayKernel.NewProc("GetModuleHandleW")
)

const (
	wmDestroy    = 0x0002
	wmEndSession = 0x0016 // logoff or shutdown: end with the session, no orphan
	wmCommand    = 0x0111
	wmTimer      = 0x0113
	wmUser       = 0x0400
	wmTrayCB     = wmUser + 1
	wmTrayQuit   = wmUser + 2 // posted from the Go side to end the loop
	wmRButtonU   = 0x0205
	wmLButtonU   = 0x0202

	nimAdd, nimModify, nimDelete = 0, 1, 2
	nifMessage, nifIcon, nifTip  = 0x1, 0x2, 0x4

	mfString, mfGrayed, mfChecked, mfSeparator = 0x0, 0x1, 0x8, 0x800
	tpmRightButton, tpmReturnCmd               = 0x2, 0x100

	idiApplication, idiError, idiWarning, idiInformation = 32512, 32513, 32515, 32516
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type point struct{ X, Y int32 }

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        syscall.GUID
	BalloonIcon     uintptr
}

// trayState is the one tray of this process; the window procedure is a package-level callback, so it reaches it here.
var trayState struct {
	app       *trayApp
	ctx       context.Context
	hwnd      uintptr
	nid       notifyIconData
	icons     map[string]uintptr
	taskbarCr uint32
	kind, tip string
	every     time.Duration // the poll timer now set
	done      bool
}

func runTrayUI(ctx context.Context, app *trayApp) error {
	runtime.LockOSThread() // a window belongs to the thread that made it, and that thread runs its messages
	defer runtime.UnlockOSThread()
	if release, err := AcquireLock(filepath.Join(app.Data, "tray.lock")); err != nil {
		return nil // another tray for this data folder
	} else {
		defer release()
	}
	st := &trayState
	st.app, st.ctx = app, ctx
	st.icons = map[string]uintptr{}
	for k, id := range map[string]uintptr{iconIdle: idiApplication, iconBusy: idiApplication, iconOK: idiInformation, iconAttention: idiWarning, iconError: idiError} {
		h, _, _ := pLoadIcon.Call(0, id)
		st.icons[k] = h
	}
	inst, _, _ := pGetModuleHandleEx.Call(0)
	name, _ := syscall.UTF16PtrFromString("didleTrayWindow")
	cls := wndClassEx{Instance: inst, WndProc: syscall.NewCallback(trayWndProc), ClassName: name}
	cls.Size = uint32(unsafe.Sizeof(cls))
	if r, _, err := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&cls))); r == 0 {
		return err
	}
	title, _ := syscall.UTF16PtrFromString("d.idle")
	hwnd, _, err := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	if hwnd == 0 {
		return err
	}
	st.hwnd = hwnd
	msg, _ := syscall.UTF16PtrFromString("TaskbarCreated") // Explorer restarted: the icon has to be added again
	r, _, _ := pRegisterWinMsg.Call(uintptr(unsafe.Pointer(msg)))
	st.taskbarCr = uint32(r)

	app.OnExit = func() { pPostMessage.Call(hwnd, wmTrayQuit, 0, 0) } // Quit d.idle: after the stop completed
	s, _ := app.Tick()
	trayPaint(app.State(s), nimAdd)
	st.every = trayPoll
	pSetTimer.Call(hwnd, 1, uintptr(trayPoll/1e6), 0)
	go func() { // ends the loop when the process is asked to stop
		<-ctx.Done()
		pPostMessage.Call(hwnd, wmTrayQuit, 0, 0)
	}()
	var m winMsg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

// trayPaint sets the icon and tooltip from the status (add or modify). Only a changed icon or tooltip is sent.
func trayPaint(ms ModelState, op uintptr) {
	st := &trayState
	kind, tip := ms.Icon, ms.Tooltip
	if op == nimModify && kind == st.kind && tip == st.tip {
		return
	}
	st.kind, st.tip = kind, tip
	st.nid = notifyIconData{Hwnd: st.hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: wmTrayCB, Icon: st.icons[kind]}
	st.nid.Size = uint32(unsafe.Sizeof(st.nid))
	t, _ := syscall.UTF16FromString(tip)
	copy(st.nid.Tip[:], t)
	pShellNotifyIcon.Call(op, uintptr(unsafe.Pointer(&st.nid)))
}

func trayQuit() {
	st := &trayState
	if st.done {
		return
	}
	st.done = true
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&st.nid)))
	pDestroyWindow.Call(st.hwnd)
}

func trayWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	st := &trayState
	switch uint32(msg) {
	case wmTimer:
		s, more := st.app.Tick()
		if !more {
			trayQuit()
			return 0
		}
		trayPaint(st.app.State(s), nimModify)
		trayRetime() // 500 ms while Start or Stop settles
		return 0
	case wmTrayCB:
		if uint32(lparam) == wmRButtonU || uint32(lparam) == wmLButtonU {
			trayMenu(hwnd)
		}
		return 0
	case wmTrayQuit, wmEndSession:
		trayQuit()
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	if st.taskbarCr != 0 && uint32(msg) == st.taskbarCr {
		trayPaint(st.app.State(st.app.lastStatus()), nimAdd)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wparam, lparam)
	return r
}

func trayMenu(hwnd uintptr) {
	st := &trayState
	// the shared menu model (tray_model.go): the autostart row is read when the menu opens, not at every poll
	m := st.app.Model()
	trayPaint(m.State, nimModify) // refresh when the menu opens
	menu, _, _ := pCreatePopupMenu.Call()
	defer pDestroyMenu.Call(menu)
	for i, it := range m.Items {
		switch {
		case it.Hidden:
			continue
		case it.Type == "separator":
			pAppendMenu.Call(menu, mfSeparator, 0, 0)
			continue
		}
		flags := uintptr(mfString)
		if !it.Enabled {
			flags |= mfGrayed
		}
		if it.Checked {
			flags |= mfChecked
		}
		l, _ := syscall.UTF16PtrFromString(it.Label)
		pAppendMenu.Call(menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(l)))
	}
	var p point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	pSetForeground.Call(hwnd) // else the menu does not close when the user clicks elsewhere
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(p.X), uintptr(p.Y), 0, hwnd, 0)
	if i := int(cmd) - 1; i >= 0 && i < len(m.Items) {
		if st.app.RunAction(st.ctx, m.Items[i].Action) {
			trayQuit()
			return
		}
		trayPaint(st.app.Model().State, nimModify) // "Stopping..." at once
		trayRetime()
	}
}

// trayRetime sets the poll timer to the app's interval when it changed.
func trayRetime() {
	st := &trayState
	if d := st.app.Interval(); d != st.every {
		st.every = d
		pSetTimer.Call(st.hwnd, 1, uintptr(d/1e6), 0)
	}
}

// realStartTray starts the hidden helper `didle tray run` for this data folder and lets it go. A failure is not an error of
// the launcher: the tray is a convenience.
func realStartTray(exe, data string) {
	cmd := exec.Command(exe, "--data", data, "tray", "run")
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return
	}
	_ = cmd.Process.Release()
}
