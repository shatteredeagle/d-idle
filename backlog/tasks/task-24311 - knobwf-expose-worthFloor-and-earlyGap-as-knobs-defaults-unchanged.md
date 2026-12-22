---
id: TASK-24311
title: 'knobwf: expose worthFloor and earlyGap as knobs (defaults unchanged)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T20:59:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 18211000
card: "knobwf"
branch: agent/knobwf
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/bot/goal.go"
  - "internal/bot/plan.go"
  - "internal/bot/gatefloor_test.go"
  - "internal/env/tuning_route.go"
exclusive: []
contracts: []
result: "campaign.worthFloor (4) and campaign.earlyGap (2) are knobs, defaults unchanged, zero-diff grid test over sorceress and paladin clvl 1-40; not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 campaign.worthFloor and campaign.earlyGap knobs, defaults 4 and 2, zero-diff grid test
<!-- AC:END -->
