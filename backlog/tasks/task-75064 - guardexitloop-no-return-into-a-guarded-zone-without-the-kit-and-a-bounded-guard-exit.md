---
id: TASK-75064
title: >-
  guardexitloop: no return into a guarded zone without the kit, and a bounded
  guard exit
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T15:00:00Z'
updated_date: '2026-12-18T18:12:00Z'
labels:
  - bot
  - bug
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 69015000
card: "guardexitloop"
branch: agent/guardexitloop
lane: next
verified: live
owns:
  - "internal/bot/tripreturn.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/tripreturn_test.go"
  - "internal/bot/routeguard_test.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): guard exit bound: \"guard: two exits failed, nobody near: leaving the game\" 234 lines in 43 arm logs and \"action failed\" what=guard exit 60 in GB6187 (not an unbounded loop: 3 leave decisions); the refusal line \"back to field: the portal leads into a guarded zone\" fires 18783 times in 39 logs, so the refusal itself works but logs often (observation). Original result: merged, not verified live: returnToField refuses the portal into the zone just left when the route guard refuses it (errAreaGated, log 'the portal leads into a guarded zone'); guardedExit leaves the game after 2 failed exits with no hostile within 20 (log 'guard: two exits failed, nobody near: leaving the game'). Earned-run check: count 'action failed what=guard exit' per run. Build-specific: none (no class data touched; tests run Sorceress and Paladin)."
evidence: "go vet ./internal/bot; go test -p 1 ./internal/bot (TestGuardExit*, TestReturnToFieldNeverPortalsIntoAGuardedZone, TestPortalIntoGuardOnlyForTheZoneLeft); cleanup 2026-12-20: arm bot logs GB6187, GA6188 and others; merge 5b6c8d4e2a (agent/guardexitloop)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbrecover-2026-12-18.md (review D, branch agent/fbrecover). Finding 4 (V): the hero is back in a guarded zone with no scroll and the way out is a shut door: 347 guard exits, 314 failed (routeguard.go:403-433). Acceptance: (1) a trip whose return zone equals the zone left and is refused by the route guard for the kit does not take the portal back; two-class test; (2) after two failed guard exits with nothing hostile near the hero leaves and re-enters the game, logged once; (3) lab check named: 'action failed what=guard exit' per run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 no return without kit, bounded guard exit, two-class test
<!-- AC:END -->
