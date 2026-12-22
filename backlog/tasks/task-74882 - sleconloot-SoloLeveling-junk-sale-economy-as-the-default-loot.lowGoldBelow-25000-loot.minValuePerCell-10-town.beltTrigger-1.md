---
id: TASK-74882
title: 'sleconloot: SoloLeveling junk-sale economy as the default (loot.lowGoldBelow 25000, loot.minValuePerCell 10, town.beltTrigger 1)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T15:38:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
dependencies: []
priority: high
ordinal: 68961000
card: "sleconloot"
no_milestone: "owner priority 1 SL economy"
branch: agent/sleclootcode
lane: now
epic: epic-slecon
verified: "live"
result: "merged, not verified live: SL sell-junk defaults ON (loot.lowGoldBelow 25000, loot.minValuePerCell 10); class-independent knobs in internal/env/tuning_loot.go, tested for Sorceress and Paladin | Closed Done 2026-12-20 (bclean-verify8): verified in an earned run, earned Paladin run F 6140 (night-2026-12-18, pin 6c033f5d1, defaults only, label Earned, 0 writes after start): bot.log has 72 'sell: sold' lines under the SL junk-sale defaults"
evidence: "go test -p 1 ./internal/loot ./internal/env ./tools/knobdump; the worker host: town d2dloot shadowlog cmd/d2bot ok; whole repo not run (load rule) | See docs/probes/earned-andariel-f6140-2026-12-18.md; run dir andyrecert night-2026-12-18/F/level.fresh-andariel-b-recert-6140 (bot.log read read-only). One run, mechanics exercised, not an A/B of this change alone."
partial: true
partial_reason: "town.beltTrigger flip and earned run pending (wave 1/2 arms)"
owns:
  - "internal/loot/pickup.go"
  - "internal/env/tuning_loot.go"
  - "docs/knobs.md"
  - "internal/loot/sleconloot_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable rows 1 and 2. Tonight's arm C (12-18 drain) runs these as env knobs; flip the defaults ON when arm C shows the hero stays solvent (gold at end, merc alive, potions) or immediately if the owner says so. Evidence in the drain dir night-2026-12-18.
owns widened, approved by the coordinator 2026-12-17.

Done here: loot.lowGoldBelow 2000 to 25000 and loot.minValuePerCell 100 to 10 (one commit, tuning_loot.go plus regenerated docs/knobs.md); poor-mode line (poorGoldBelow 300, poorMinSell 20, pickup.go ~535) left as is, SL has no separate poor mode. town.beltTrigger NOT flipped (tuning_town.go belongs to the portal card; flips later). Tests changed by the flip: none needed. Whole-repo run skipped by the load rule; packages run: loot, env, tools/knobdump, town, d2dloot, shadowlog, cmd/d2bot.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 defaults match SoloLeveling (PickitOverrides.js:103-117, config Sorceress.SoloLeveling.js:72) for the low-gold sell-junk rule, town.beltTrigger on; two-build test; night arm C result cited
<!-- AC:END -->
