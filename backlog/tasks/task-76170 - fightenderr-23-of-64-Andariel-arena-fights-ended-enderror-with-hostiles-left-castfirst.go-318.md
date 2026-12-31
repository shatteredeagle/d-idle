---
id: TASK-76170
title: 'fightenderr: 23 of 64 Andariel-arena fights ended end=error with hostiles left (castfirst.go:318)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T01:58:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: low
ordinal: 69522000
card: "fightenderr"
serves: "bot-pilot"
no_milestone: "found in earned E2 run 3610"
branch: agent/fightenderr2
lane: next
verify: live
verified: U
evidence: "go test -p 1 ./internal/combat (TestNoteEndAborted); E2 run 3610 bot.log: all 23 end=error fights before the Andariel kill at 20:32:48.8"
result: "CORRECTION: the 23 end=error fights are not a combat defect. The boss runner's 1000 ms Attack slice (internal/boss/encounter.go:710, cmd/d2bot/boss.go:281) ends the fight; mapKillErr treats a slice end as nil, so it was the normal approach mislabelled end=error. The label is fixed by fightenderr2 (noteEnd now says end=aborted, merged #4668); telemetry only, no play change, not verified live."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab earned arena.andariel.paladin and sorceress from-earned-save: count of fight ends with end=error and remaining>0, against the baseline of 23 of 64 fights in run 3610 (~/.cache/e2-out/arena.andariel.paladin.from-earned-save-3610)"
started: 2026-12-29
owns:
  - "internal/combat/castfirst.go"
  - "internal/combat/castfirst_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-30 02:13'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found while checking card 1650 on the earned E2 run 3610: 64 fights, 0 mid-fight cancels, but 23 fights ended with end=error and hostiles left (castfirst.go:318 sets error), 31 ended timeout with hostiles left, 9 cleared; example log line 840 end=error remaining=3 life=86 area 34 attacks 1 dur 640. Hero-lane card (combat package) filed by lane-bot at the coordinator's request; investigate after E2 Sorceress 3600 lands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of end=error fight ends with hostiles left found and named with log lines from E2 run 3610
- [x] #2 Fix or a justified no-fix, tested for Paladin and Sorceress
- [ ] #3 Live check: lab earned arena.andariel.paladin and sorceress from-earned-save: count of fight ends with end=error and remaining>0, against the baseline of 23 of 64 fights in run 3610 (~/.cache/e2-out/arena.andariel.paladin.from-earned-save-3610) (live check)
<!-- AC:END -->
