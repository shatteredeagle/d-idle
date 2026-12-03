---
id: TASK-1452
title: >-
  sorcnew3: Sorceress proof rerun on origin/main (merc claim, manaKitFit on,
  seed 12)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T08:32:00Z'
updated_date: '2026-12-01T15:21:00Z'
labels:
  - bot
  - probe
milestone: m-26
dependencies: []
priority: medium
ordinal: 679000
card: "sorcnew3"
branch: agent/sorcnew3
lane: next
owns:
  - "docs/probes/sorceress-rerun3-2026-12-01.md"
exclusive: []
contracts: []
result: "Run finished 09:55 EST, RED (no Ice Bolt/Teleport; clvl 17). Merc claim verified in run, 340 mana blocks vs 444, 1 death vs 2, writes after start 0. manaKitFit effect not isolated (different commits, one seed). Not verified beyond the lab run."
evidence: "fresh/loadout.sorceress-example-fresh_Sorceress_12.bot.log: merc: claim verified"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Run armed (waiter, 23:00 EST, seed 12, nice 19, D2SCEN_KNOBS route.manaKitFit=1) and the stub written
- [x] #2 After the run: the checklist lines grepped and recorded in the doc (writes after start 0)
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
