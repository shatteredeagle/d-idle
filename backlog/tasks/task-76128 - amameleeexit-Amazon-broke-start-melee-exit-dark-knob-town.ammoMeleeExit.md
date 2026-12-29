---
id: TASK-76128
title: 'amameleeexit: Amazon broke-start melee exit (dark knob town.ammoMeleeExit)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-29T05:00:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-15
dependencies: []
priority: high
ordinal: 69507000
card: "amameleeexit"
serves: "player:Amazon recovers from a broke start instead of stalling"
branch: agent/amameleeexit
lane: next
ship: dark
verified: U
result: "merged, not verified live: dark knob town.ammoMeleeExit (default 0) takes the launcher off when the quiver is empty and gold is under the arrow price; offline tests only; flip_plan bundle ammo-melee-exit on doofer, 2h window"
evidence: "go test -p 1 ./internal/town ./internal/env ./internal/gear; go test ./tools/knobdump; python3 -I tools/darklaunch/check.py; config_hash abf83a76d223 pinned in release/gates.json; lab arms not run"
owns:
  - "internal/town/ammo.go"
  - "internal/town/ammo_test.go"
  - "internal/town/chores.go"
  - "internal/town/supplypolicy.go"
  - "internal/town/supplypolicy.json"
  - "internal/gear"
  - "internal/env/tuning_town.go"
  - "docs/knobs.md"
  - "data/darklaunch/town.ammoMeleeExit.json"
  - "release/gates.json"
  - "docs/probes/amameleeexit-2026-12-29.md"
exclusive: []
contracts: []
knob:
  - "town.ammoMeleeExit"
updated_date: '2026-12-29 16:50'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Amazon arms 129444, 129447, 129437, 129438 stood at 0 arrows and 19 to 27 gold for 700+ vmin: the bow in hand logs "launcher without quiver" and kills nothing, so no gold arrives for the 81 gold arrows. Done when: with town.ammoMeleeExit on, a broke bow-path Amazon takes the bow off in town, fights bare-handed and wears bow and arrows again once the gold is there; off = unchanged. Evidence note: docs/probes/amameleeexit-2026-12-29.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Dark knob town.ammoMeleeExit (default 0) with darklaunch row; off = byte-identical behaviour
- [x] #2 Broke-start rule: hero fights melee instead of 'launcher without quiver' and re-equips when gold >= arrow price; two-build test
- [x] #3 Doc names pin/hash and the lab arms
<!-- AC:END -->
