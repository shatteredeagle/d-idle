---
id: TASK-76076
title: 'missiledodgeretire: retire combat.missileDodge, behaviour = default off'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T17:30:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: low
ordinal: 69478000
card: "missiledodgeretire"
serves: "bot-pilot"
no_milestone: "coordinator housekeeping batch"
branch: agent/missiledodge-retire
lane: next
ship: on
evidence: go vet + go test -p 1 ./internal/combat ./internal/env; grep combat.missileDodge finds only the retired key, the retired darklaunch row and test fixtures
result: "merged, not verified live. The code, retired key, scenarios and goldens were already removed by 76080, 76079 and 76081 (behaviour = default 0); this card removed the last three stale combat.missileDodge mentions in docs/knobs.md. Knob count before 0 (row already gone), after 0; config_hash did not move."
verified: offline
owns:
  - "internal/combat/dodge.go"
  - "internal/combat/fight.go"
  - "internal/combat/dodge_test.go"
  - "internal/combat/evidence_test.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
knob:
  - "combat.missileDodge"
updated_date: '2027-01-02 15:42'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-28: retire combat.missileDodge (row already status retired). Not done as one branch because the files span the hero lane (internal/combat, tuning_combat.go), core (retired file) and commons (scenarios, knobs.md, goldens). Pattern: card gradwave-combat, commit a8ff35deeb. Done when merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob and sidestep code deleted, behaviour equals today's default 0
- [x] #2 internal/env/retired_combat_missileDodge.go registers the key (core file, owns widened by the lead)
- [x] #3 scenarios evidence.json and readycombat.json, docs/knobs.md and goldens (commons) updated; config_hash re-pinned if it moves
<!-- AC:END -->
