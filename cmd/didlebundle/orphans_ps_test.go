package main

import (
	"testing"
	"time"
)

const psListSample = `    1 Mon Dec  1 08:00:00 2026 /sbin/launchd
 4321 Thu Dec  3 10:00:00 2026 /Volumes/Mac/me/Library/Application Support/didle/bin/d2bot
 4322 Thu Dec  3 10:00:05 2026 /Volumes/Mac/me/Library/Application Support/didle/d2d/d2d
 4400 Thu Dec  3 10:00:09 2026 /usr/local/bin/d2bot
 4500 Thu Dec  3 10:01:00 2026 /Volumes/Mac/me/Library/Application Support/didle/bin/d2dview
 bad line
`

const psEnvSample = ` 4321 /x/d2bot --addr :1 HOME=/Volumes/Mac/me DIDLE_DATA=/Volumes/Mac/me/Library/Application Support/didle/data PATH=/usr/bin
 4322 /x/d2d D2D_DATA=/g DIDLE_DATA=/Volumes/Mac/me/Library/Application Support/didle/data
 4400 /usr/local/bin/d2bot DIDLE_DATA=/Volumes/Mac/me/Library/Application Support/didle/data
 4500 /x/d2dview DIDLE_DATA=/elsewhere
`

func TestBundleProcsFromPS(t *testing.T) {
	skipOnWindows(t, "parses ps output of a Linux or macOS host")
	rows := parsePsList(psListSample, time.UTC)
	if len(rows) != 5 {
		t.Fatalf("rows %d", len(rows))
	}
	if rows[1].Exe != "/Volumes/Mac/me/Library/Application Support/didle/bin/d2bot" || rows[1].Start == 0 {
		t.Fatalf("row %+v", rows[1])
	}
	root := "/Volumes/Mac/me/Library/Application Support/didle"
	got := bundleProcsFromPS(rows, parsePsEnv(psEnvSample), root+"/data", root, 99999)
	// 4400 runs a file outside the bundle, 4500 belongs to another data folder: left alone.
	if len(got) != 2 || got[0].PID != 4321 || got[0].Name != "d2bot" || got[1].PID != 4322 || got[1].Name != "d2d" {
		t.Fatalf("got %+v", got)
	}
	if again := bundleProcsFromPS(rows, parsePsEnv(psEnvSample), root+"/data", root, 4321); len(again) != 1 {
		t.Fatalf("self not skipped: %+v", again)
	}
}

func TestHasDataEnvWholeVariable(t *testing.T) {
	skipOnWindows(t, "compares ps environment text of a Linux or macOS host")
	if hasDataEnv("x XDIDLE_DATA=/d y", "/d") || hasDataEnv("x DIDLE_DATA=/dd y", "/d") || hasDataEnv("", "/d") {
		t.Error("partial match accepted")
	}
	if !hasDataEnv("DIDLE_DATA=/d", "/d/") {
		t.Error("exact value at the end rejected")
	}
}
