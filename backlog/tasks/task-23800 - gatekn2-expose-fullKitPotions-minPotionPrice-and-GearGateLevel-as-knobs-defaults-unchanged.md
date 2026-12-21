---
id: TASK-23800
title: 'gatekn2: expose fullKitPotions, minPotionPrice and GearGateLevel as knobs (defaults unchanged)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T20:38:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 18211000
card: "gatekn2"
branch: agent/gatekn2
verified: offline
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/env/tuning_resource.go"
  - "internal/env/tuning_route.go"
  - "internal/resource/tuning.go"
  - "internal/resource/gear.go"
  - "internal/resource/gear_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/death.go"
  - "internal/bot/leveling.go"
  - "internal/bot/denshuttle_test.go"
  - "docs/knobs.md"
  - "cmd/d2bot/resource_test.go"
result: "Three knobs at today's values: campaign.fullKitPotions 4 (was const fullKitPotions), resource.potionTripMinGold 30 (was const minPotionPrice; readers goal.go potion trip and the two sell chores) and resource.gearGateLevel 5 (was resource.GearGateLevel, kept as the default; GearTune.GateLevel, 0 falls back to it; death.go reads the knob). Zero diff proven by grid tests (class x level x potions x gold x gate mode in internal/resource, class x potions in internal/bot). Descriptions cite SoloPlay C18/C19 and SoloLeveling D4. docs/knobs.md regenerated. Not run, nothing verified live. | Cleanup 2026-12-20 (bclean-verify4): three knobs at today values, zero-diff grid tests on two classes; arms belong to the kit-gate true-up."
evidence: "merged to main, merge commit 132ca15ba (board-close sweep 2026-12-17: status from the card and git, no new run) | merge commit 132ca15ba; docs/knobs.md regenerated."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Three knobs at today's values; zero-diff grid tests for two classes
- [x] #2 docs/knobs.md regenerated
- [ ] #3 Live: run the arms (not done, no lab run)
<!-- AC:END -->
