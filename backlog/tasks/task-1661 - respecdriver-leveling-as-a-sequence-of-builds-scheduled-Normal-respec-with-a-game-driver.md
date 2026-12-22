---
id: TASK-1661
title: 'respecdriver: leveling as a sequence of builds, scheduled Normal respec with a game driver'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T20:02:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-6
dependencies: []
priority: low
ordinal: 746000
card: "respecdriver"
branch: agent/respecdriver
lane: now
lane_note: "owner decision 2026-12-04: plans may depend on the free Akara respec; verb with a refund scope, live adapter, ships dark"
evidence: docs/research/skill-usage-review-2026-12-04.md
verified: V live for the verb replies and the dialog path as far as the probe doc says; the rest S (offline tests)
controls: "free: no measured gate; setup writes on a throwaway lab hero (CHEATED), ledgered, mechanics only"
ship: dark
knob: respec.driver
result: "Built and tested offline, ships DARK (knob respec.driver, default 0, row data/darklaunch/respec.driver.json). Fork verb `debug respec [skills|stats|both]` (private branch didle/respec-verb, commits 5a7f1fdf5 and 07a5adcc5 on the private remote): the game's Akara reset without the walk, consumes the token for any scope, scope split is NOT game behaviour. Bot: refund key in plan data (both default, validated), verb client with ledger (internal/d2dctl/respec.go), live Akara adapter for the d2d backend (cmd/d2bot/respecd2d.go: the real dialog by `menu choose`, verb for lab, split and typed fallback), typed refusals (no token, wrong difficulty, not in town, split without verb). Verified live on the lab d2d with CHEATED throwaway heroes: Akara dialog respec on a Sorceress (confirm line is `ok`, 9 skill points and 30 stat points back, word 41 0x2002 to 0x2001) and `debug respec stats` on a Paladin (skills kept, 15 stat points back, token used, second call refused), docs/probes/respec-verb-2026-12-04.md. NOT verified live: the full chore on a locked hero, Den claimed naturally, Nightmare or Hell tokens, inactive gear and hotkeys after the reset, game.exe. Build-specific: refund and the respec step live in each build file (data); only the Sorceress fire to Blizzard row is enabled, Paladin has no row (offline tests use synthetic tables for both classes). AC 3 (class tables as a sequence) not done."
owns:
  - "docs/research/respec-driver-2026-12.md"
  - "docs/respec-driver.md"
  - "docs/probes/respec-verb-2026-12-04.md"
  - "docs/probes/test-characters.md"
  - "internal/leveler/build.go"
  - "internal/leveler/respec.go"
  - "internal/leveler/respec_test.go"
  - "internal/bot/respec.go"
  - "internal/bot/respec_test.go"
  - "internal/bot/respecdriver_test.go"
  - "internal/d2dctl/respec.go"
  - "internal/d2dctl/respec_test.go"
  - "internal/d2dctl/testdata/respec_stats_reply.txt"
  - "internal/env/tuning_respec.go"
  - "cmd/d2bot/respecd2d.go"
  - "cmd/d2bot/respecd2d_test.go"
  - "cmd/d2bot/respeclive_test.go"
  - "cmd/d2bot/respecwire.go"
  - "cmd/d2bot/d2dbackend.go"
  - "data/darklaunch/respec.driver.json"
  - "docs/knobs.md"
exclusive: []
contracts: []
remaining: "AC 3 (class tables as a sequence early build, respec, main build); the verb and driver are merged dark, the sequence tables are not. (hygsweep 2026-12-22: no unmerged agent branch and not in the merge queue (hygiene in_progress_idle); set In Progress when work restarts.)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review gap 2 and pattern 6a in docs/research/skill-usage-review-2026-12-04.md. Every bot and guide (SoloPlay, Koolo, Maxroll) respecs once in Normal; today every default is respec-free by design. A yes also reopens the Paladin Holy Fire start. Largest lever for Paladin, Necromancer Corpse Explosion and Bone plans and Blizzard.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Owner decision on respec in the leveling plan (review section 7 point 1): may a default depend on the Akara Normal respec (one per difficulty, at 19 to 26)
- [x] #2 If yes: design of the game driver for internal/leveler/respec.go (data and planner exist, no driver; one-shot, a wrong click wastes it), shipped dark
- [ ] #3 Class tables as a sequence (early build, respec, main build) instead of one table to clvl 30
<!-- AC:END -->
