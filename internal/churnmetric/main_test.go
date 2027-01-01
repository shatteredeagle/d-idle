package main

import (
	"strings"
	"testing"
)

func l(ts, body string) string {
	return `{"time":"2027-01-01T10:` + ts + `.000000000-05:00","level":"INFO",` + body + "}\n"
}

// Two builds below: a Barbarian that portals out at full belt and buys nothing, a Sorceress that leaves with 2 potions and buys.
func barbLog() string {
	return l("00:00", `"msg":"minute"`) + l("00:30", `"msg":"minute"`) +
		l("01:00", `"msg":"safety decision","action":"town-portal","emitter":"guard","heal":12`) +
		l("01:01", `"msg":"town entry","emitter":"guard","cause":"town-portal"`) +
		l("01:02", `"msg":"shop: visit","spent":0`) + // reading B and A
		l("02:00", `"msg":"safety decision","action":"town-portal","emitter":"guard","heal":12`) +
		l("02:01", `"msg":"town entry","emitter":"guard","cause":"town-portal"`) + // no shop line: reading A only
		l("03:00", `"msg":"safety decision","action":"town-portal","emitter":"guard","heal":12`) +
		l("03:01", `"msg":"shop: visit","spent":90`) + // spent: not wasted
		l("04:00", `"msg":"safety decision","action":"town-portal","emitter":"guard","heal":3`) + // belt low
		l("04:01", `"msg":"shop: visit","spent":0`) +
		l("05:00", `"msg":"safety decision","action":"leave-game","emitter":"guard","heal":12`)
}

func sorcLog() string {
	return l("00:00", `"msg":"minute"`) + l("01:00", `"msg":"minute"`) + l("02:00", `"msg":"minute"`) + l("03:00", `"msg":"minute"`) +
		l("03:10", `"msg":"safety decision","action":"town-portal","emitter":"guard","heal":2`) +
		l("03:11", `"msg":"town entry","emitter":"guard"`) +
		l("03:12", `"msg":"shop: visit","spent":40`) +
		l("03:30", `"msg":"town entry","emitter":"plan","cause":"town_trip"`)
}

func TestBarbarianAndSorceress(t *testing.T) {
	b, _ := Scan(strings.NewReader(barbLog()))
	if b.GameMin != 2 || b.Entries != 2 || b.Guard != 4 || b.GuardBelt != 3 || b.WastedAny != 2 || b.WastedVisit != 1 {
		t.Fatalf("barbarian %+v", b)
	}
	s, _ := Scan(strings.NewReader(sorcLog()))
	if s.GameMin != 4 || s.Entries != 2 || s.Guard != 1 || s.GuardBelt != 0 || s.WastedAny != 0 || s.WastedVisit != 0 {
		t.Fatalf("sorceress %+v", s)
	}
	if got, want := Format("x", s), "churn arm=x gmin=4 entries=2 entries_per_gmin=0.50 guard=1 guard_belt8=0 wasted_visit=0 wasted_any=0"; got != want {
		t.Fatalf("%q != %q", got, want)
	}
}
