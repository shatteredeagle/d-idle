package main

import (
	"strings"
	"testing"
)

func TestDefaultFeedPath(t *testing.T) {
	if got := defaultFeedPath("linux", "/tmp", 1000); got != "/dev/shm/d2dview/frames.ring" {
		t.Errorf("linux: %s", got)
	}
	got := defaultFeedPath("darwin", "/var/folders/ab/cd/T", 501)
	if got != "/var/folders/ab/cd/T/d2dview-501/frames.ring" {
		t.Errorf("darwin: %s", got)
	}
	if strings.Contains(got, "/dev/shm") {
		t.Error("darwin must not use /dev/shm")
	}
}
