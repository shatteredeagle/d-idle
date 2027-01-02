package boss

import (
	"context"
	"reflect"
	"testing"
)

type startWorld struct {
	World
	kv []any
}

func (w startWorld) StartFields(context.Context) []any { return w.kv }

func startRun(w World, o Opts) (lines [][]any) {
	o.Log = func(msg string, kv ...any) { lines = append(lines, append([]any{msg}, kv...)) }
	(&runner{s: &Script{Name: "Boss"}, w: w, o: o}).logStart(context.Background())
	return lines
}

// One `boss start gear` line per run carries the boss name and the extension's fields; nothing when there are none.
func TestLogStartTwoBuilds(t *testing.T) {
	builds := map[string][]any{
		"caster": {"torso", "Quilted Armor", "skills", "Fire Bolt:3"},
		"melee":  {"rArm", "Short Sword", "skills", "Bash:1+1"},
	}
	for name, kv := range builds {
		got := startRun(startWorld{kv: kv}, Opts{})
		want := [][]any{append([]any{"boss start gear", "boss", "Boss"}, kv...)}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v want %v", name, got, want)
		}
	}
	if got := startRun(startWorld{}, Opts{}); len(got) != 0 {
		t.Errorf("nil fields logged %v", got)
	}
	if got := startRun(nil, Opts{}); len(got) != 0 { // a World without the extension
		t.Errorf("plain world logged %v", got)
	}
	r := &runner{s: &Script{Name: "Boss"}, w: startWorld{kv: []any{"a", 1}}}
	r.logStart(context.Background()) // no Log: no panic
}
