---
id: TASK-75057
title: >-
  nopotion: retreat then cast when the portal is blocked and nothing is left to
  drink
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T14:56:00Z'
updated_date: '2026-12-18T16:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69015000
card: "nopotion"
branch: agent/nopotion
lane: now
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): potionless retreat rule fired in earned arms: \"crowd: potionless retreat then portal\" 16 lines in 7 logs (GC6186 x3, LB6191 x3, LB6192 x3 ...). The second half of the check (fewer \"no rule asks\" lines at 26-39 percent) was not measured (U). Original result: merged, not verified live. Softcore, exposed cast, no potion in the belt: Decide returns CrowdAbandon (step away up to 20 subtiles, then portal); crowdAct drinks from the pack first, and skips the walk with a runner close (RunnerGuard) or when pinned. Hardcore, staged and cooldown cases unchanged. Earned run: grep 'crowd: potionless retreat then portal' and fewer 'no rule asks' lines at 26-39% life."
evidence: "go test -p 1 ./internal/combat (TestPotionlessRetreatThenPortal Sorceress+Paladin bars, TestPotionlessAbandonRetreatsThenPortals); cleanup 2026-12-20: grep \"potionless retreat then portal\" in the arm bot logs; merge 7d036a1f7d (agent/nopotion)"
owns:
  - "internal/combat/safety.go"
  - "internal/combat/safety_test.go"
  - "internal/combat/crowd.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbsafety-2026-12-18.md (review C, branch agent/fbsafety). Finding 3 (V, 636 logged cases): with no belt potion and one adjacent monster the safety layer returns no action from the drink line to 25% life (safety.go:283 then :178), the potionless dead zone; this corrects a reading in TASK-75036. Fix: in that case return a retreat-then-portal action (runner guard respected); the escape-blocked log line names the new outcome. Two-build test (Sorceress and Paladin). Changes play on purpose in a case that today does nothing: result says merged, not verified live until an earned run shows fewer 'no rule asks' lines at 26-39% life.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 potionless case returns retreat-then-portal, two-build test
<!-- AC:END -->
