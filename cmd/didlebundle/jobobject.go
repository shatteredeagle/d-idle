package main

import "unsafe"

// jobExtendedLimit mirrors JOBOBJECT_EXTENDED_LIMIT_INFORMATION (winnt.h) with natural alignment, so the same Go
// struct has the Windows layout on a 64-bit target. It lives in a file without a build tag so a Linux test pins its
// size (144 bytes on 64-bit Windows, S Microsoft docs; V the test on linux/amd64); only proc_windows.go uses it.
type jobExtendedLimit struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
	IoInfo                  [6]uint64
	ProcessMemoryLimit      uintptr
	JobMemoryLimit          uintptr
	PeakProcessMemoryUsed   uintptr
	PeakJobMemoryUsed       uintptr
}

const (
	jobObjectLimitKillOnJobClose = 0x2000 // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	jobObjectExtendedLimitInfo   = 9      // JobObjectExtendedLimitInformation
)

var jobExtendedLimitSize = unsafe.Sizeof(jobExtendedLimit{})
