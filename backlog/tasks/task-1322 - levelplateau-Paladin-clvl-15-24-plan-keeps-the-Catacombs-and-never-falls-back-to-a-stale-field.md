---
id: TASK-1322
title: 'levelplateau: Paladin clvl 15-24 plan keeps the Catacombs to clvl 24'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T21:08:00Z'
updated_date: '2026-11-29T21:49:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 621000
card: "levelplateau"
branch: agent/levelplateau
lane: next
ship: on
evidence: offline Pick test; lab clone run pending (docs/probes/paladin-late-proof-2026-11-29.md section 4)
owns:
  - "internal/plandata/levelplan-normal.json"
  - "docs/plan/data/levelplan-normal.json"
  - "internal/bot/levelplateau_test.go"
  - "docs/levelplan3.md"
exclusive: []
contracts: []
result: "Paladin plan row catacombs_late (clvl 15-24) (data only; the avoided-area fallback is a deliberate rule, left for the owner); offline Pick tests at clvl 18/20/22 for Paladin and Sorceress pass. Not verified live (lab clone rerun pending)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the played-clone Paladin never left clvl 20 (15-110 XP/min on old fields). Done when the planner never picks a field more than worthFloor levels below the hero.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Catacombs row to clvl 24 and a regression test of the stale-field floor, at at clvl 18/20/22 for Paladin and Sorceress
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
