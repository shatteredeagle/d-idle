---
id: TASK-75065
title: 'softleave: a softcore hero does not leave the game while a tome is in the pack'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-18T15:30:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69018000
card: "softleave"
branch: agent/softleave
lane: now
verified: U
owns:
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "internal/bot/failfight.go"
  - "internal/combat/softleave_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-18 16:02'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbsafety-2026-12-18.md (review C finding 5, branch agent/fbsafety merged). OWNER DECISION 2026-12-18 (popup answer, option 1): restates the 2026-12-14 softcore boss-room reflex (potion, then town portal, then accept the death; save-and-exit only with neither): a SOFTCORE hero never leaves the game while a town portal tome with a usable scroll is in the pack, whatever the reason the portal is unusable (no hostile in the fight radius, the 30 s back-off after three failed tries at fighter.go:344/674, a failed cast at fight.go:306-312). Hardcore keeps today's rule (mode-keyed, ADR 0035). Facts: 342 leave-game decisions in ten runs, 282 of them at 25% life or less with a tome and no healing potion. Also: the failed-step sweep (failfight.go) asks the safety state first and does not sweep under the leave line. Mode-keyed data row for the rule, not a literal; two-build test (Sorceress, Paladin) plus a hardcore case that keeps today's behaviour. Careful: nopotion (TASK-75057) changes safety.go/crowd.go: do not edit those. Result says merged, not verified live until an earned run shows no 'leave game' decision with a tome in the pack in softcore.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 softcore never leaves with a tome in the pack; hardcore unchanged; two-build test; failed-step sweep respects the leave line
<!-- AC:END -->
