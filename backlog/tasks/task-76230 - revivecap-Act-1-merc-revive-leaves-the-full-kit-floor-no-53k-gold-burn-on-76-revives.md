---
id: TASK-76230
title: 'revivecap: Act 1 merc revive leaves the full kit floor (no 53k gold burn on 76 revives)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T16:17:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69547000
card: "revivecap"
serves: "player:barbarian-kills-andariel"
no_milestone: "worker card: no initiative milestone fits"
branch: agent/revivecap
lane: next
verify: live
verified: U
result: "merged, not verified live: KitFloor is always the full kit (ignores KitFull, falls back to the default kit when Kit is 0); two-class test"
evidence: "go test -p 1 ./internal/merc ./cmd/d2bot; TestReviveKeepsFullKitFloor"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned G1 row: merc revive spend per hour stays under the cap and the kit floor line shows the full kit"
started: 2026-12-31
owns:
  - "internal/merc/"
  - "docs/revivecap.md"
  - "internal/survival/sleconrevive_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-31 18:11'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go via coordinator 2026-12-31. Evidence 129527: 76 revives = 53,520 gold, 326 skipped need-price=310. Hero path internal/merc/policy.go ShouldRevive (about line 253), Ctx.KitFloor (about line 311), Knobs.KitReservePctFullKit. Class-neutral.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ShouldRevive in an Act 1 hero leaves the FULL kit floor: gap 1 KitReservePctFullKit 50 no longer undercuts it; gap 2 KitFloor is not 0 when Kit is unknown
- [x] #2 Two-class test (Barbarian plus one other class) on the same rule; no class check in Go
- [ ] #3 Live check: earned G1 row: merc revive spend per hour stays under the cap and the kit floor line shows the full kit (live check)
<!-- AC:END -->
