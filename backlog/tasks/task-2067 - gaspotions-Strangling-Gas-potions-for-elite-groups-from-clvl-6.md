---
id: TASK-2067
title: 'gaspotions: Strangling Gas potions for elite groups from clvl 6'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T18:00:00Z'
labels:
  - docs
  - research
  - lane-bot
  - parked
dependencies: []
priority: low
ordinal: 2067000
card: "gaspotions"
no_milestone: "proposed by priorartcommunity, coordinator picks the milestone"
lane: parked
verified: U
owns:
  - "docs/research/gas-potion-leveling-2026-12.md"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: parked. Community-guide arena study (priorartcommunity, 2026-12-05) that predates the owner order of 2026-12-17: align to SoloLeveling unless OUR earned run proves it bad (docs/decisions.md 2026-12-17 line); the Paladin kills Andariel in earned runs on the SL-aligned setup (docs/probes/earned-andariel-f6140-2026-12-18.md), and arena cells are CHEATED direction only. A new play behaviour outside the SL-aligned setup. Unpark if earned leveling runs (clvl 5 to 12) show elite packs as a main death cause."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every Maxroll class guide throws Strangling Gas at elite groups from clvl 6 and restocks by selling and rebuying. The bot throws none. Done when a leveling run clvl 5 to 12 with and without gas potions gives XP per game minute, gold and deaths, and the target families' poison resist (not Andariel, 80 percent) is listed from monstats.

Source: docs/research/priorart/community-knowledge-2026-12-05.md section 7. Consumer: the actgates.json and plan data owner (coordinator picks the card when the measurement is done).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Throw mechanics and price read from item data
- [ ] #2 Paired leveling runs clvl 5 to 12
<!-- AC:END -->
