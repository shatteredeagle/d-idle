package main

import (
	"os"
	"time"
)

// A tap started by the bundle launcher must not outlive it for good. It cannot get Pdeathsig (the bot saves and quits
// d2d THROUGH the tap after the launcher died, and the kernel would kill the tap at the same moment), so with
// D2DVIEW_PARENT_GRACE=<duration> it notices that its parent changed (the launcher died; Linux reparents it) and ends
// itself once the grace, longer than the bot's worst-case shutdown, has passed. The launcher's next-start sweep stays
// the backstop. Unset: no watch (container, lab, manual use).

// watchParent calls exit once the parent pid differs from the one at start and grace has passed. Seams for the test.
func watchParent(getppid func() int, grace time.Duration, tick func() <-chan time.Time, after func(time.Duration) <-chan time.Time, exit func()) {
	start := getppid()
	for range tick() {
		if getppid() != start {
			<-after(grace)
			exit()
			return
		}
	}
}

func startParentWatch() {
	g, err := time.ParseDuration(os.Getenv("D2DVIEW_PARENT_GRACE"))
	if err != nil || g <= 0 || !parentWatchSupported {
		return
	}
	tick := make(chan time.Time)
	go func() {
		for {
			time.Sleep(2 * time.Second)
			tick <- time.Now()
		}
	}()
	go watchParent(os.Getppid, g, func() <-chan time.Time { return tick }, time.After, func() { os.Exit(0) })
}
