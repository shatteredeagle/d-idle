package bot

import (
	"bytes"
	"log/slog"
	"testing"

	"d2lod-bot/internal/d2"
)

var reaskClasses = []d2.Class{d2.Sorceress, d2.Paladin}

// reaskRig is the farm-loop rig with its log captured.
func reaskRig(t *testing.T, cl d2.Class) (*rig, *bytes.Buffer) {
	t.Helper()
	g := farmLoopRig(t, cl, 10)
	buf := new(bytes.Buffer)
	g.r.e.Log = slog.New(slog.NewTextHandler(buf, nil))
	return g, buf
}
