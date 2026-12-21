---
id: TASK-75005
title: 'drinkC: rejuvenation potion line 35 to 40 (SoloLeveling parity)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T23:48:00Z'
updated_date: '2026-12-18T01:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
milestone: m-21
dependencies: []
priority: medium
ordinal: 68989000
card: "drinkC"
branch: agent/drinkC
lane: later
verified: U
live_check: "earned Paladin row, grep 'potion: drinking' lines for rejuvenation; success: rejuvenation drunk at or below 40 percent life (combat.drinkRejuvPct 40), no regression in deaths per hour"
owns:
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
  - "internal/env/drinkc_test.go"
  - "internal/combat/bandhealth_test.go"
exclusive: []
contracts: []
result: "merged, not verified live: combat.drinkRejuvPct 35 -> 40 (SoloLeveling Paladin.SoloLeveling.js l.103); drink stays 55, SL 75 documented as an arm-only knob"
evidence: "go test -p 1 env combat survival bot modevars cmd/d2bot on the worker host; TestRejuvDefaultSoloLevelingParity"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner standing order to align to SoloLeveling; coordinator shipped rejuv only, drink 75 breaks kite/crowd/danger lines so it stays an arm knob.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 combat.drinkRejuvPct default 40 (was 35), SL l.103; drink stays 55, documented as SL 75 arm knob
<!-- AC:END -->
