---
id: TASK-74440
title: 'earned-potions: potion economics (mana gate by build, spend cap)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T03:21:00Z'
updated_date: '2026-12-15T22:32:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-15
dependencies: []
priority: medium
ordinal: 68757000
card: "earned-potions"
branch: agent/earned-potions
lane: next
verified: live
evidence: "earned Paladin seed 6101, night-2026-12-16.run1 (Earned, writes_after_start 0, pin 6279428cb); earned Paladin seed 6140, andyrecert cache night-2026-12-18/F (ledger: run_label Earned, writes_after_start 0, GREEN, pin 6c033f5d1; docs/probes/earned-andariel-f6140-2026-12-18.md) ; earlier: earned Paladin seed 6101, night-2026-12-16.run1 (Earned, writes_after_start 0, pin 6279428cb); earned Paladin seed 6140, andyrecert cache night-2026-12-18/F (ledger: run_label Earned, writes_after_start 0, GREEN, pin 6c033f5d1; docs/probes/earned-andariel-f6140-2026-12-18.md) ; earlier: merged via queue #3245 (commit a2dae75, 2026-12-14); not verified live"
result: "Mana gate by build (ManaBuyFor, belt_mana_from_clvl) and town.potionSpendPct 70 visit cap; offline sim only (town rig on real tables), not verified live. Akara stock stays Minor only in the probes (U whether real). | Cleanup 2026-12-20 (bclean-verify7): potion spend cap fired in an earned run: `shop: potion spend cap` at game minute 3404 of seed 6101 (docs/probes/portal-supply-2026-12-16.md); `shop: potion plan` lines carry the mana gate fields in 6140 | Cleanup 2026-12-20 (bclean-verify7): potion spend cap fired in an earned run: `shop: potion spend cap` at game minute 3404 of seed 6101 (docs/probes/portal-supply-2026-12-16.md); `shop: potion plan` lines carry the mana gate fields in 6140"
owns:
  - "internal/town/shop.go"
  - "internal/town/earnedpotions_test.go"
  - "internal/town/manarestock_test.go"
  - "internal/resource/manaheavy.go"
  - "internal/resource/poverty.go"
  - "internal/env/tuning_town.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A build whose mana skills are not open buys no mana potion (data: belt_mana_from_clvl)
- [x] #2 Potions beyond the kit floor spend at most town.potionSpendPct of the visit gold, less the missing portal scroll
<!-- AC:END -->
