package main

import (
	"context"
	"fmt"
	"testing"

	"d2lod-bot/internal/d2dctl"
)

type fakeD2D struct {
	tick   int
	steps  int
	drinks []int
}

func (f *fakeD2D) Step(context.Context, int) (d2dctl.ClockInfo, error) {
	f.tick++
	f.steps++
	return d2dctl.ClockInfo{}, nil
}
func (f *fakeD2D) Do(context.Context, string) (*d2dctl.Reply, error) {
	j := fmt.Sprintf(`{"time":{"frame":%d,"tick":%d},"player":{"x":40.0,"y":20.0,"mode":"NU","life":[8000,8000]},"stats":{"raw":[0,0,0,0,0,0,%d,2048000]}}`, f.tick+10, f.tick, 2048000-f.tick*64)
	return &d2dctl.Reply{Lines: []string{j}}, nil
}
func (f *fakeD2D) Monsters(context.Context) (d2dctl.List[d2dctl.Monster], error) {
	a, _ := d2dctl.ParseMonster("andariel 46.0 20.0 700 300 1024/1024 A1 unique - lvl12 Andariel #77 -")
	z, _ := d2dctl.ParseMonster("zombie1 41.0 20.0 700 300 30/30 NU - - lvl5 Zombie #3 -")
	return d2dctl.List[d2dctl.Monster]{Items: []d2dctl.Monster{a, z}}, nil
}
func (f *fakeD2D) Missiles(context.Context) (d2dctl.List[d2dctl.Missile], error) {
	return d2dctl.List[d2dctl.Missile]{Items: []d2dctl.Missile{{Unit: 5, Class: 300, X: 44, Y: 20, Speed: 3, OwnerType: 1, OwnerID: 77, Name: "andypoisonbolt"}, {Unit: 6, Class: 301, Speed: 0}}}, nil
}
func (f *fakeD2D) Drink(_ context.Context, s int) error { f.drinks = append(f.drinks, s); return nil }

func TestD2DSampler(t *testing.T) {
	f := &fakeD2D{}
	d := &D2DSampler{C: f}
	s, err := d.Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if s.Frame != 1 || s.HLife != 2048000-64 || s.Poi != -1 || s.HX != 200 {
		t.Fatalf("hero %+v", s)
	}
	if s.Andy == nil || s.Andy.ID != 77 || s.Andy.Mode != "A1" || s.Andy.Life != 1024 {
		t.Fatalf("andy %+v", s.Andy)
	}
	if s.NB != 1 {
		t.Fatalf("zombie 5 cells away must count as near: nb %d", s.NB)
	}
	if len(s.Miss) != 1 || s.Miss[0].Name != "andypoisonbolt" || s.Miss[0].X != 220 {
		t.Fatalf("missiles %+v (the speed 0 effect must be dropped)", s.Miss)
	}
}

func TestD2DSamplerSkipFirstStep(t *testing.T) {
	f := &fakeD2D{}
	d := &D2DSampler{C: f, Skip: true}
	d.Next(context.Background())
	d.Next(context.Background())
	if f.steps != 1 {
		t.Fatalf("steps %d, want 1 (the first read does not step)", f.steps)
	}
}

func TestD2DActor(t *testing.T) {
	f := &fakeD2D{}
	a := D2DActor{C: f}
	if err := a.Do(context.Background(), "belt2"); err != nil || len(f.drinks) != 1 || f.drinks[0] != 1 {
		t.Fatalf("%v %v", err, f.drinks)
	}
	if a.Do(context.Background(), "belt9") == nil {
		t.Fatal("belt9 accepted")
	}
}
