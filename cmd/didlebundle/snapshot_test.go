package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSnapshotSampler(t *testing.T) {
	list := []ProcInfo{
		{Pid: 10, Ppid: 1, Name: "bot.exe"},
		{Pid: 20, Ppid: 10, Name: "wrap.exe"},
		{Pid: 30, Ppid: 20, Name: "D2D.EXE", RSS: 4 << 30},
		{Pid: 40, Ppid: 99, Name: "d2d.exe", RSS: 9 << 30}, // not ours
	}
	rss, pid, ok := SnapshotSampler(func() ([]ProcInfo, error) { return list, nil }, 10, "d2d")()
	if !ok || pid != 30 || rss != 4<<30 {
		t.Fatalf("got %d %d %v", rss, pid, ok)
	}
	if _, _, ok := SnapshotSampler(func() ([]ProcInfo, error) { return nil, errors.New("x") }, 10, "d2d")(); ok {
		t.Fatal("a snapshot error must report no engine")
	}
}

// The shared policy with the snapshot sampler: three samples above the limit kill once.
func TestSnapshotSamplerPolicy(t *testing.T) {
	var killed []int
	n := 0
	ctx, cancel := context.WithCancel(context.Background())
	Watch(ctx, WatchOpts{
		Limit: 3 << 30,
		Sample: SnapshotSampler(func() ([]ProcInfo, error) {
			n++
			if n == DefaultRSSStrikes {
				cancel()
			}
			return []ProcInfo{{Pid: 5, Ppid: 1, Name: "d2d.exe", RSS: 4 << 30}}, nil
		}, 1, "d2d"),
		Kill: func(pid int) error { killed = append(killed, pid); return nil },
		// Once cancelled, never offer a ready tick: with both channels ready select picks at random and
		// the watchdog could sample (and kill) again.
		After: func(time.Duration) <-chan time.Time {
			if ctx.Err() != nil {
				return nil
			}
			c := make(chan time.Time, 1)
			c <- time.Time{}
			return c
		},
	})
	if len(killed) != 1 || killed[0] != 5 {
		t.Fatalf("killed %v", killed)
	}
}
