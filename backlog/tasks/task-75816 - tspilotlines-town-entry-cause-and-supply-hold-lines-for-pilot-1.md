---
id: TASK-75816
title: 'tspilotlines: town entry cause and supply hold lines for pilot 1'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-25T20:40:00Z'
updated_date: '2026-12-26T03:13:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69391000
card: "tspilotlines"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tspilotlines
lane: next
ship: on
verified: U
result: "merged, not verified live. Town-side lines added in internal/town/chores.go (log only, no behaviour change, no new knob). (1) `town: supply visit` with fields cause=supply reason=<trip reason> beltTrigger minHP gold lifePct, written once at the start of a visit that came for healing potions (trip reason hp or emptyhp), ONLY with town.classSupply 1 (absent with 0). (2) `town: leaving without healing potion` with fields gold lifePct lifeAtStart lowLife, written at the end of a visit that leaves belt plus pack with zero healing potions (hold: gold bought none); lowLife=true when life was under 60 percent at the start or end. The bot's own `town entry` line (emitter, cause) lives in internal/bot/townentry.go (outside this card, bot lane): its cause is the plan why code or guard intent, not literally supply; the lab row should take supply from the town-side line above and the timing from the `town entry` line. Barbarian (row beltTrigger 0, minHP 4) and Sorceress (global rule, minHP 2) tested."
evidence: "go vet ./internal/town; go test on the worker host, -p 1 ./internal/town ok (TestSupplyVisitLine, TestSupplyHoldLine); GOOS=windows go vet ok"
owns:
  - "internal/town/chores.go"
  - "internal/town/chores_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 6, hero part (section 4.1). The pilot-1 row (Barbarian go-home rule, cards supplyknob TASK-75766, supplywire TASK-75769, supplyarm TASK-75767) asserts a town entry line whose cause names supply within 3 virtual minutes and a purchase or hold line when the hero leaves town with zero healing potions below 60 percent life. The plan did not read internal/town/chores.go, so the exact lines are U: this card confirms the lines exist with fixed text, or adds them, and records the exact strings for the lab row. Context: TASK-75806.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 town entry line carries cause=supply (or the existing cause name) for the go-home trigger with town.classSupply 1, none with 0 (test)
- [x] #2 A purchase-or-hold line exists for leaving town with zero healing potions and life under 60 percent; the card defines which and records the exact message
- [x] #3 Test against Barbarian (beltTrigger 0, tripMinHPPotions 4) and Sorceress (own row), two-build rule
- [x] #4 The exact line strings are listed in the card result for the lab row
<!-- AC:END -->
