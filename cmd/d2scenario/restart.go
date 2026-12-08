package main

import (
	"regexp"
	"strconv"
)

var paceVirtual = regexp.MustCompile(`"msg":"pace".*?"virtual":(\d+)`)
var vtMsField = regexp.MustCompile(`"vtMs":(\d+)`)

// lastVirtualMin is the virtual minutes the bot played: the larger of the last `pace` line (one per wall minute) and the
// last `vtMs` field of a journal line (game ms since the lockstep clock start). A run shorter than one wall minute (an
// official Andariel row on the M4, 30 to 40 s) has no pace line: it read 0.0 before this fallback (card officialtool). 0 when neither exists.
func lastVirtualMin(log []byte) float64 {
	best := 0.0
	if all := paceVirtual.FindAllSubmatch(log, -1); len(all) > 0 {
		ns, _ := strconv.ParseFloat(string(all[len(all)-1][1]), 64)
		best = ns / 6e10
	}
	if all := vtMsField.FindAllSubmatch(log, -1); len(all) > 0 {
		ms, _ := strconv.ParseFloat(string(all[len(all)-1][1]), 64)
		best = max(best, ms/6e4)
	}
	return best
}

// restHours is the budget left for the second leg of a restart run, in hours (never below one virtual minute).
func restHours(totalMin, doneMin float64) string {
	left := totalMin - doneMin
	if left < 1 {
		left = 1
	}
	return strconv.FormatFloat(left/60, 'f', -1, 64)
}
