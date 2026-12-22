---
id: TASK-74449
title: >-
  earned-rogue2: the free Rogue claim fires on the first town trip and a bounded
  errand
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T04:23:00Z'
updated_date: '2026-12-15T22:34:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-15
dependencies: []
priority: medium
ordinal: 68759000
card: "earned-rogue2"
branch: agent/earned-rogue2
lane: next
verified: live
evidence: "earned Paladin seed 6140, andyrecert cache night-2026-12-18/F (ledger: run_label Earned, writes_after_start 0, GREEN, pin 6c033f5d1; docs/probes/earned-andariel-f6140-2026-12-18.md) ; earlier: earned Paladin seed 6140, andyrecert cache night-2026-12-18/F (ledger: run_label Earned, writes_after_start 0, GREEN, pin 6c033f5d1; docs/probes/earned-andariel-f6140-2026-12-18.md) ; earlier: merged via queue #3256 (commit eeb2545, 2026-12-14); not verified live"
owns:
  - "internal/bot/mercclaim.go"
  - "internal/bot/mercclaim_test.go"
  - "internal/bot/rogueerrand_test.go"
  - "internal/bot/playeraction.go"
  - "internal/bot/resource.go"
  - "internal/bot/runner.go"
  - "internal/env/tuning_merc.go"
exclusive: []
contracts: []
result: "Gap proved with the fake env: a town trip for chores walks the hero out in one action so claimStep never saw the visit (rogueClaimStep ran only from runGoal, outside a trip), and a field hero never went home for it. Fix: the claim runs inside the trip (mercChore) in the Encampment, plus a bounded errand (merc.claimErrandClvl 20, merc.claimErrandWaitMin 15, 30 min gap). Act 2+ heroes are not covered (ClaimNeeded is Act 1 only). Offline unit tests, Sorceress and Paladin; not verified live. Build-specific: none. | Cleanup 2026-12-20 (bclean-verify7): the claim fires inside the town trip in an earned run (`merc: claim verified`; 23 later `claim blocked: a merc is already known` lines show the once-only guard) | Cleanup 2026-12-20 (bclean-verify7): the claim fires inside the town trip in an earned run (`merc: claim verified`; 23 later `claim blocked: a merc is already known` lines show the once-only guard)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A trip for chores claims the free Rogue in the Encampment
- [x] #2 A bounded errand (merc.claimErrandClvl, merc.claimErrandWaitMin) takes an untended Act 1 hero home once
- [x] #3 Tests for Sorceress and Paladin
<!-- AC:END -->
