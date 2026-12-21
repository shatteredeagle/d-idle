---
id: TASK-75254
title: 'lanedec-freeze: lever freeze, seven rules, and the 2026-12-20 approvals'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:42:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 69145000
card: "lanedec-freeze"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/lanedec-freeze
lane: next
verified: U
result: "DECIDED by the owner 2026-12-20 (relayed by the coordinator): NOW set and the seven-rule lever freeze approved (text in docs/research/lever-freeze-2026-12-20.md); Sorceress experiment approved (sorcexp); A5 arbiter shadow retired from the tick (shadowout); A3 the four arm-baseline knobs dropped from new arms (cfg3way, cfg3waychk). decisions.md line: the coordinator files it separately."
partial: true
partial_reason: "the decisions.md line is filed by the coordinator"
owns:
  - "docs/research/lever-freeze-2026-12-20.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: every card that adds or changes a knob (lane-bot, lane-hero, lane-lab). Owner decisions 2026-12-20 recorded here: the NOW set and the lever freeze approved; the Sorceress experiment (card sorcexp) approved; the A5 arbiter shadow is retired from the tick (card shadowout); the four arm-baseline knobs (bot.castGuardMode, route.brokeWaiveMin, bot.deathPauseResumeMin, quests.autoRetryNoCap) are dropped from new arms (A3, cards cfg3way and cfg3waychk).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The seven freeze rules of R3 section 5.5 are recorded in docs/research/lever-freeze-2026-12-20.md and in result:
- [ ] #2 The coordinator files the docs/decisions.md line separately (this card does not set allow-adr)
<!-- AC:END -->
