---
id: TASK-75014
title: 'sorcattack: Sorceress casts Fire Bolt about half the time though Charged Bolt has the points'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T02:07:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-17
dependencies: []
priority: high
ordinal: 68994000
card: "sorcattack"
branch: agent/sorcattack
lane: next
verified: U
owns:
  - "internal/combat"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Arm GS logs: Sorc 6131 Charged Bolt 3185 vs Fire Bolt 3107 although the profile order puts Charged Bolt first. Fire Bolt takes every engage at distance 12+ (Charged Bolt range 10, Fire Bolt 20).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cause of the Fire Bolt share found from code and the GS logs and written in the card result
- [ ] #2 Fix is data-first, two-class test (Sorceress plus one other), no skill literals in Go
- [ ] #3 result says merged, not verified live; live check named
<!-- AC:END -->
