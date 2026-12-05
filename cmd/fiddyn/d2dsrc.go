package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"d2lod-bot/internal/d2dctl"
)

// d2dAPI is the part of *d2dctl.Client the d2d sampler uses (a fake in tests).
type d2dAPI interface {
	Step(ctx context.Context, n int) (d2dctl.ClockInfo, error)
	Do(ctx context.Context, line string) (*d2dctl.Reply, error)
	Monsters(ctx context.Context) (d2dctl.List[d2dctl.Monster], error)
	Missiles(ctx context.Context) (d2dctl.List[d2dctl.Missile], error)
	Drink(ctx context.Context, slot int) error
}

// D2DSampler steps one lockstep tick (25 ticks = one game second) and reads the same things the game.exe sampler reads:
// the hero from "dump player,stats,time" (life raw 24.8 from stats.raw[6], V dump_head_late.json), her from "monsters",
// the missiles from "debug missiles". The poison state is not in the dump: Poi = -1 (the analysis uses the life slope).
type D2DSampler struct {
	C    d2dAPI
	Skip bool // do not step (the first sample of a window reads the state as it is)
	n    int
}

type dumpDoc struct {
	Time struct {
		Frame int64 `json:"frame"`
		Tick  int64 `json:"tick"`
	} `json:"time"`
	Player struct {
		X, Y float64
		Mode string `json:"mode"`
		Life [2]int `json:"life"`
	} `json:"player"`
	Stats struct {
		Raw []int64 `json:"raw"`
	} `json:"stats"`
}

func (d *D2DSampler) Next(ctx context.Context) (Sample, error) {
	if d.n > 0 || !d.Skip {
		if _, err := d.C.Step(ctx, 1); err != nil {
			return Sample{Frame: -1}, fmt.Errorf("step: %w", err)
		}
	}
	d.n++
	var s Sample
	r, err := d.C.Do(ctx, "dump player,stats,time")
	if err != nil {
		return s, fmt.Errorf("dump: %w", err)
	}
	line := strings.TrimSpace(r.Rest)
	for _, l := range r.Lines {
		if strings.TrimSpace(l) != "" {
			line = l
			break
		}
	}
	var doc dumpDoc
	if err := json.Unmarshal([]byte(line), &doc); err != nil {
		return s, fmt.Errorf("dump json: %w", err)
	}
	s.Frame = doc.Time.Tick
	if s.Frame == 0 {
		s.Frame = doc.Time.Frame
	}
	if len(doc.Stats.Raw) > 7 {
		s.HLife, s.HMax = int32(doc.Stats.Raw[6]), int32(doc.Stats.Raw[7])
	} else {
		s.HLife, s.HMax = int32(doc.Player.Life[0])<<8, int32(doc.Player.Life[1])<<8
	}
	s.HX, s.HY = d2dctl.SubTile(doc.Player.X), d2dctl.SubTile(doc.Player.Y)
	s.HMode, s.Poi = -1, -1
	ms, err := d.C.Monsters(ctx)
	if err != nil {
		return s, fmt.Errorf("monsters: %w", err)
	}
	for _, m := range ms.Items {
		if strings.EqualFold(m.Name, "Andariel") || strings.EqualFold(m.ClassID, "andariel") {
			if s.Andy == nil {
				s.Andy = &Andy{ID: uint32(m.Unit), Mode: m.Mode, X: d2dctl.SubTile(m.CellX), Y: d2dctl.SubTile(m.CellY), Life: m.HP.Cur, Max: m.HP.Max}
			}
			continue
		}
		if m.Alive() && dist2(d2dctl.SubTile(m.CellX)-s.HX, d2dctl.SubTile(m.CellY)-s.HY) <= nearRadius*nearRadius {
			s.NB++
		}
	}
	mi, err := d.C.Missiles(ctx)
	if err == nil {
		for _, m := range mi.Items {
			if m.Speed <= 0 { // effects, not missiles in flight (internal/d2dsrc/missiles.go)
				continue
			}
			s.Miss = append(s.Miss, Missile{ID: uint32(m.Unit), Class: m.Class, Owner: uint32(m.OwnerID), OType: m.OwnerType,
				X: d2dctl.SubTile(m.X), Y: d2dctl.SubTile(m.Y), Name: m.Name})
		}
	}
	return s, nil
}

// D2DActor drinks a belt column through the control socket.
type D2DActor struct{ C d2dAPI }

func (a D2DActor) Do(ctx context.Context, what string) error {
	n, err := strconv.Atoi(strings.TrimPrefix(what, "belt"))
	if err != nil || n < 1 || n > 4 {
		return fmt.Errorf("d2d actor: %q", what)
	}
	return a.C.Drink(ctx, n-1)
}
