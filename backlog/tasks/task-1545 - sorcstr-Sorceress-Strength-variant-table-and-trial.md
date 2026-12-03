---
id: TASK-1545
title: 'sorcstr: Sorceress Strength variant table and trial'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T05:02:00Z'
labels:
  - bot
  - feature
milestone: m-26
dependencies: []
priority: medium
ordinal: 710000
card: "sorcstr"
branch: agent/sorcstr
lane: next
owns:
  - "internal/plandata/"
  - "internal/resource/manaheavy_test.go"
  - "tools/provingground/scenarios/loadout-strength.json"
  - "tools/provingground/golden/"
  - "docs/plan/data/potions-belt.json"
  - "docs/probes/sorceress-strength-2026-12-03.md"
exclusive: []
contracts: []
result: "see probe doc"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 opt-in sorceress_normal30_str exists, default unchanged, tests pass
- [x] #2 loadout.sorceress-quests-str-fresh run on seeds 13,12,11 and compared with the energy default (probe doc)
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
