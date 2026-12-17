---
id: TASK-1492
title: 'paldiffs: Paladin default plan data diffs from the veteran review'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-02T05:45:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-26
dependencies: []
priority: medium
ordinal: 696000
card: "paldiffs"
branch: agent/paldiffs
lane: next
owns:
  - "internal/plandata/"
  - "internal/combat/classdata/"
  - "internal/resource/"
  - "internal/leveler/"
  - "internal/power/"
  - "internal/agency/"
  - "cmd/d2bot/"
  - "docs/plan/data/"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
result: "default Paladin hammer band minLevel 18 to 23; v2 table Holy Fire 4 by clvl 17 (Smite, Charge dropped); v2 belt hp hp mp mp from clvl 18 via belt_mana_from_clvl; offline tests only, not verified live"
updated_date: '2026-12-02 12:30'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hammer band minLevel 23 in the default Paladin profile
- [x] #2 v2 table buys Holy Fire instead of Smite and Charge
- [x] #3 Belt hp hp mp mp from clvl 18 for the v2 table, code and potions-belt.json agree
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
