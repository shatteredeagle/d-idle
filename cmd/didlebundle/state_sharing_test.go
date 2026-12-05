package main

import (
	"errors"
	"os"
	"testing"
)

func TestRetrySharingStopsOnMissingAndOnSuccess(t *testing.T) {
	old := sharingTries
	defer func() { sharingTries = old }()
	sharingTries = 5
	n := 0
	if err := retrySharing(func() error {
		n++
		if n < 3 {
			return errors.New("being used by another process")
		}
		return nil
	}); err != nil || n != 3 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	n = 0
	if err := retrySharing(func() error { n++; return os.ErrNotExist }); !missing(err) || n != 1 {
		t.Fatalf("a missing file must not be retried: n=%d err=%v", n, err)
	}
	n = 0
	if err := retrySharing(func() error { n++; return errors.New("x") }); err == nil || n != 5 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	sharingTries = 1 // non-Windows default: one plain call
	n = 0
	retrySharing(func() error { n++; return errors.New("x") })
	if n != 1 {
		t.Fatalf("n=%d", n)
	}
}
