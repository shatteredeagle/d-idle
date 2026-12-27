---
id: TASK-75975
title: 'armsg1: arms.txt lines for the Barbarian and Druid G1 rows (bar-b, dru-b)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T16:17:00Z'
updated_date: '2026-12-27T17:18:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: low
ordinal: 69439000
card: "armsg1"
no_milestone: "g1 gate"
branch: agent/armsg1
lane: next
verified: U
owns:
  - "tools/provingground/arms.txt"
exclusive: []
contracts: []
result: 'merged-ready, not run live'
evidence: 'knobs3way.sh check: 17 arm(s), 0 violation(s); knobs3way_test.sh ok; both rows present in scenarios/levelfresh.json'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The G1 nights (owner gate: 8 of 10 earned Andariel kills per class) run the Barbarian and Druid rows through the exp launcher, which needs declared arms; the lab used an outside copy of arms.txt (EXP_ARMS). Non-code, p3.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/provingground/arms.txt declares arms bar-b (level.fresh-andariel-bar-b) and dru-b (level.fresh-andariel-dru-b), each with bot.deathPauseResumeMin=30 declared=bot.deathPauseResumeMin, like amazon-b and assassin-b
- [x] #2 the arm checker (tools/provingground/knobs3way.sh check or the exp manifest check) accepts them
<!-- AC:END -->
