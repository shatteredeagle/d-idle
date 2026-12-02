---
id: TASK-1520
title: 'sorcenergy2: Sorceress default table becomes the energy plan'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-02T20:21:00Z'
labels:
  - bot
  - feature
milestone: m-26
dependencies: []
priority: medium
ordinal: 707000
card: "sorcenergy2"
branch: agent/sorcenergy
lane: next
owns:
  - "internal/plandata/"
  - "internal/resource/manaheavy_test.go"
  - "tools/provingground/scenarios/loadout-energy.json"
  - "docs/plan/data/potions-belt.json"
  - "docs/research/build-catalog-2026-11-30.md"
  - "docs/sorcnormal30.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 default sorceress_normal30 is the energy plan, sorceress_normal30_vit the old default, Paladin unchanged (tests)
- [ ] #2 tests of every package importing plandata, resource or town pass with the game tables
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
