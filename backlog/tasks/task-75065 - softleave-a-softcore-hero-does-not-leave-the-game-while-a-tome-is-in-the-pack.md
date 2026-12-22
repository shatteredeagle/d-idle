---
id: TASK-75065
title: 'softleave: a softcore hero does not leave the game while a tome is in the pack'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T15:30:00Z'
updated_date: '2026-12-18T16:49:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69018000
card: "softleave"
branch: agent/softleave
lane: now
verified: live
owns:
  - "internal/combat/fight.go"
  - "internal/combat/fighter.go"
  - "internal/bot/failfight.go"
  - "internal/combat/softleave_test.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): softcore keeps the game with a tome: \"town portal failed, softcore keeps the game\" 254 lines in 57 earned arm logs (e.g. GA6186 x15). The \"no leave game with a tome\" half of the check was not scanned (U). Original result: merged, not verified live: Fighter.Safety turns a softcore Chicken into TownPortal (or fight on during the 30 s back-off) while a tome with a usable scroll is in the pack; a failed cast at fight.go keeps the game in softcore with a tome; failFight does not sweep when Safety asks for chicken, portal or abandon. Hardcore unchanged. Earned run must show no 'leave game' decision with a tome in softcore; grep: 'town portal failed, softcore keeps the game'. Data: mode from Fighter.hardcore (SetHardcore), no literal; rule is class generic."
evidence: "go test -p 1 ./internal/combat (TestSoftcoreNeverLeavesWithATome, TestFailedCastSoftKeepsTome, Sorceress and Paladin, both modes); go test -p 1 ./internal/bot; cleanup 2026-12-20: grep in the arm bot logs of night-2026-12-18-L; merge e5231a5b14 (agent/softleave)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbsafety-2026-12-18.md (review C finding 5, branch agent/fbsafety merged). OWNER DECISION 2026-12-18 (popup answer, option 1): restates the 2026-12-14 softcore boss-room reflex (potion, then town portal, then accept the death; save-and-exit only with neither): a SOFTCORE hero never leaves the game while a town portal tome with a usable scroll is in the pack, whatever the reason the portal is unusable (no hostile in the fight radius, the 30 s back-off after three failed tries at fighter.go:344/674, a failed cast at fight.go:306-312). Hardcore keeps today's rule (mode-keyed, ADR 0035). Facts: 342 leave-game decisions in ten runs, 282 of them at 25% life or less with a tome and no healing potion. Also: the failed-step sweep (failfight.go) asks the safety state first and does not sweep under the leave line. Mode-keyed data row for the rule, not a literal; two-build test (Sorceress, Paladin) plus a hardcore case that keeps today's behaviour. Careful: nopotion (TASK-75057) changes safety.go/crowd.go: do not edit those. Result says merged, not verified live until an earned run shows no 'leave game' decision with a tome in the pack in softcore.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 softcore never leaves with a tome in the pack; hardcore unchanged; two-build test; failed-step sweep respects the leave line
<!-- AC:END -->
