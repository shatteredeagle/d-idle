---
id: TASK-25747
title: 'andy11arm: Andariel gate level knob and clvl 11 arms'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T18:29:00Z'
updated_date: '2026-12-09T19:02:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 25621000
card: "andy11arm"
no_milestone: "user decision 2026-12-09"
branch: agent/andy11-arm
lane: next
result: "Knob quests.andarielGateLevel (dark, default 0 = row 18), arms level.fresh-andariel-b-andy11 and -sorc-b-andy11 (seeds 3900-3907), golden +2 rows 0 changed, validate clean, design note. Not run live."
ship: dark
evidence: level.fresh-andariel-b-andy11 and level.fresh-andariel-sorc-b-andy11 against their -b controls
verified: U
owns:
  - "internal/env/tuning_quests.go"
  - "internal/plandata/actgates.go"
  - "internal/plandata/actgates_test.go"
  - "internal/bot/actgate.go"
  - "internal/bot/actgate_test.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/andy11.json"
  - "data/darklaunch/quests.andarielGateLevel.json"
  - "docs/research/andy11-arm-2026-12-09.md"
  - "docs/knobs.md"
exclusive: []
contracts: []
knob:
  - "quests.andarielGateLevel"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: user decision 2026-12-09, test SoloPlay clvl 11 for Andariel. Done when: arms exist and the default path is unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob quests.andarielGateLevel (default 0 = data row 18) with tests for two classes
- [x] #2 arm rows, seeds, tiers and golden added; validate clean; default golden unchanged
- [x] #3 design note written
<!-- AC:END -->
