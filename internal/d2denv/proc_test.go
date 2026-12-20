package d2denv

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dinput"
)

// The shutdown path (ExitGame) must not start a d2d: the Bin here is a script that leaves a marker when it runs. A
// managed Proc with a dead socket makes save and quit fail at once, which is the worst case for the old code (LeaveGame
// with Reenter went on to EnterGame whatever the save said).
func TestExitGameStartsNoProcess(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "started")
	bin := filepath.Join(dir, "fake-d2d")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\ntouch "+marker+"\nsleep 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(dir, "d2d.sock")
	newCycler := func() *Cycler {
		p := &Proc{C: d2dctl.New(sock, d2dctl.Options{Timeout: 200 * time.Millisecond}), Bin: bin, Sock: sock, Home: dir}
		return &Cycler{P: p, Spec: d2dinput.Spec{Name: "Dety"}, Reenter: true, Timeout: 300 * time.Millisecond}
	}
	_ = newCycler().ExitGame(context.Background())
	time.Sleep(300 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("ExitGame started a process")
	}
	// the control: the old shutdown call does start one, so the marker check above can fail
	err := newCycler().LeaveGame(context.Background())
	t.Logf("control LeaveGame: %v", err)
	if _, err := os.Stat(marker); err != nil {
		t.Skipf("control: LeaveGame did not start the fake d2d here (%v); the check above proves nothing", err)
	}
}

// WaitInGame's state polls run on a wall timer, so they must not reach the journal: only the click that follows does.
func TestWaitInGameLeavesNoStateInJournal(t *testing.T) {
	srv, p := startFake(t)
	be, err := Build(context.Background(), Config{Sock: p, Log: quiet(), ID: "t"})
	if err != nil {
		t.Fatal(err)
	}
	defer be.Close()
	path := t.TempDir() + "/j"
	if err := be.Proc.C.OpenJournal(path, 0); err != nil {
		t.Fatal(err)
	}
	if err := be.Proc.WaitInGame(context.Background(), 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := be.Proc.C.CloseJournal(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if strings.Contains(string(b), "\tstate\t") {
		t.Fatalf("state poll journaled:\n%s", b)
	}
	if !strings.Contains(strings.Join(srv.Lines(), ","), "state") {
		t.Fatal("no state poll went over the wire")
	}
}
