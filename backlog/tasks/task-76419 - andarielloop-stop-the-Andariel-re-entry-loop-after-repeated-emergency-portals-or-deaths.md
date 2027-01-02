---
id: TASK-76419
title: 'andarielloop: stop the Andariel re-entry loop after repeated emergency portals or deaths'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-02T16:48:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69611000
card: "andarielloop"
serves: "player:hero stops burning scrolls and gold on a fight it keeps losing"
no_milestone: "knob-freeze deletion card, same as the mercdel cards"
branch: agent/andarielloop
lane: next
verified: U
evidence: "gofmt clean; go vet + go test -p 1 ./internal/bot ok; GOOS=windows go vet ./internal/bot ok; log replay of seed 129566"
result: "merged, not verified live; prequeue --prove: proof: fail-before/pass-after. The loop (V, seed 129566 log): 277 `boss start` lines are decision records, only 115 are arena entries (`boss run` Andariel); most attempts ended on the approach walk (Outer Cloister, Barracks: guard potion-burst town portal, or a death there), which the board counted as no failure (StepRan resets failures; autoRetry tries count only when seen in the boss area), so nothing ever parked the chunk. Fix: each boss-chunk slice that ends in an emergency portal or a death is counted at the board slice (task.go countOwnExit, questboard.go boardSlice) against the quest's existing autoRetry.Max (Andariel 3) or the Smith's encounter row; the spending slice parks the chunk (gave_up) and the existing autoRetry tick lifts it only after +1 level, body armour or a living merc. Trips before/after: log replay (not live) of seed 129566: 479 exits in Andariel attempts, 20 kept, 459 suppressed (U: assumes the same level curve); the hero trains instead. Knobs 0 added, 0 removed; data rows 0 added. Paths: 2 before (KillBoss-only counter; board Failed tail), 1 after: the KillBoss defer is deleted, counting moved to the board slice (old path deleted with the new one). Lines: task.go -6, questboard.go +22, test file replaced (2 tests, Paladin and Sorceress). Not counted any more: chicken and left-game exits inside the arena (the old KillBoss counter saw them; U whether the Smith needs them). Discrepancy: potionstock counted 0-2 no-portal-scroll skips before the first Andariel `boss start` (V again: 2 of 325 here); lane-hero's 274 is not reproduced. Cuts in this log: 2 before first boss start, 176 before the first `boss run` Andariel record (02:00), 149/172/197/238/298 before start #50/100/150/200/250; 274 lies near start #225 (U which cut they used)."
owns:
  - "internal/bot/questboard.go"
  - "internal/bot/task.go"
  - "internal/bot/bossexitbudget_test.go"
  - "internal/bot/smithbudget_test.go"
exclusive: []
contracts: []
updated_date: '2027-01-02 17:42'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Own exits (emergency portal, death) of a boss chunk slice are counted at the board slice, approach walk included, against the quest's autoRetry.Max (Andariel 3) or the encounter row budget (Smith)
- [x] #2 The KillBoss-only counter is deleted (one owner); no knob, data row or threshold added
- [x] #3 Unit tests for the budget lookup and the spend, two classes; gofmt, vet, go test -p 1 internal/bot, GOOS=windows vet
<!-- AC:END -->
