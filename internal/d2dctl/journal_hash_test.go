package d2dctl_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/d2dctl/fake"
)

func TestCheckpointVerbsIncludeEngineHash(t *testing.T) {
	if d2dctl.CheckpointVerbs[len(d2dctl.CheckpointVerbs)-1] != "hash" {
		t.Fatalf("verbs %v", d2dctl.CheckpointVerbs)
	}
}

// A stock d2d answers err to the lab "hash" verb: the checkpoint still hashes the other replies instead of failing.
func TestCheckpointSkipsHashOnStockD2d(t *testing.T) {
	old := d2dctl.CheckpointVerbs
	d2dctl.CheckpointVerbs = []string{"monsters", "hash"}
	t.Cleanup(func() { d2dctl.CheckpointVerbs = old })
	_, c := start(t, fake.Options{})
	path := filepath.Join(t.TempDir(), "a.jnl")
	if err := c.OpenJournal(path, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Step(ctx(), 120); err != nil {
		t.Fatal(err)
	}
	_ = c.CloseJournal()
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "\nC\t120\t") || strings.Contains(string(b), "fail:") {
		t.Fatalf("journal:\n%s", b)
	}
}
