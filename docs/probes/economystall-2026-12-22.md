# economystall: SXB6115 (Sorceress, seed 6115) frozen at clvl 13, gold 0

> status: diagnosis 2026-12-22, read-only (card econstall, task-75450). Evidence: the arm's bot log, board and ARM.txt from the lab run (not in the repo). Tags: V = read in the log or code, U = not established.

## Finding
The hero was not stuck by an economy refusal. The runner PAUSED ITSELF and nothing resumed it. V: log line `paused after too many deaths lastHour=8` (internal/bot/death.go:202), then `state from=recovering to=paused activity=Paused`; every `minute` line from age 451 to 3141 reads `state=waiting step=Paused area=1 gold=0 kills=4378 deaths=12` (2693 lines). No goal code runs while paused (loop.go:159-165 sets `StatePaused`), so starveArea / homeBandArea / brokeRefusalEarn never run; "step refused ... not_ready" lines are only the pre-pause chores.

## Timeline (game minutes = `age` of the minute line; V)
- age 1-400: clvl 1 to 12, gold 130-880, 4 deaths, healthy.
- age 426-450: quest travel "Go to Catacombs level 4" through Cathedral (area 33, mlvl 11) at clvl 13, mana 1-3%, 1-3 potions, 7 to 12 deaths in 25 minutes, gold 1087 stash then 0 (stash and purse emptied by emergency town chores and deaths; the exact sink U). Death line: "killed by Tainted; 15 hostiles; mana 3%", `death spiral` ban of Cathedral, `repeat-site ban`, `deathUnfavorable` (no potions, gold 0).
- age 451 (wall 15:31:18): 8th death in the hour: pause. First `invariant economy-stall` at 15:33:27 (gold=0 for 7200 s: the poor clock had started earlier, kills+=57 are from before the pause). Its count (2564) is the invariants.go:520 row firing every tick on a frozen hero; it only logs.
- age 451-3141: frozen in the Rogue Encampment (area 1). The lab note "stuck from minute 1000" is wrong; the freeze started at age 451 (V). Why the 8 deaths happened (the Cathedral quest step with a poor kit) is a separate cause (U on whether sibling arms 6113/6114/6116 met the same step; their logs were not in the evidence).

## Answers
- (a) No refusal or hold keeps it in town: it is paused (death.go:195-206). The poverty-farm path is never reached.
- (b) Older than bossgold: the arm pin acbdbb7324 is an ancestor of e4555fc030 (V, git merge-base). Bossgold is not involved.
- (c) What should end it: `bot.deathPauseResumeMin` (death.go:198, loop.go autoResumed). Default 0 = wait for a human (tuning_bot.go:336, dark-launch row data/darklaunch/bot.deathPauseResumeMin.json, by_design, owner decision). `campaignStall` (stall.go:27) deliberately restarts its window while paused, so "campaign stalled" never fires. The economy-stall invariant has no action. The runner kept the hero to the cap because a paused hero is "alive".
- (d) Smallest fix: set the default of `bot.deathPauseResumeMin` (arms.txt used 30; it is "dropped" there, so confirm). Files: internal/env/tuning_bot.go, the darklaunch row (retire), docs/knobs.md (generated). Not goal.go, no patch for the integrator. CFG yes: the knob default changes play (gates hash and knobs doc), so the value is the owner's call. Two-class test: a Sorceress and a Paladin runner reach 8 deaths in the virtual hour, assert paused, advance the fake clock past the delay, assert resumed (pattern: internal/bot/deathpause_test.go). Optional second change: economy-stall should not count while `f.paused` (invariants.go:526), so the log does not spam; low value.
- Risk: the same 8 deaths still count inside the hour, so a resumed broke hero that dies again pauses again; expect at most one pause per delay until deaths age out, then normal play.

## Live checklist (not run)
Re-run arm SXB6115 (seed 6115, pin acbdbb7324 plus this change, knob set) and look for `self pause ended by timeout; trying again` after the pause line, then a non-Paused state.

## Owner decision 2026-12-22
The death-rate pause stays default 0 (`bot.deathPauseResumeMin`, wait for a human); no default change, so the "smallest fix" in (d) above is withdrawn. Lab arms set `bot.deathPauseResumeMin=30` themselves. Lab note: tools/provingground/arms.txt:10 lists the knob as `dropped` (owner A3, not in new arms) and :14 carries it only in the legacy arm `legacy-rkk`; a new arm that sets it needs an `allow bot.deathPauseResumeMin` line (arms.txt:3 syntax) or a row that declares it (V, file read; the lab lane decides). Card econstall now adds `paused_min` to `rowmetrics.py --panel` (minute lines with step=Paused) so an arm read counts a frozen hero as a defect; `pauses` (rowmetrics.py:405) already lists pause events but not their length.
