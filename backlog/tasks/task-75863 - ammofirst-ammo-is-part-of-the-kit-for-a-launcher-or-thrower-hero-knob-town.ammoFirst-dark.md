---
id: TASK-75863
title: 'ammofirst: ammo is part of the kit for a launcher or thrower hero (knob town.ammoFirst, dark)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T02:19:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69398000
card: "ammofirst"
no_milestone: "coordinator ask 2026-12-25 after Amazon arm SXA26685"
branch: agent/ammofirst
lane: next
ship: dark
verified: U
owns:
  - "internal/town/ammo.go"
  - "internal/town/ammofirst.go"
  - "internal/town/ammofirst_test.go"
  - "internal/town/chores.go"
  - "internal/town/supplypolicy.go"
  - "internal/town/supplypolicy.json"
  - "internal/resource/poverty.go"
  - "internal/resource/types.go"
  - "internal/resource/ammofirst_test.go"
  - "internal/env/tuning_town.go"
  - "data/darklaunch/town.ammoFirst.json"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
knob:
  - "town.ammoFirst"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Knob town.ammoFirst (default 0) and class row ammoFirstQty; knob 0 identical to today
- [ ] #2 Poverty kit and BuyKit put ammo first when the hero is a launcher/thrower under the reserve; ammo 0 poverty sells any loot
- [ ] #3 Rig tests with Amazon bow, Amazon javelin and Sorceress control
- [ ] #4 Gates, preflight, result and wiring notes
<!-- AC:END -->
