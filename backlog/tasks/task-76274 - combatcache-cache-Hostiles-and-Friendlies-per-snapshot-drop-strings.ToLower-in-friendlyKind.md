---
id: TASK-76274
title: 'combatcache: cache Hostiles and Friendlies per snapshot, drop strings.ToLower in friendlyKind'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T10:04:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: low
ordinal: 69559000
card: "combatcache"
serves: "evidence"
no_milestone: "d2botcpu profile 5b, ~17 percent of Andariel-arm CPU samples"
branch: agent/holdstorm
lane: later
verified: U
owns:
  - "internal/combat/"
result: "not started: card only"
partial: true
partial_reason: "card only, low priority, no worker yet"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
docs/probes/d2bot-cpu-profile-2026-12-18.md section 5b: combat.Hostiles 16.2 percent cumulative, strings.ToLower 6.0 percent, called mostly from combat.friendlyKind and combat.Hostiles.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A per-snapshot cache (keyed on the snapshot pointer) serves Hostiles and Friendlies; decisions identical
- [ ] #2 Before/after benchmark in the result
<!-- AC:END -->
