package main

import (
	"reflect"
	"testing"
	"time"
)

func TestPaceCPUAttrs(t *testing.T) {
	got := paceCPUAttrs(func() (float64, bool) { return 90, true }, 30*time.Minute)
	want := []any{"cpu_s", 90.0, "cpu_s_per_game_hour", 180.0}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	// no virtual time yet: cumulative only, no division by zero
	if got := paceCPUAttrs(func() (float64, bool) { return 5, true }, 0); !reflect.DeepEqual(got, []any{"cpu_s", 5.0}) {
		t.Fatalf("zero virtual: %v", got)
	}
	// platform without the counter: absent
	if got := paceCPUAttrs(func() (float64, bool) { return 0, false }, time.Hour); got != nil {
		t.Fatalf("absent: %v", got)
	}
}

func TestParseProcStatCPU(t *testing.T) {
	// comm holds a space and a paren; utime 250, stime 50 ticks
	line := "42 (d2bot (x)) S 1 2 3 4 5 6 7 8 9 10 250 50 0 0 20 0 1 0 100 0 0"
	if v, ok := parseProcStatCPU([]byte(line)); !ok || v != 3 {
		t.Fatalf("got %v %v", v, ok)
	}
	if _, ok := parseProcStatCPU([]byte("garbage")); ok {
		t.Fatal("garbage parsed")
	}
}
