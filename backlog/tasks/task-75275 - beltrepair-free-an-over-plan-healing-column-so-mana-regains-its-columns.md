---
id: TASK-75275
title: 'beltrepair: free an over-plan healing column so mana regains its columns'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T12:45:00Z'
updated_date: '2026-12-21T13:15:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69160000
card: "beltrepair"
no_milestone: "freeze exemption: measured failure (fire arms 0 Andariel attempts in 7 finished arms, kitgate loop 0.13/min with manafull on)"
branch: agent/board-1221e
lane: next
fixes: main-red
live_check: "J arms (manafull+navmerc+beltrepair) read by lane-lab: beltMP after visits, kit-gate trips per game minute, deaths vs H and G"
ship: on
evidence: go test -count=1 -p 1 ./internal/town/... ./internal/resource/...
result: merged, not verified live (offline tests only)
verified: U
owns:
  - "internal/town/belt/"
  - "internal/town/beltfill.go"
  - "internal/town/beltrepair.go"
  - "internal/town/town.go"
  - "internal/town/beltfix_test.go"
  - "internal/town/beltfix6_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Named failure: fire Sorceress clvl 18-20, plan hp,hp,mp,mp, belt 8-9 healing in 3 columns and 3 mana (G3009 tail), kit gate 0.13 per game minute. Metric: kit-gate trips per virtual game minute in fire arms (before 0.13); beltMP after a visit (before 3.2); DEATHS per arm vs same-pin control (an earlier pack buffer was withdrawn when deaths rose 8/24 to 15/24). Review or removal 14 days after merge. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A belt with healing in more columns than the plan and mana short of its columns frees the excess healing column to the pack in town
- [x] #2 Plans without mana columns, belts within plan and rejuvenation columns are untouched; a second visit changes nothing
- [x] #3 One log line names the column kinds when a kind first exceeds the plan
- [ ] #4 Live (lane-lab J arms): beltMP after kit-gate visits rises above 3 and kit-gate trips per game minute fall below the 0.13 of the G arms; deaths per arm not above the H arms
<!-- AC:END -->
