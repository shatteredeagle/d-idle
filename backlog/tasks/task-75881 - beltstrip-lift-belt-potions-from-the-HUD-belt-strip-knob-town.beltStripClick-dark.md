---
id: TASK-75881
title: >-
  beltstrip: lift belt potions from the HUD belt strip (knob
  town.beltStripClick, dark)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T06:40:00Z'
updated_date: '2026-12-26T21:34:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69402000
card: "beltstrip"
no_milestone: "decomp verify q1 finding 2026-12-26, coordinator"
branch: agent/beltstrip
lane: next
ship: dark
verified: U
owns:
  - "internal/town/beltrepair.go"
  - "internal/town/beltstrip_test.go"
  - "internal/town/panel/beltstrip.go"
  - "internal/town/panel/panel_test.go"
  - "internal/town/sim/sim.go"
  - "internal/town/sim/input.go"
  - "internal/env/tuning_town.go"
  - "data/darklaunch/town.beltStripClick.json"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
knob:
  - "town.beltStripClick"
result: 'merged, not verified live; knob town.beltStripClick default 0 (dark). panel.BeltStrip/BeltBox compute the HUD strip and box click points (V read game.exe 0x498dc0 strip, belts.txt boxes D; y bottom-anchored shift U off 640x480/800x600). beltToPack clicks the strip box when the knob is on; upper-row boxes (popup) and a belt without a belts.txt row keep the paper-doll rectangle click and the lift guard. Live check for lane-lab: drill with the knob on, belt potion moved to the pack without lifting the worn belt (U whether d2d matches; the q1 note says it does). No bot wiring needed (town-internal).'
evidence: 'go test on the worker host -p 1 ./internal/town ./internal/town/panel (TestBeltStripClick lbl 8-box and uhc 16-box x knob 0/1, TestBeltBox); go vet; leakcheck'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knob town.beltStripClick (default 0) and panel.BeltBox/BeltStrip; knob 0 clicks the same point as today
- [x] #2 Rig tests: knob 0 slot click, knob 1 strip click for a 8-box and a 16-box belt; panel.BeltBox refuses an upper-row box (unit test), beltBoxPoint then keeps the old path
- [x] #3 Gates, preflight, result
<!-- AC:END -->
