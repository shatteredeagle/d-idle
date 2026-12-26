---
id: TASK-75880
title: 'onehand2h: a 1or2handed weapon counts as a one-hander for the pair kit (knob items.oneHand2h, dark)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T06:40:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69402000
card: "onehand2h"
no_milestone: "decomp verify q4 finding 2026-12-26, coordinator"
branch: agent/onehand2h
lane: next
ship: dark
verified: U
owns:
  - "internal/gear/tables.go"
  - "internal/gear/gear.go"
  - "internal/gear/onehand2h.go"
  - "internal/gear/onehand2h.json"
  - "internal/gear/onehand2h_test.go"
  - "internal/env/tuning_items.go"
  - "internal/env/tuning_items_test.go"
  - "data/darklaunch/items.oneHand2h.json"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
knob:
  - "items.oneHand2h"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp verify q4 B2: gear.go skips every TwoHanded base, so the 18 weapons.txt 1or2handed rows are never kit candidates for a Barbarian pair kit. Done when: the knob (default 0) lets them in; the bot wiring is a bot-lane card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 knob items.oneHand2h default 0: SecondWeapon and NeedsPair behave exactly as today
- [ ] #2 knob 1: a Barbarian Double Swing pair accepts a 1or2handed base as one-hander (class rule from data)
- [ ] #3 two-build rig test (Barbarian, Paladin control) green; darklaunch row, knobs.md, config_hash re-pinned
<!-- AC:END -->
