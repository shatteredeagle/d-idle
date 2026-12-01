//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// U: not run on Windows; it compiles (GOOS=windows go build/vet) and the policy around it is tested on Linux with
// SnapshotSampler. API shapes are S (Microsoft docs): CreateToolhelp32Snapshot, Process32FirstW/NextW,
// OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION), K32GetProcessMemoryInfo (the kernel32 export of psapi).
var (
	procSnapshot   = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcFirst  = kernel32.NewProc("Process32FirstW")
	procProcNext   = kernel32.NewProc("Process32NextW")
	procGetMemInfo = kernel32.NewProc("K32GetProcessMemoryInfo")
)

const (
	th32csSnapProcess       = 0x2
	processQueryLimitedInfo = 0x1000
)

// processEntry32W mirrors PROCESSENTRY32W (tlhelp32.h).
type processEntry32W struct {
	Size            uint32
	Usage           uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	Threads         uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

// processMemoryCounters mirrors PROCESS_MEMORY_COUNTERS (psapi.h).
type processMemoryCounters struct {
	CB                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

func platformSampler(rootPid int) func() (uint64, int, bool) {
	return SnapshotSampler(windowsSnapshot, rootPid, "d2d")
}

func windowsSnapshot() ([]ProcInfo, error) {
	h, _, e := procSnapshot.Call(th32csSnapProcess, 0)
	if h == uintptr(syscall.InvalidHandle) {
		return nil, e
	}
	defer syscall.CloseHandle(syscall.Handle(h))
	pe := processEntry32W{Size: uint32(unsafe.Sizeof(processEntry32W{}))}
	var out []ProcInfo
	r, _, _ := procProcFirst.Call(h, uintptr(unsafe.Pointer(&pe)))
	for r != 0 {
		out = append(out, ProcInfo{
			Pid: int(pe.ProcessID), Ppid: int(pe.ParentProcessID),
			Name: syscall.UTF16ToString(pe.ExeFile[:]), RSS: workingSet(pe.ProcessID),
		})
		r, _, _ = procProcNext.Call(h, uintptr(unsafe.Pointer(&pe)))
	}
	return out, nil
}

// workingSet is 0 when the process cannot be opened (system processes); only d2d matters and it is ours.
func workingSet(pid uint32) uint64 {
	h, err := syscall.OpenProcess(processQueryLimitedInfo, false, pid)
	if err != nil {
		return 0
	}
	defer syscall.CloseHandle(h)
	var c processMemoryCounters
	c.CB = uint32(unsafe.Sizeof(c))
	if r, _, _ := procGetMemInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&c)), uintptr(c.CB)); r == 0 {
		return 0
	}
	return uint64(c.WorkingSetSize)
}
