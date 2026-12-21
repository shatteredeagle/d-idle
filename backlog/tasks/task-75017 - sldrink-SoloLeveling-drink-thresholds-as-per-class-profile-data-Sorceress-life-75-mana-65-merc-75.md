---
id: TASK-75017
title: >-
  sldrink: SoloLeveling drink thresholds as per-class profile data (Sorceress
  life 75, mana 65, merc 75)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T03:53:00Z'
updated_date: '2026-12-18T06:51:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-17
dependencies: []
priority: high
ordinal: 68995000
card: "sldrink"
branch: agent/sldrink
lane: next
verified: U
live_check: "earned Sorceress row on sololeveling_sorceress_start: success: bot.log potion drink lines show life 75 and mana 65 thresholds from the drink profile; Paladin rows keep the knobs"
owns:
  - "internal/env"
  - "internal/combat"
  - "docs/knobs.md"
exclusive: []
contracts: []
result: "merged, not verified live. Profile field drink {lifePct, manaPct, source} (internal/combat/drinkrule.go) on sorceress/lightning, the combat profile of build sololeveling_sorceress_start: life 75, mana 65 (SL UseHP 75, UseMP 65). Every other profile has no block and keeps the knobs (Paladin, Sorceress cold unchanged, tested). Side effect: the three fallback-lightning builds use the same profile and also get 75/65 (their plan files are outside owns). Merc: knob merc.potionLifePct already exists with default 75 = SL UseMercHP, so no merc field was added. LifeChicken 10 not applied (combat.chickenPct 25 is the safer line, range 10..45 allows 10 for a test). Knobs for lane-lab via D2SCEN_KNOBS to test the same values on other profiles: combat.drinkLifePct=75, combat.drinkManaPct=65 (max widened 60 to 65), combat.chickenPct, merc.potionLifePct. Live check: first Sorceress death's lifeTrail shows drink/retreat earlier than before."
evidence: "go vet and go test -p 1 ./internal/env ./internal/combat on the worker host; TestDrinkRule; tools/preflight-local.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SL Sorceress config: UseHP 75, UseMP 65, UseMercHP 75, LifeChicken 10. Ours: combat.drinkLifePct 55, combat.drinkManaPct 25 (range 5..60, so 65 is out of range).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per-class drink fields in profile data, default = today's values for every other profile; Sorceress start build 75/65/merc 75
- [x] #2 Two-class test (Sorceress plus Paladin unchanged); knob names listed in result
- [x] #3 result says merged, not verified live; live check named
<!-- AC:END -->
