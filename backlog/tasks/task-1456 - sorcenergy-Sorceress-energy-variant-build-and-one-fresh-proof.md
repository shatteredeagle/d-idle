---
id: TASK-1456
title: 'sorcenergy: Sorceress energy variant build and one fresh proof'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T11:21:00Z'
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
- [ ] #1 variant build sorceress_normal30_energy loads and tests pass
- [ ] #2 scenario row loadout.sorceress-energy-fresh selects it
- [ ] #3 one fresh seed-12 proof run compared with the baseline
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
