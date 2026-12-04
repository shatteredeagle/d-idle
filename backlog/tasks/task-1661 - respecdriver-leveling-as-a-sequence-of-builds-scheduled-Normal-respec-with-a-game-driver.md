---
id: TASK-1661
title: 'respecdriver: leveling as a sequence of builds, scheduled Normal respec with a game driver'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-04T20:02:00Z'
labels:
  - bot
  - feature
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
result: "see the end of this file"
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
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review gap 2 and pattern 6a in docs/research/skill-usage-review-2026-12-04.md. Every bot and guide (SoloPlay, Koolo, Maxroll) respecs once in Normal; today every default is respec-free by design. A yes also reopens the Paladin Holy Fire start. Largest lever for Paladin, Necromancer Corpse Explosion and Bone plans and Blizzard.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Owner decision on respec in the leveling plan (review section 7 point 1): may a default depend on the Akara Normal respec (one per difficulty, at 19 to 26)
- [ ] #2 If yes: design of the game driver for internal/leveler/respec.go (data and planner exist, no driver; one-shot, a wrong click wastes it), shipped dark
- [ ] #3 Class tables as a sequence (early build, respec, main build) instead of one table to clvl 30
<!-- AC:END -->
