---
id: TASK-75750
title: 'act2kit: Act 2 arrival with 0 potions, no TP and a 120-gold shortfall farms gold'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T18:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69366000
card: "act2kit"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/lanecards1224
lane: next
verify: live
verified: U
owns:
  - "internal/resource/recovery.go"
  - "internal/resource/recovery_test.go"
  - "internal/resource/recoverykit_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24 (item 3 of the lane-bot assignments). Evidence: Druid R1 6727 bot.log 07:27 'not ready: early road (0 healing potions < 2 for the act2_sewers road); needs 120 more gold' and 'route guard (no town portal)'. Precedent: docs/research/sl-resupply-stall-2026-12-24.md (SoloLeveling Check.brokeAf from clvl 15: a broke hero farms gold instead of waiting; section 5; Druid 6724 and Assassin 6721 arrived in Lut Gholein with 0 potions, 0 tp, gold 70 to 126). resource.RecoveryCheck (recovery.go:55) starts only when gold is under RecoveryKitGold and Shortfall > Gold outside the cooldown; find why the Act 2 arrival case does not start it (cooldown, stalled hold, Shortfall not counting the road kit) and fix it as data in Tuning. If the fix needs internal/bot wiring (bot lane) STOP and report it as a linked bot card. Any knob default change is a CFG card and goes alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A hero that arrives in a new act with 0 healing potions, no town portal and a kit shortfall above its purse (Druid R1 6727: 'needs 120 more gold') starts the recovery gold farm instead of being refused by the road gate; the exit ends when the purse covers the shortfall (KitReason)
- [ ] #2 Test for two builds (Druid and one other); no class or skill literal in Go
- [ ] #3 The card result says what is verified live and what is not, and names any bot-lane wiring (internal/bot) that is still needed
<!-- AC:END -->
