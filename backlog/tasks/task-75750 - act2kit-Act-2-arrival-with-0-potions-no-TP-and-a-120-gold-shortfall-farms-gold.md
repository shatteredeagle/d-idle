---
id: TASK-75750
title: >-
  act2kit: Act 2 arrival with 0 potions, no TP and a 120-gold shortfall farms
  gold
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T18:33:00Z'
updated_date: '2026-12-24T19:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69366000
card: "act2kit"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/act2kit
lane: next
verify: live
verified: U
owns:
  - "internal/resource/recovery.go"
  - "internal/resource/recovery_test.go"
  - "internal/resource/recoverykit_test.go"
exclusive: []
result: "merged, not verified live. RecoveryCheck stalled hold no longer blocks a bare hero (NoPortal && LowKit); inert until internal/bot/broke.go:77 passes NoPortal: !in.HasTP (bot card). Cause tag: V by code read that the stalled hold was the only start gate LowKit did not lift; U that this was the Druid R1 6727 cause (no recovery log lines read).; inert until the bot wiring merges"
evidence: "go test -p 1 ./internal/resource (TestRecoveryStalledHoldLiftedForBareKit, caster and melee kit)"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24 (item 3 of the lane-bot assignments). Evidence: Druid R1 6727 bot.log 07:27 'not ready: early road (0 healing potions < 2 for the act2_sewers road); needs 120 more gold' and 'route guard (no town portal)'. Precedent: docs/research/sl-resupply-stall-2026-12-24.md (SoloLeveling Check.brokeAf from clvl 15: a broke hero farms gold instead of waiting; section 5; Druid 6724 and Assassin 6721 arrived in Lut Gholein with 0 potions, 0 tp, gold 70 to 126). resource.RecoveryCheck (recovery.go:55) starts only when gold is under RecoveryKitGold and Shortfall > Gold outside the cooldown; find why the Act 2 arrival case does not start it (cooldown, stalled hold, Shortfall not counting the road kit) and fix it as data in Tuning. If the fix needs internal/bot wiring (bot lane) STOP and report it as a linked bot card. Any knob default change is a CFG card and goes alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A hero that arrives in a new act with 0 healing potions, no town portal and a kit shortfall above its purse (Druid R1 6727: 'needs 120 more gold') starts the recovery gold farm instead of being refused by the road gate; the exit ends when the purse covers the shortfall (KitReason)
- [x] #2 Test for two builds (Druid and one other); no class or skill literal in Go
- [x] #3 The card result says what is verified live and what is not, and names any bot-lane wiring (internal/bot) that is still needed
<!-- AC:END -->
