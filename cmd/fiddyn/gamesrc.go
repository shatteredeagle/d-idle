package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/mem"
)

// reader is what the game.exe sampler needs of d2.Reader (a fake in tests).
type reader interface {
	Player() (*d2.Player, error)
	Units(typ int) ([]d2.Unit, error)
}

// statsOfInterest are the raw stat ids logged for the hero (V ids from internal/d2 stats and docs/research/boss-fidelity
// section 2 E13: 0x4a = 74 is the regeneration stat poison and potions share; 45 poison resist; 57-59 poison damage and
// length; 110 poison length reduction (U which of them the player list carries while poisoned: the first rehearsal shows)).
var statsOfInterest = []int{6, 7, 45, 57, 58, 59, 74, 110}

// GameSampler reads game.exe through memory. Poll waits between reads (wall time); Frame reads the frame counter.
type GameSampler struct {
	R     reader
	Frame func() (int64, error) // nil or error: Frame -1
	Poll  time.Duration
	Sleep func(time.Duration)
	// Heroless is the player's unit id when known; missiles of the hero are dropped.
	last time.Time
}

func (g *GameSampler) Next(ctx context.Context) (Sample, error) {
	if g.Poll > 0 {
		sl := g.Sleep
		if sl == nil {
			sl = time.Sleep
		}
		if !g.last.IsZero() {
			if d := g.Poll - time.Since(g.last); d > 0 {
				sl(d)
			}
		}
		g.last = time.Now()
	}
	if err := ctx.Err(); err != nil {
		return Sample{}, err
	}
	var s Sample
	s.Frame = -1
	if g.Frame != nil {
		if f, err := g.Frame(); err == nil {
			s.Frame = f
		}
	}
	p, err := g.R.Player()
	if err != nil {
		return s, fmt.Errorf("player: %w", err)
	}
	s.HLife, s.HMax = p.Stats.Get(d2.StatLife), p.Stats.Get(d2.StatMaxLife)
	s.HX, s.HY, s.HMode = p.X, p.Y, p.Mode
	s.Poi = 0
	if p.States.Has(d2.StatePoison) {
		s.Poi = 1
	}
	s.Stats = map[string]int32{}
	for _, id := range statsOfInterest {
		if p.Stats.Has(id) {
			s.Stats[strconv.Itoa(id)] = p.Stats.Get(id)
		}
	}
	mons, err := g.R.Units(d2.TypeMonster)
	if err != nil {
		return s, fmt.Errorf("monsters: %w", err)
	}
	for _, u := range mons {
		if u.Class != andarielClass && u.Alive() && u.Class != 0 && dist2(u.X-p.X, u.Y-p.Y) <= nearRadius*nearRadius {
			s.NB++
		}
	}
	for _, u := range mons {
		if u.Class == andarielClass && u.Alive() {
			a := &Andy{ID: u.ID, Mode: ModeName(u.Mode), X: u.X, Y: u.Y}
			if u.Monster != nil {
				a.Life, a.Max = u.Monster.Life, u.Monster.MaxLife
			}
			s.Andy = a
			break
		}
	}
	if s.Andy == nil { // dead or dying: still report her while the death plays (mode DT)
		for _, u := range mons {
			if u.Class == andarielClass {
				s.Andy = &Andy{ID: u.ID, Mode: ModeName(u.Mode), X: u.X, Y: u.Y}
				break
			}
		}
	}
	ms, err := g.R.Units(d2.TypeMissile)
	if err == nil {
		for _, m := range ms {
			s.Miss = append(s.Miss, Missile{ID: m.ID, Class: m.Class, Owner: m.OwnerID, OType: int(m.OwnerType), X: m.X, Y: m.Y})
		}
	}
	return s, nil
}

// FrameAt reads a little-endian DWORD frame counter at addr from src.
func FrameAt(src mem.Source, addr uint32) func() (int64, error) {
	return func() (int64, error) {
		v, err := mem.U32(src, addr)
		return int64(v), err
	}
}

func dist2(dx, dy int) int { return dx*dx + dy*dy }
