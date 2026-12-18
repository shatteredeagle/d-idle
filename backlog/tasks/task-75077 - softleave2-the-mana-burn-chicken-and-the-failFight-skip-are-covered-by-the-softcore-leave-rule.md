---
id: TASK-75077
title: 'softleave2: the mana-burn chicken and the failFight skip are covered by the softcore leave rule'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T16:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 69025000
card: "softleave2"
branch: agent/softleave2
lane: next
verified: U
owns:
  - "internal/combat/hard.go"
  - "internal/bot/failfight_test.go"
  - "internal/bot/fakes_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of softleave (TASK-75065; owner decision: a softcore hero never leaves the game while a tome with a usable scroll is in the pack). Gaps lane-bot named: (1) hard.go:130 mana-burn chicken calls Act(Chicken) directly and bypasses softNoLeave: route it through Fighter.Safety's softNoLeave wrapper; hardcore unchanged. (2) no bot-level test that failFight does not sweep when Fighter.Safety answers Chicken/TownPortal/CrowdAbandon: add it (suggested: fakeFighter.safety Chicken + 5 hostiles, expect 0 clear calls) in failfight_test.go/fakes_test.go. Two builds, softcore and hardcore. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 mana-burn chicken respects the softcore rule, failFight skip test, two builds
<!-- AC:END -->
