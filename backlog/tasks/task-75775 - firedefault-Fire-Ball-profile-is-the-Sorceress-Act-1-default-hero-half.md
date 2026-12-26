---
id: TASK-75775
title: 'firedefault: Fire Ball profile is the Sorceress Act 1 default (hero half)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-25T01:02:00Z'
updated_date: '2026-12-25T04:08:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: high
ordinal: 69375000
card: "firedefault"
no_milestone: "owner A6 decision 2026-12-24 relayed by the coordinator, class-survival study item 1"
branch: agent/firedefault
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
ship: on
evidence: "go test -p 1 ./internal/combat/... ok (TestSorceressDefaultIsFire, TestExplicitBuildsUnchanged); live arms level.fresh-andariel-sorc-b with the fire profile still to run (lab card)"
verify: live
verified: U
result: "merged, not verified live: Sorceress default (empty or class-only build id) resolves to sorceress/fire via a data marker default:true in profiles.json; explicit builds (blizzard, lightning, nova, ...) and Paladin unchanged; unknown ids still error"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned lab arms: 3+ seeds level.fresh-andariel-sorc-b, Andariel killed, deaths per run under 50, writes after start 0 (lab card, not this lane)"
started: 2026-12-24
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/firedefault_test.go"
  - "internal/combat/classdata.go"
  - "release/gates.json"
  - "docs/knobs.md"
  - "internal/combat/profileid_test.go"
  - "internal/combat/sim_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decided (A6, 2026-12-24) Fire Ball is the Sorceress Act 1 reference. Hero half of study item 1 (docs/research/class-survival-2026-12-24.md section 8): the profile row. The plan table half (sololeveling_sorceress_leveling) is a bot-lane card. Defaults-changing: goes through the queue alone, after supplyknob and kolbotbarbmarks. Done when the default resolves to fire and the test passes; result says merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A fresh Sorceress with no build named gets the fire profile for Act 1 (data row, no skill literal in Go)
- [x] #2 Test on two builds: default Sorceress resolves to fire; Paladin and an explicit Sorceress build (nova) unchanged
- [x] #3 Unknown class or build still errors, no silent fallback
- [ ] #4 Live check: earned lab arms: 3+ seeds level.fresh-andariel-sorc-b, Andariel killed, deaths per run under 50, writes after start 0 (lab card, not this lane) (live check)
<!-- AC:END -->
