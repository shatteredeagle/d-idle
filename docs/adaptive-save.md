# Adaptive save point: what is built and how to enable it (card adaptsave)

> status: current (2026-12-03). Design and numbers: [adaptive-restart-design-2026-12-03.md](research/adaptive-restart-design-2026-12-03.md). Save verb: [fork-save-verb-2026-12-03.md](research/fork-save-verb-2026-12-03.md). Code: `internal/bot/savepoint.go`. Tags: V = read in code or proven by an offline test, U = not run live.

## What changed
1. Corpse guard (ON, bug fix, V by test `TestSavePointCorpseGuard`, two classes). `savePointDue` refuses the relaunch while `corpseOutstanding` finds a recovery, a corpse run, a corpse pending in town, or an unretrieved death-log body worth `bot.corpseValueMin` younger than 2 h. Defect X1 of `docs/sme/audit-bot-vs-human.md`. The guard applies to the relaunch only; an in-place save loses nothing, so it skips it.
2. `bot.savePointInPlace` (dark, default 0). When 1 and a d2d control channel exists (`Deps.Saver`, set unless `--no-save`), a due save point calls the save verb, then moves the observer's baseline (`inGameAt`, `savedExp`) to now: no Save and Exit, no re-entry, no `restarts` count, per-game quest memory kept (so the mid-quest-step guard is skipped too). A failed verb backs off 5 minutes and never falls back to a relaunch. Without a Saver (game.exe, `--no-save`) the old relaunch runs unchanged. V offline (`TestSavePointInPlace*`), U live.
3. Adaptive spacing (dark, both default 0): `bot.savePointRiskPct` and `bot.savePointCapMin`. From age `bot.savePointMin` the save point waits (reason `low risk`) while xp at risk is under that percent of the level's xp span (`telemetry.DefaultExpForLevel`), until age `bot.savePointCapMin`. Off unless the pct is above 0 and the cap above `savePointMin`. Not built: the design's "unique/set/rune/gem or quest advance since entry" clause (no since-entry item diff exists; quest splits already save through `bot.saveAtSplit`). So with adaptive spacing on, a rare drop can wait up to the cap: keep the cap modest in the first arm.
4. Minute line fields `age` (minutes since the last save baseline), `riskXP` (equal to `xpRisk`, the name the design asked for) and `savesInPlace`.

## Enable plan (lab, d2d, not game.exe)
Order: in place first, adaptive second. Heavy lab runs only in the 23:00 to 07:00 EST window on a hidden instance, a character started without `--no-save`.
1. Arm A (control): defaults. Arm B: `bot.savePointInPlace` 1. Arm C: B plus `bot.savePointRiskPct` 10 and `bot.savePointCapMin` 60. Same seeds, class and build, 8 virtual hours.
2. Pass for B: restarts per game hour (minute line `restarts`, `relaunchBy`) down against A by the share of save points; log shows `save point: saved in place` with no `save point failed`; after one scripted kill -9 (the D10 drill, `docs/fixrestart.md`) the relaunched character holds the xp of the last in-place save (compare `riskXP` before the kill); `writes after start: 0` (`d2cheat ledger --since-run`).
3. Pass for C additionally: maximum `riskXP` at any save under 15 minutes of xp at the arm's rate; no rise in `gamelost` per hour.
4. Then the flip tool trial (`flip_plan`), and graduation: set the default to 1, delete the relaunch branch for d2d only, keep it for game.exe.
Unverified: the save verb while the bot has a panel or trade open, and the file on disk after a kill -9 during a save (the fork doc says atomic rename, S).
