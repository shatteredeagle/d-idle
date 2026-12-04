package main

import (
	"errors"
	"strings"
	"testing"
)

func TestNotifyCommandDarwin(t *testing.T) {
	look := func(n string) (string, error) { return "/usr/bin/" + n, nil }
	name, args, env, ok := notifyCommand("darwin", look, `He said "hi" \ $(rm)`, "-body\nline2")
	if !ok || name != "/usr/bin/osascript" || env != nil {
		t.Fatalf("%v %q %v", ok, name, env)
	}
	script := strings.Join(args[:6], " ")
	if strings.Contains(script, "hi") || strings.Contains(script, "rm") || !strings.Contains(script, "display notification") {
		t.Errorf("text leaked into the script: %q", script)
	}
	title, body := args[len(args)-2], args[len(args)-1]
	if title != `He said "hi" \ $(rm)` || body != " -body line2" {
		t.Errorf("title %q body %q", title, body)
	}
	if _, _, _, ok := notifyCommand("darwin", func(string) (string, error) { return "", errors.New("none") }, "t", "b"); ok {
		t.Error("sends without osascript")
	}
}
