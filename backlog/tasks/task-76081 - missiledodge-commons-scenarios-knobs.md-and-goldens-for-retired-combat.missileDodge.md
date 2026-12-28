---
id: TASK-76081
title: 'missiledodge-commons: scenarios, knobs.md and goldens for retired combat.missileDodge'
status: Proposed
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
owns:
  - "tools/provingground/scenarios/evidence.json"
  - "tools/provingground/scenarios/readycombat.json"
  - "docs/knobs.md"
  - "tools/provingground/golden/"
  - "data/darklaunch/combat.missileDodge.json"
exclusive: []
contracts: []
knob:
  - "combat.missileDodge"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Commons slice of TASK-76076. After the hero card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 scenarios no longer set combat.missileDodge, docs/knobs.md and goldens regenerated, config_hash re-pinned if it moves
<!-- AC:END -->
