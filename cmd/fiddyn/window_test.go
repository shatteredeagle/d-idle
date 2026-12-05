package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type fakeSampler struct {
	frame  int64
	step   int64 // frames per sample
	andyAt int64 // frame from which she is seen
	dieAt  int64
	clock  *fakeClock
	perS   time.Duration
}

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func (f *fakeSampler) Next(context.Context) (Sample, error) {
	f.frame += f.step
	f.clock.t = f.clock.t.Add(f.perS)
	s := Sample{Frame: f.frame, HLife: 100 << 8, HMax: 100 << 8}
	if f.frame >= f.andyAt {
		s.Andy = &Andy{ID: 1, Mode: "NU", Life: 1024, Max: 1024}
	}
	if f.dieAt > 0 && f.frame >= f.dieAt {
		s.HLife = 0
	}
	return s, nil
}

type recActor struct{ got []string }

func (r *recActor) Do(_ context.Context, w string) error { r.got = append(r.got, w); return nil }

func runWin(t *testing.T, fs *fakeSampler, c Cfg) (Footer, []string, *recActor) {
	t.Helper()
	fs.clock = &fakeClock{t: time.Unix(1000, 0)}
	var buf bytes.Buffer
	w := NewWriter(&buf)
	act := &recActor{}
	f := RunWindow(context.Background(), fs, act, c, w, fs.clock.now)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return f, strings.Split(strings.TrimSpace(buf.String()), "\n"), act
}

func TestRunWindowOK(t *testing.T) {
	fs := &fakeSampler{step: 1, perS: 40 * time.Millisecond}
	acts, _ := ParseActs("10:1,20:2")
	f, lines, act := runWin(t, fs, Cfg{Frames: 30, MinFPS: 24, Acts: acts})
	if f.Void || f.Frames != 29 && f.Frames != 30 {
		t.Fatalf("footer %+v", f)
	}
	if len(act.got) != 2 || act.got[0] != "belt1" || act.got[1] != "belt2" {
		t.Fatalf("actions %v", act.got)
	}
	var last Footer
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &last); err != nil || last.K != "e" {
		t.Fatalf("last line %q", lines[len(lines)-1])
	}
}

func TestRunWindowVoids(t *testing.T) {
	// 100 ms per frame is 10 fps: below 24 -> VOID
	f, _, _ := runWin(t, &fakeSampler{step: 1, perS: 100 * time.Millisecond}, Cfg{Frames: 30, MinFPS: 24})
	if !f.Void || !strings.Contains(f.VoidReason, "fps") {
		t.Fatalf("want fps void, got %+v", f)
	}
	f, _, _ = runWin(t, &fakeSampler{step: 1, perS: 40 * time.Millisecond, andyAt: 1 << 40}, Cfg{Frames: 30})
	if !f.Void || f.VoidReason != "Andariel never seen" {
		t.Fatalf("want andy void, got %+v", f)
	}
	f, _, _ = runWin(t, &fakeSampler{step: 1, perS: 40 * time.Millisecond, dieAt: 10}, Cfg{Frames: 30})
	if !f.Void || !f.HeroDied {
		t.Fatalf("want died void, got %+v", f)
	}
	f, _, _ = runWin(t, &fakeSampler{step: -1, perS: 40 * time.Millisecond}, Cfg{Frames: 30})
	if !f.Void {
		t.Fatalf("a counter that goes back must void: %+v", f)
	}
}

func TestMissedFramesCounted(t *testing.T) {
	f, _, _ := runWin(t, &fakeSampler{step: 2, perS: 40 * time.Millisecond}, Cfg{Frames: 20})
	if f.Missed < 8 {
		t.Fatalf("missed %d, want about 10 (one frame skipped per sample)", f.Missed)
	}
}

func TestParseActs(t *testing.T) {
	if _, err := ParseActs("x"); err == nil {
		t.Fatal("bad action accepted")
	}
	if a, err := ParseActs(""); err != nil || len(a) != 0 {
		t.Fatalf("%v %v", a, err)
	}
}
