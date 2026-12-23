package main

import (
	"path/filepath"
	"testing"

	"d2lod-bot/internal/didleupdate"
	"d2lod-bot/internal/watch"
)

func TestNotifyAssignDesk(t *testing.T) {
	p := filepath.Join(t.TempDir(), "didle.json")
	var d watch.NotifyDesk = didleupdate.NewNotifyDesk(p)
	if notifyAPI(d) == nil {
		t.Fatal("routes absent for a real desk")
	}
	if err := d.SetEvent("no-such-kind", true); err == nil {
		t.Fatal("unknown kind accepted")
	}
	if err := d.SetEvent("crash", false); err != nil {
		t.Fatal(err)
	}
	// a fresh desk on the same file sees the stored value
	var d2 watch.NotifyDesk = didleupdate.NewNotifyDesk(p)
	if v, ok := d2.Events()["crash"]; !ok || v {
		t.Fatalf("not persisted: %v", d2.Events())
	}
}
