---
id: TASK-75544
title: 'amazonbowup: the sololeveling Amazon upgrades her bow before the first boss run'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T12:59:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69297000
card: "amazonbowup"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/amazoncards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon run shows zone entry dmg above 1-4 before the first board run"
started: 2026-12-23
owns:
  - "internal/gear/score.go"
  - "internal/gear/score_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 1 (Short Bow dmg 1-4 from clvl 3 to 19, Andariel at 88-100 percent in 28 of 34 runs). Study first: why no weapon upgrade in 15 clvl (gear rebuy only naked or under gearDecisions policy, weapon slot scoring, vendor stock). Owner decision: emulate SoloLeveling, so check SL launcher and bow tiers and put them in build data, no skill ids in code. Owns is a first guess: the worker may re-scope with the coordinator (hero lane). Done when: offline test on Amazon plus a second class; hash effect stated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 doc or card note says why the bow was never replaced (file:line) and which SoloLeveling bow tier applies
- [ ] #2 fix with tests on Amazon and one other class; config_hash effect stated
- [ ] #3 Live check: an earned Amazon run shows zone entry dmg above 1-4 before the first board run (live check)
<!-- AC:END -->
