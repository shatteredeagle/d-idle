package main

import (
	"math"
	"testing"
)

func TestCandidatesStartOnTheArrivalSideAndKeepTheRadius(t *testing.T) {
	cs := Candidates(100, 100, 100, 160, 6) // arrival due south (+y): the first candidate is straight south of her
	if len(cs) != 24 {
		t.Fatalf("%d candidates", len(cs))
	}
	if math.Abs(cs[0][0]-100) > 1e-9 || math.Abs(cs[0][1]-106) > 1e-9 {
		t.Fatalf("first %v", cs[0])
	}
	for _, c := range cs {
		if d := math.Hypot(c[0]-100, c[1]-100); math.Abs(d-6) > 1e-9 {
			t.Fatalf("radius %v at %v", d, c)
		}
	}
	// the second and third lie 15 degrees to either side of the first
	if cs[1][0] == cs[2][0] {
		t.Fatal("sides not alternating")
	}
}
