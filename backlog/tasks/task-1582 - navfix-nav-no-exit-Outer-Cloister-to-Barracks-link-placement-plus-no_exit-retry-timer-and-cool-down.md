---
id: TASK-1582
title: >-
  navfix: nav no exit Outer Cloister to Barracks (link placement) plus no_exit
  retry timer and cool-down
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T23:37:00Z'
updated_date: '2026-12-04T01:38:00Z'
labels:
  - bot
  - bot-fix
milestone: m-16
dependencies: []
priority: medium
ordinal: 726000
card: "navfix"
branch: agent/navfix
lane: next
owns:
  - "internal/d2dworld/"
  - "internal/nav/seed103_test.go"
  - "internal/questboard/"
  - "data/questboard/resume.json"
  - "internal/bot/loop.go"
  - "internal/bot/failhazard_test.go"
  - "internal/env/tuning_bot.go"
  - "docs/knobs.md"
  - "docs/probes/navfix-2026-12-03.md"
exclusive: []
contracts: []
result: "Fixed: d2dworld.placeLinked read a link offset as ABOVE when the Barracks (50x98) lies WEST of the Outer Cloister; the west edge was never scanned. Guessed second readings count only when proven open. Added park code no_exit (resume.json row, 10 min, 3 lifts, also for the auto boss) and knob bot.noExitCoolSec (20 s). Verified live (exploratory post-fix seed 103, SETUP-EQUIPPED Paladin, lockstep, writes after start 0): Barracks reached via the west gate, Andariel killed, split min 21, 0 deaths, Entered Lut Gholein, 0 action failed. Official 2 of 3 unchanged. U: same cause for the thrashlog Inner Cloister streaks."
evidence: "docs/probes/navfix-2026-12-03.md; tests TestSeed103BarracksGateWest, TestReadyBossNoExitParkRetriesOnATimer, TestNoExitFailureCoolsDown"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: held-out Paladin seed 103 parked at Outer Cloister to Barracks (docs/probes/andariel-heldout-paladin-2026-12-03.md). Done when: the link is found, a no_exit park retries on a timer, and the post-fix run kills Andariel. See docs/probes/navfix-2026-12-03.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Link placement reads a neighbour larger than us (test fails without the fix)
- [x] #2 no_exit park retried on a timer, bot.noExitCoolSec cool-down, tests in two classes
- [x] #3 Post-fix seed 103 run kills Andariel (exploratory, writes after start 0)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
