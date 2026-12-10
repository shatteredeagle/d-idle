package main

import (
	"log/slog"

	"d2lod-bot/internal/d2denv"
)

// startParentWatch is the bot's stand-in for Pdeathsig where the launcher sets d2denv.ParentWatchEnv (macOS): when
// the launcher dies the bot takes the normal SIGTERM path, which saves the hero and quits d2d.
func startParentWatch(log *slog.Logger) {
	d2denv.StartParentWatchSelf(func() {
		log.Warn("the launcher is gone; stopping like on SIGTERM (hero saved first)")
		_ = signalSelfTerm()
	})
}
