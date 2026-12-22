---
id: TASK-1520
title: 'sorcenergy2: Sorceress default table becomes the energy plan'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T20:21:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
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
  - "tools/provingground/golden/"
  - "internal/leveler/early_test.go"
exclusive: []
contracts: []
result: "sorceress_normal30 is now the energy table (clvl 5-16 vit 3 ene 2); the old Vitality-first table is sorceress_normal30_vit (opt-in by name; loadout-energy.json row now selects it); sorceress_normal30_energy is gone. Build-specific: only the Sorceress table data (internal/plandata/build-sorceress_normal30*.json); Paladin plan unchanged (TestPaladinV2TableUnchanged). Setup goldens regenerated. Tests: go test -short -p 4 on the worker host, every package importing plandata/resource/town. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user decision 2026-12-02, energy reached clvl 16/17 38-41% earlier (docs/research/sorceress-stall-diagnosis-2026-12-02.md). Done when: the default Sorceress normal30 table is the energy plan and the old one is opt-in sorceress_normal30_vit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 default sorceress_normal30 is the energy plan, sorceress_normal30_vit the old default, Paladin unchanged (tests)
- [x] #2 tests of every package importing plandata, resource or town pass with the game tables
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
