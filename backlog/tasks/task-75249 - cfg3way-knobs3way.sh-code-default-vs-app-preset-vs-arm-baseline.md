---
id: TASK-75249
title: 'cfg3way: knobs3way.sh, code default vs app preset vs arm baseline'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:40:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69140000
card: "cfg3way"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/board-1220k
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
verified: U
result: "planned, not done"
owns:
  - "tools/provingground/knobs3way.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 13, Sonnet, size S. Split from the check under tools/ci (card cfg3waychk, lane-ops) because the two paths belong to different lanes. Owner decision 2026-12-20 (A3 answered): the four arm-baseline knobs (bot.castGuardMode, route.brokeWaiveMin, bot.deathPauseResumeMin, quests.autoRetryNoCap) are dropped from new arms. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Prints code default against app preset against arm baseline; run on main it lists today's differences
<!-- AC:END -->
