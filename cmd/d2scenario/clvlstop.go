package main

import (
	"encoding/json"
	"time"

	"d2lod-bot/internal/scenario"
)

// clvlStop is the stopper of a row with budget.stop_on level_at_least (card levelfresh). It reads the bot's own log: the
// "pace" lines give the virtual clock and the lockstep ticks, the "minute" lines give clvl and deaths. The run ends on the
// first minute line at or above the target; the record keeps the pace line before it (a pace line comes every few wall
// seconds, so the resolution is a fraction of a game minute).
type clvlStop struct {
	target  int
	rec     scenario.LevelingRecord
	vtNs    int64
	ticks   int64
	fired   bool
	pending bool
}

func newClvlStop(target int) *clvlStop {
	return &clvlStop{target: target, rec: scenario.LevelingRecord{Target: target, ClvlAtMin: map[int]float64{}}}
}

func (k *clvlStop) Feed(line []byte, _ time.Time) bool {
	if k.fired {
		return false
	}
	var l struct {
		Msg     string `json:"msg"`
		Virtual int64  `json:"virtual"`
		Ticks   int64  `json:"ticks"`
		Clvl    int    `json:"clvl"`
		Deaths  int    `json:"deaths"`
	}
	if json.Unmarshal(line, &l) != nil {
		return false
	}
	switch l.Msg {
	case "pace":
		k.vtNs, k.ticks = l.Virtual, l.Ticks
	case "minute":
		if l.Clvl <= 0 {
			return false
		}
		min := float64(k.vtNs) / 6e10
		if _, ok := k.rec.ClvlAtMin[l.Clvl]; !ok {
			k.rec.ClvlAtMin[l.Clvl] = min
		}
		k.rec.ClvlEnd = max(k.rec.ClvlEnd, l.Clvl)
		k.rec.Deaths = max(k.rec.Deaths, l.Deaths)
		k.rec.MinToTarget, k.rec.TicksTo = min, k.ticks
		if l.Clvl >= k.target {
			k.rec.Reached, k.fired = true, true
			return true
		}
	}
	return false
}

func (k *clvlStop) due(time.Time) bool { return false }
func (k *clvlStop) didFire() bool      { return k.fired }

// record is the measurement so far (final once the watch has finished).
func (k *clvlStop) record() *scenario.LevelingRecord { r := k.rec; return &r }
