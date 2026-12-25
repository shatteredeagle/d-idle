---
id: TASK-75803
title: 'baregold: Barbarian bare-gold survival, dark knobs'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-25T18:08:00Z'
updated_date: '2026-12-25T19:33:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69382000
card: "baregold"
no_milestone: "class-survival study 2026-12-24, coordinator go"
branch: agent/baregold
lane: next
ship: dark
verified: U
result: 'merged, not verified live; knobs default 0 (town.classSupply Barbarian row already existed, gained potionsFirstGold 300; new combat.noPotionHomePct, a % rather than a bool). Live check: Barbarian pair knobs on vs off (lane-lab).'
evidence: 'go test -p 1 ./internal/combat ./internal/env; the worker host: go test ./internal/town (Supply, PotionsFirst); tools/preflight-local.sh'
owns:
  - "internal/town/supplypolicy.go"
  - "internal/town/supplypolicy.json"
  - "internal/town/supplypolicy_test.go"
  - "internal/town/shop.go"
  - "internal/combat/safety.go"
  - "internal/combat/nopotionhome_test.go"
  - "internal/env/tuning_combat.go"
  - "data/darklaunch/combat.noPotionHomePct.json"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
knob:
  - "combat.noPotionHomePct"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Barbarian R1 seeds 6713/6714, 8 of 16 deaths flat low-life walks (6 with no potion); gold 5-150, 6713 spent 102650 on 1091 scrolls. Done when: both knobs exist at default 0. flip_plan: bundle barb-baregold on doofer, 2h, then graduate or retire.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 town.classSupply Barbarian row + potionsFirstGold field (default off)
- [x] #2 combat.noPotionHomePct knob, default 0, darklaunch row, knobs.md, config_hash
- [x] #3 rig tests: two builds, knob 0 unchanged, knob on changes
<!-- AC:END -->

## Verify notes

Verify note 2026-12-25 (logreadB): left as is; dark knob pair (combat.noPotionHomePct, potionsFirstGold) still has to run on a Barbarian pair.
