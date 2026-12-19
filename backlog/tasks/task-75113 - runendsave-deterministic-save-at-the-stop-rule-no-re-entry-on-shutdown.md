---
id: TASK-75113
title: 'runendsave: deterministic save at the stop rule, no re-entry on shutdown'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T16:34:00Z'
updated_date: '2026-12-19T17:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69042000
card: "runendsave"
branch: agent/sclockstep2
lane: next
verified: U
owns:
  - "internal/d2denv/proc.go"
  - "internal/d2denv/env.go"
  - "cmd/d2bot/d2dbackend.go"
  - "internal/d2denv/proc_test.go"
exclusive: []
contracts: []
result: 'Soak stop rule sends save on the stepping goroutine (Proc.SaveNow, called from the StopAfter function in d2dbackend.go); the shutdown uses new Cycler.ExitGame (save and quit, never a restart) instead of LeaveGame, so no re-entered line and no d2d started and killed. Lab, headless P5 d2d build f9178f48, bot built from this branch, seed 23, 12000 ticks, five runs PAR=2: the five journals are equal (compare -ignore state, as in rerun2) through 48 checkpoints to tick 12002 INCLUDING the stop-rule save record at 12002 (line 73150 in all five; sha of the journal head equal); 0 re-entered lines in the five bot logs. NOT achieved: whole-journal IDENTICAL. After the stop the runner still walks and steps until the shutdown sequence reaches its own save at ticks 12087 to 12207 (wall race, unchanged; making it fixed needs stepping to freeze after the stop, which would spin reads, not done). Offline test for ExitGame plus lab run; one build, one seed, one host.'
evidence: 'go test -p 1 ./internal/d2denv ./cmd/d2bot ok (TestExitGameStartsNoProcess with a LeaveGame control); lab run det-sc2 in the lab dir on the worker host: D2D_BIN=p5 build PAR=2 ./pair.sh sc2 d2bot.sc2 23 12000 12m 5, then d2ddet compare -ignore state; first try had 3 of 5 runs fail on a busy port 8480+ (bot api), rerun on ports 8790+'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F7: shutdown re-enters the game, then kills that d2d; the save tick is wall-dependent (ticks 12300-12363 in det-p7).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a test that LeaveGame on shutdown does not start a process
- [x] #2 the stop rule sends save at its own tick (or stepping freezes once the stop fires); five-run compare IDENTICAL up to and including the save record (the brief's wording; the tail after it is not, see result)
- [x] #3 the shutdown log has no 're-entered' line
<!-- AC:END -->
