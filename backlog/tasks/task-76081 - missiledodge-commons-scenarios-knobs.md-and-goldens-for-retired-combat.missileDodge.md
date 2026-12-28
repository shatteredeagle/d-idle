---
id: TASK-76081
title: 'missiledodge-commons: scenarios, knobs.md and goldens for retired combat.missileDodge'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T17:57:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
lane_note: "ships after missiledodge-hero (76080); order is by queueing, not by card dependency"
priority: low
ordinal: 69483000
card: "missiledodgecommons"
serves: "bot-pilot"
no_milestone: "coordinator housekeeping batch"
branch: agent/missiledodge-commons
lane: next
ship: on
evidence: go test ./internal/env; no combat.missileDodge key in tuning
verified: U
result: merged, not verified live. Removed evid.missile-dodge and the five rc.missile.* scenarios (their point was the deleted sidestep; keeping them with the knob key would assert a rule that no longer exists), their tiers.json rows and 12 setup-played golden rows, the knobs.md row and two prose mentions, and the combat.missileDodge serves rows of the two K2 heroes. darklaunch row already retired (76079). config_hash did not move.
owns:
  - "tools/provingground/scenarios/evidence.json"
  - "tools/provingground/scenarios/readycombat.json"
  - "docs/knobs.md"
  - "tools/provingground/golden/"
  - "data/darklaunch/combat.missileDodge.json"
  - "tools/provingground/scenarios/tiers.json"
  - "data/heroes/k2-act2-sorc.json"
  - "data/heroes/k2l-act2-sorc-labplayed.json"
  - "internal/combat/dodge.go"
  - "internal/combat/fight.go"
  - "internal/combat/dodge_test.go"
  - "internal/combat/evidence_test.go"
  - "internal/combat/castfirst.go"
  - "release/gates.json"
  - "internal/env/retired_combat_missileDodge.go"
  - "internal/env/tuning_combat.go"
  - "backlog/tasks/task-76079 - missiledodge-core-register-retired-key-combat.missileDodge.md"
  - "backlog/tasks/task-76080 - missiledodge-hero-delete-combat.missileDodge-knob-and-sidestep-code.md"
exclusive: []
contracts: []
knob:
  - "combat.missileDodge"
updated_date: '2026-12-28 19:01'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Commons slice of TASK-76076. After the hero card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenarios no longer set combat.missileDodge, docs/knobs.md and goldens regenerated, config_hash re-pinned if it moves
<!-- AC:END -->
