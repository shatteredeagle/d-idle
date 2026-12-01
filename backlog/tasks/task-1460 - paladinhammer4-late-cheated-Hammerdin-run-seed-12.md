---
id: TASK-1460
title: 'paladinhammer4: late-cheated Hammerdin run seed 12'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T15:08:00Z'
updated_date: '2026-12-01T15:32:00Z'
labels:
  - docs
  - probe
milestone: m-26
dependencies: []
priority: medium
ordinal: 682000
card: "paladinhammer4"
branch: agent/paladinhammer4
lane: next
result: "GREEN for seed 12 (CHEATED, mechanics only): Blessed Hammer cast in 154 kills, 0 deaths, writes after start 0. Verified on the lab (bot log), see docs/probes/paladin-hammer-rerun4-2026-12-01.md."
evidence: "scenario loadout.paladin-hammerdin-late-cheated, bot log combat kill last_skill=Blessed Hammer"
owns:
  - "docs/probes/paladin-hammer-rerun4-2026-12-01.md"
  - "docs/probes/test-characters.md"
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
- [x] #1 Run seed 12 and record Blessed Hammer casts and writes after start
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
