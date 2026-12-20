---
id: TASK-74998
title: >-
  beltroad: town.beltTrigger default 1, the SoloLeveling road kit (empty belt
  only)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T23:10:00Z'
updated_date: '2026-12-18T00:06:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68988000
card: "beltroad"
no_milestone: "owner priority 1 SL economy"
branch: agent/beltroad
lane: next
epic: epic-slecon
verified: U
result: 'merged, not verified live; 14 tests pin the pre-flip count gates and now run with BeltTrigger=0 by design (rig builders in internal/bot/fakes_test.go and internal/town/town_test.go; belttrigger tests set 1 explicitly for Sorceress and Paladin): town.beltTrigger default 1 (SL trip on an empty belt, clvl 3, gold above 500, tome; road kit counts off, same switch as the road counts); town.mercReserve left at 1 as card 74885 says reserve unchanged (healing potions still first); not build-specific (knob in internal/env/tuning_town.go, tests for both classes already in internal/town/belttrigger_test.go)'
evidence: 'go test -p 1 ./internal/env ./internal/town ./internal/task ./internal/admit ./internal/bot ./tools/knobdump on the worker host; tools/preflight-local.sh'
live_check: "earned night row, grep bot.log 'town trip' reasons; success: a trip only on an empty belt (reason '[0 healing potions]' style), no kit-count trips on the road (earned run F 6140 had 1 such line, too few to close)"
owns:
  - "internal/env/tuning_town.go"
  - "internal/env/belttrigger_test.go"
  - "data/darklaunch/town.beltTrigger.json"
  - "docs/knobs.md"
  - "internal/bot/sweep2_test.go"
  - "internal/bot/outcome_hold_test.go"
  - "internal/bot/kitplan_test.go"
  - "internal/bot/fakes_test.go"
  - "internal/town/town_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
owns widened, approved by the coordinator 2026-12-17 (three internal/bot tests pin the old count gates; each rig sets Town.BeltTrigger = 0).
owns widened, approved by the coordinator 2026-12-17 (shared rig builders newRig and newRigAt set Town.BeltTrigger = 0; 14 tests pin the pre-flip count gates and run with BeltTrigger=0 by design).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 town.beltTrigger defaults to 1 (road kit counts off, SL empty-belt trip); mercReserve unchanged per card 74885
<!-- AC:END -->
