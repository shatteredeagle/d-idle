---
id: TASK-1456
title: 'sorcenergy: Sorceress energy variant build and one fresh proof'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T11:21:00Z'
updated_date: '2026-12-01T15:31:00Z'
labels:
  - bot
  - probe
milestone: m-26
dependencies: []
priority: medium
ordinal: 679000
card: "sorcenergy"
branch: agent/sorcenergy
lane: next
owns:
  - "internal/plandata/build-sorceress_normal30_energy.json"
  - "internal/plandata/build-catalog.json"
  - "internal/plandata/sorcnormal30_test.go"
  - "docs/probes/sorceress-energy-trial-2026-12-01.md"
  - "tools/provingground/scenarios/loadout-energy.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
  - "docs/plan/data/potions-belt.json"
  - "internal/resource/manaheavy_test.go"
result: "Variant build sorceress_normal30_energy + row loadout.sorceress-energy-fresh; tests: go test -p 1 ./internal/plandata ./internal/leveler ./internal/scenario ./internal/agency ./internal/points ./internal/power ./internal/bot all ok. One live seed-12 run (offline Proving Ground, 0 writes after start): clvl 17 at minute 1221 vs 1595 baseline (final), max mana 109 at clvl 16 vs 65, mana-potion blocks 370 vs 340, no Teleport, no Catacombs; see docs/probes/sorceress-energy-trial-2026-12-01.md"
evidence: "docs/probes/sorceress-energy-trial-2026-12-01.md"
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
- [x] #1 variant build sorceress_normal30_energy loads and tests pass
- [x] #2 scenario row loadout.sorceress-energy-fresh selects it
- [x] #3 one fresh seed-12 proof run compared with the baseline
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
