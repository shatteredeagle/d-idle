package d2dctl

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// portalio: a transport error under a cancelled context names who cancelled it, and still unwraps to the ctx error.
func TestWithCtxErrNamesTheCanceller(t *testing.T) {
	io := errors.New("read unix: i/o timeout")
	ctx, cancel := context.WithCancelCause(context.Background())
	if got := withCtxErr(ctx, io); got != io {
		t.Fatalf("live ctx changed the error: %v", got)
	}
	cancel(errors.New("bot: safety crowd-abandon"))
	got := withCtxErr(ctx, io)
	if !errors.Is(got, context.Canceled) || !strings.Contains(got.Error(), "bot: safety crowd-abandon") || !strings.Contains(got.Error(), "i/o timeout") {
		t.Fatalf("got %q", got)
	}
	plain, c2 := context.WithCancel(context.Background())
	c2()
	if s := withCtxErr(plain, io).Error(); strings.Contains(s, "cause") {
		t.Fatalf("no cause expected: %q", s)
	}
}
