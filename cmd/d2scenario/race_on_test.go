//go:build race

package main

// raceEnabled: the race detector slows code five to ten times, so replays of host log files that take minutes plain do not
// fit the gate bound under it (docs/process/timing-tests.md).
const raceEnabled = true
