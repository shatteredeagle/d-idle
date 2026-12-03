package main

import (
	"testing"
	"time"
)

func TestWatchParent(t *testing.T) {
	ppid := []int{10, 10, 10, 1}
	i := 0
	getppid := func() int {
		v := ppid[min(i, len(ppid)-1)]
		i++
		return v
	}
	ticks := make(chan time.Time, 8)
	for range 6 {
		ticks <- time.Time{}
	}
	graceAsked := make(chan time.Duration, 1)
	exited := make(chan struct{}, 1)
	watchParent(getppid, 90*time.Second, func() <-chan time.Time { return ticks },
		func(d time.Duration) <-chan time.Time {
			graceAsked <- d
			c := make(chan time.Time, 1)
			c <- time.Time{}
			return c
		},
		func() { exited <- struct{}{} })
	if d := <-graceAsked; d != 90*time.Second {
		t.Fatalf("grace %v", d)
	}
	<-exited
}

func TestWatchParentStable(t *testing.T) {
	ticks := make(chan time.Time, 3)
	for range 3 {
		ticks <- time.Time{}
	}
	close(ticks)
	watchParent(func() int { return 10 }, time.Second, func() <-chan time.Time { return ticks },
		func(time.Duration) <-chan time.Time { t.Fatal("grace asked with a stable parent"); return nil },
		func() { t.Fatal("exited with a stable parent") })
}
