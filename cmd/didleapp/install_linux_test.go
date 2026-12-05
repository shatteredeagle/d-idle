package main

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestNoXattrCopied(t *testing.T) {
	in := newInst(t, "0.1.5")
	f := filepath.Join(in.Src, "didle")
	if err := syscall.Setxattr(f, "user.com.apple.quarantine", []byte("0081;0;x;"), 0); err != nil {
		t.Skip("no xattr support here:", err)
	}
	if _, err := in.Ensure(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 64)
	if n, err := syscall.Getxattr(filepath.Join(in.Work, "didle"), "user.com.apple.quarantine", buf); err == nil {
		t.Errorf("quarantine attribute copied (%d bytes)", n)
	}
}
