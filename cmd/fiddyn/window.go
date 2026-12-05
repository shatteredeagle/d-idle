package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Sampler produces the next sample of the engine. For game.exe it waits for the poll interval; for d2d it steps one tick.
type Sampler interface {
	Next(ctx context.Context) (Sample, error)
}

// Actor performs a scripted hero action (a belt key). It is the real input channel on game.exe and `cmd belt` on d2d.
type Actor interface {
	Do(ctx context.Context, what string) error
}

// Scheduled is one action at a frame offset from the window start.
type Scheduled struct {
	At int64
	Do string
}

// ParseActs reads "900:2,1800:1" (frame offset, belt slot). An empty string is no actions.
func ParseActs(s string) ([]Scheduled, error) {
	var out []Scheduled
	if s == "none" {
		return nil, nil
	}
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		a, b, ok := strings.Cut(p, ":")
		if !ok {
			return nil, fmt.Errorf("action %q: want FRAME:SLOT", p)
		}
		n, err := strconv.ParseInt(a, 10, 64)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("action %q: bad frame", p)
		}
		if _, err := strconv.Atoi(b); err != nil {
			return nil, fmt.Errorf("action %q: bad slot", p)
		}
		out = append(out, Scheduled{At: n, Do: "belt" + b})
	}
	return out, nil
}

// Cfg is one window's limits.
type Cfg struct {
	Frames  int           // frames to record
	MaxWall time.Duration // hard wall limit (0: 4 x Frames x 40 ms)
	MinFPS  float64       // a mean below this makes the window VOID (24 for game.exe; 0 = no test, d2d lockstep)
	Acts    []Scheduled
	// AllowNear keeps a window with other monsters near the hero valid (the footer still carries near_max): Catacombs 4 holds
	// dozens of them that cannot be cleared; the analysis then drops such windows from the damage and poison measures only.
	AllowNear bool
}

// RunWindow samples until Frames frames have passed, performs the scheduled actions and writes samples, actions and the
// footer. A read error ends the window with the error in the footer's reason; the footer is always written.
func RunWindow(ctx context.Context, s Sampler, a Actor, c Cfg, w *Writer, now func() time.Time) Footer {
	if now == nil {
		now = time.Now
	}
	if c.MaxWall <= 0 {
		c.MaxWall = time.Duration(c.Frames) * 160 * time.Millisecond
	}
	start := now()
	var f Footer
	f.K = "e"
	var first, last int64 = -1, -1
	done := make([]bool, len(c.Acts))
	andySeen := false
	for {
		if ctx.Err() != nil {
			f.VoidReason = "cancelled"
			break
		}
		if now().Sub(start) > c.MaxWall {
			f.VoidReason = "wall limit"
			break
		}
		sm, err := s.Next(ctx)
		if err != nil {
			f.VoidReason = "read error: " + err.Error()
			break
		}
		sm.K = "s"
		sm.WallM = ms(now().Sub(start))
		if sm.Frame >= 0 {
			if first < 0 {
				first = sm.Frame
			}
			if last >= 0 && sm.Frame > last+1 {
				f.Missed += int(sm.Frame - last - 1)
			}
			if sm.Frame < last { // a counter that goes back is not a frame counter
				f.VoidReason = "frame counter went back"
				break
			}
			last = sm.Frame
		}
		f.NearMax = max(f.NearMax, sm.NB)
		if sm.Andy != nil {
			andySeen = true
		} else {
			f.AndyLost++
		}
		w.Put(sm)
		f.Samples++
		if sm.HLife <= 0 {
			f.HeroDied = true
			break
		}
		off := int64(0)
		if first >= 0 {
			off = sm.Frame - first
		}
		for i, ac := range c.Acts {
			if !done[i] && first >= 0 && off >= ac.At {
				done[i] = true
				act := Action{K: "a", Frame: sm.Frame, WallM: ms(now().Sub(start)), Do: ac.Do}
				if a != nil {
					if err := a.Do(ctx, ac.Do); err != nil {
						act.Err = err.Error()
					}
				} else {
					act.Err = "no actor"
				}
				w.Put(act)
			}
		}
		if first >= 0 && off >= int64(c.Frames) {
			break
		}
	}
	f.WallS = now().Sub(start).Seconds()
	if first >= 0 && last >= first {
		f.Frames = last - first
	}
	if f.WallS > 0 {
		f.FPS = float64(f.Frames) / f.WallS
	}
	switch {
	case f.VoidReason != "":
	case first < 0:
		f.VoidReason = "no frame counter"
	case f.HeroDied:
		f.VoidReason = "hero died"
	case f.NearMax > 0 && !c.AllowNear:
		f.VoidReason = fmt.Sprintf("%d other monster(s) within %d subtiles", f.NearMax, nearRadius)
	case !andySeen:
		f.VoidReason = "Andariel never seen"
	case f.Frames < int64(c.Frames):
		f.VoidReason = "short window"
	case c.MinFPS > 0 && f.FPS < c.MinFPS:
		f.VoidReason = fmt.Sprintf("mean %.1f fps below %.0f", f.FPS, c.MinFPS)
	}
	f.Void = f.VoidReason != ""
	w.Put(f)
	return f
}
