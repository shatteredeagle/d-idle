---
id: TASK-75793
title: >-
  buffbylevel: armor and aura buff groups pick by skill level, not list order
  (TASK-2121 AC2)
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-25T16:51:00Z'
updated_date: '2026-12-25T20:41:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69381000
card: "buffbylevel"
no_milestone: "TASK-2121 AC2 split out, coordinator asked lane-hero to take offline-ready cards 2026-12-25"
branch: agent/buffbylevel
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (next lab arm group or worker card) shows the line in its log"
ship: dark
evidence: "go test -p 1 ./internal/combat ./internal/env, tools/knobdump, tools/darklaunch/check.py clean; no live evidence, arena pair before enabling"
verify: live
verified: U
result: "merged, not verified live, knob combat.buffByLevel default 0 (dark): profile data buffLevels rows (skill, minLevel, source) skip a buff group member under its level; no shipped profile has rows yet; two-class tests Sorceress and Necromancer"
live_check: "none, by design: no shipped buff group has two members, so there is no arm; dark infrastructure until a build buys two armors"
started: 2026-12-25
owns:
  - "internal/combat/upkeep.go"
  - "internal/combat/upkeep_test.go"
  - "internal/combat/skillrows.go"
  - "internal/combat/skillrows_test.go"
  - "internal/combat/buffbylevel_test.go"
  - "internal/combat/buffbylevel.go"
  - "internal/combat/fighter.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/env/tuning_combat.go"
  - "data/darklaunch/combat.buffByLevel.json"
  - "release/gates.json"
  - "docs/knobs.md"
exclusive: []
contracts: []
knob:
  - "combat.buffByLevel"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
TASK-2121 AC2. Changes which buff is cast, so it ships dark: knob combat.buffByLevel (default 0, [dark-launch] in the description) plus data/darklaunch/combat.buffByLevel.json (AC5). CFG: queue alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A buff group (armor, aura) can pick the member by skill level as profile data; default order unchanged with the knob off
- [x] #2 Two-class test (e.g. Sorceress armors and a Paladin or Necromancer group)
- [x] #3 Live check: closed as no live arm, by design (every shipped group has one member; coordinator 2026-12-25, option a)
<!-- AC:END -->
