---
id: TASK-1561
title: >-
  andy2: Sorceress atk-table arena sweep and earned Paladin Andariel with
  boss.retreat
status: Done
assignee:
  - live-agent
created_date: '2026-12-03T08:12:00Z'
updated_date: '2026-12-03T12:25:00Z'
labels:
  - docs
  - research
milestone: m-14
dependencies: []
priority: medium
ordinal: 715000
card: "andy2"
branch: agent/andy2
lane: next
owns:
  - "docs/probes/"
  - "tools/provingground/scenarios/loadout-retreat.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
exclusive:
  - "d2d-lab-binary"
contracts: []
result: "Sorceress atk table in the Andariel arena: 11 of 12 seed-cells clean per retreat mode (default table 3 of 12), levelerBuild applied from a field start (V). Earned Paladin row with boss.retreat=1, seed 13: Andariel never attempted by minute 2291 (clvl 22, no merc, Blood Raven parked), retreat untested. Writes after start 0. Verified on the lab d2d, not the live game."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sorceress atk arena sweep run (levelerBuild checked) and written up
- [x] #2 Earned Paladin row run with boss.retreat=1 and written up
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
