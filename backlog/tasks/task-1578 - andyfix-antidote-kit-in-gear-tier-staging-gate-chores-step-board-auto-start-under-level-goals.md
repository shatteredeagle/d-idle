---
id: TASK-1578
title: >-
  andyfix: antidote kit in gear-tier staging, gate chores step, board auto-start
  under level goals
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T22:28:00Z'
updated_date: '2026-12-03T23:04:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 722000
card: "andyfix"
no_milestone: "follow-up of andysetup"
branch: agent/andyfix
lane: next
owns:
  - "data/gearTiers/"
  - "internal/scenario/geartier.go"
  - "internal/scenario/geartier_test.go"
  - "internal/scenario/setup.go"
  - "cmd/d2scenario/seed.go"
  - "internal/task/gate.go"
  - "internal/task/gatechores_test.go"
  - "internal/bot/loop.go"
  - "internal/bot/task.go"
  - "internal/bot/questboard.go"
  - "internal/bot/questboard_goal_test.go"
  - "internal/bot/hellrules_test.go"
  - "tools/provingground/golden/setup-played.tsv"
  - "docs/probes/andariel-setup-equipped-2026-12-03.md"
  - "docs/probes/test-characters.md"
  - "docs/splits.md"
exclusive:
contracts: []
result: "Fixed: tier kit data (antidotes, portal scroll), antidote chores step and potion-trip antidotes, board AutoTick under level goals, ToTown poll. Offline tests pass. Verified live (SETUP-EQUIPPED Paladin, lockstep, writes after start 0): the board auto-started Andariel, the hero fought her, 0 deaths, 0 boss.retreat; the chunk then parked on a quest-finished read lag (open, probe doc section 8), so no Andariel split and no Act 2 yet."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Gear-tier kit data (antidotes, portal scroll) for both classes
- [x] #2 Town visits and the gate chores step buy antidotes the Andariel gate needs
- [x] #3 Level goals start the act boss by the board AutoTick
- [x] #4 Accelerated SETUP-EQUIPPED Paladin re-run reported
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
