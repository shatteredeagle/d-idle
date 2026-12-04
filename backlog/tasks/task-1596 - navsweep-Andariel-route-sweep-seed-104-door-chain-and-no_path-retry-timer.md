---
id: TASK-1596
title: 'navsweep: Andariel route sweep, seed 104 door chain and no_path retry timer'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T01:48:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: high
ordinal: 729000
card: "navsweep"
no_milestone: "follows navfix on the Andariel certification line"
branch: agent/navsweep
lane: next
owns:
  - "internal/nav/gatedoor.go"
  - "internal/nav/navdump.go"
  - "internal/nav/exit.go"
  - "internal/nav/seed104_test.go"
  - "internal/nav/seed208_test.go"
  - "internal/d2dworld/border.go"
  - "internal/d2map/tracker.go"
  - "internal/d2dworld/testdata/seed207/"
  - "internal/d2dworld/world.go"
  - "internal/d2dworld/placelinked_test.go"
  - "internal/d2dworld/testdata/seed208/"
  - "internal/d2dworld/testdata/seed219/"
  - "internal/d2dworld/testdata/seed224/"
  - "internal/d2dworld/testdata/seed104/"
  - "internal/questboard/resume.go"
  - "internal/questboard/auto.go"
  - "internal/questboard/auto_ready_test.go"
  - "data/questboard/resume.json"
  - "docs/probes/nav-sweep-2026-12-03.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: Paladin held-out seed 104 parked at Jail Level 2 to 3 (cut_off). Done when: cause fixed, sweep table in docs/probes/nav-sweep-2026-12-03.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Seed 104 cut_off root-caused with a replay test that fails on the old door pick
- [ ] #2 Sweep of exploratory seeds 200-239 recorded with first failing step per seed
- [ ] #3 no_path park retries on a timer like no_exit
- [ ] #4 Top sweep failure causes fixed with tests or listed with replay data
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
