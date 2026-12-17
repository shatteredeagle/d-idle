---
id: TASK-2560
title: 'slgear: gear score equip knob and fresh Paladin to Andariel A/B'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-06T10:00:00Z'
updated_date: '2026-12-07 21:47'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 735000
card: "slgear"
no_milestone: "owner experiment 2026-12-06"
branch: agent/slgear
lane: next
verified: U
partial: true
partial_reason: "A/B runs on seed 2600 launched 2026-12-06 (jobs 20261206-130258-15146c-f330f8 and 20261206-133218-1759e0-5a395e) were still reaching Andariel when the branch was queued; seeds 2601 to 2605 not launched"
owns:
  - "internal/leveler/gearscore.go"
  - "internal/leveler/gearscore_test.go"
  - "internal/leveler/equip.go"
  - "internal/leveler/score.go"
  - "internal/leveler/shop.go"
  - "internal/env/tuning_leveler.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/levelfresh.sh"
  - "data/seeds/heldout.d/slgear.json"
  - "docs/gear-score-equip.md"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/tiers.json"
evidence: "go test ./internal/leveler ./internal/env ./internal/gearscore ./tools/knobdump ok (Paladin and Sorceress); live A/B numbers in docs/gear-score-equip.md"
result: "knob leveler.gearScore (default 0, opt-in experiment, no dark-launch row): equip and shop rate items with internal/gearscore. Rows level.fresh-andariel-a/-b (fresh earned Paladin, zero setup writes, stop on Andariel kill). Live results: see docs/gear-score-equip.md (U until filled)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner asked for a fresh Paladin on the SoloLeveling start table choosing gear by the gear score, measured against the default. Done when: the knob exists at default 0, tests pass for two classes, and the A/B runs (seeds 2600 to 2605) are recorded or the partial numbers are written down.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob leveler.gearScore (default 0) feeds the equip and shop choice, tests for Paladin and Sorceress
- [ ] #2 A/B rows run on the Mac lab and the numbers are recorded in docs/gear-score-equip.md
<!-- AC:END -->
