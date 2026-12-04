package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"

	"d2lod-bot/internal/scenario"
)

// stopCtx is cancelled by SIGTERM or SIGINT to exec-one; the run context derives from it, so an external stop reaches the
// bot as its own SIGTERM (save and quit) and the run still writes a result (docs/splits.md "Stopped runs").
var stopCtx = context.Background()

// stopResult is the BLOCKED result of a run that an external stop cut: a signal to the runner or the wall cap. It carries
// the reason, the last split lines of the bot log and `writes after start` (refused < 0: unknown), so d2splits compare reads
// every run. The run is never judged.
func stopResult(runCtx, sigCtx context.Context, trace string, refused int, res scenario.Result) scenario.Result {
	cause := "wall cap reached"
	res.Cause = scenario.CauseWallCap
	if sigCtx.Err() != nil {
		cause = "stopped by request (SIGTERM or SIGINT to the runner)"
		res.Cause = scenario.CauseSignal
	} else if runCtx.Err() != context.DeadlineExceeded {
		cause = "stopped: " + runCtx.Err().Error()
	}
	lb, _ := os.ReadFile(trace)
	res.VirtualMin = lastVirtualMin(lb)
	res.State = &scenario.State{Version: scenario.StateVersion, Source: "none", WritesAfterStart: refused}
	why := cause + "; not judged; writes after start: " + writesText(refused)
	if sp := lastSplitLines(lb, 3); len(sp) > 0 {
		why += "; last splits: " + strings.Join(sp, " | ")
	} else {
		why += "; no split reached"
	}
	return withVerdict(res, blocked("%s", why))
}

func writesText(n int) string {
	if n < 0 {
		return "unknown"
	}
	return fmt.Sprint(n)
}

// lastSplitLines returns the last n split lines of a bot log, trimmed.
func lastSplitLines(log []byte, n int) []string {
	var out []string
	for _, l := range bytes.Split(log, []byte{'\n'}) {
		if bytes.Contains(l, []byte(`"msg":"split"`)) {
			out = append(out, string(bytes.TrimSpace(l)))
		}
	}
	if len(out) > n {
		out = out[len(out)-n:]
	}
	return out
}
