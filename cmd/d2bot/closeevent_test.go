package main

import (
	"testing"
	"time"
)

func TestSettleWaitAfterCloseEvent(t *testing.T) {
	defer closeEvent.Store(false)
	if settleWait(10*time.Second) != 10*time.Second {
		t.Fatal("normal stop keeps the budget")
	}
	closeEvent.Store(true)
	if settleWait(10*time.Second) != 0 {
		t.Fatal("a close event skips the walk home")
	}
}
