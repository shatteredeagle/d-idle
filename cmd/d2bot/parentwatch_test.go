package main

import "testing"

// Without DIDLE_PARENT_WATCH nothing may start (Linux and the container keep Pdeathsig or none).
func TestStartParentWatchOffByDefault(t *testing.T) {
	t.Setenv("DIDLE_PARENT_WATCH", "")
	startParentWatch(nil) // would panic on the nil logger only if a watch fired
}
