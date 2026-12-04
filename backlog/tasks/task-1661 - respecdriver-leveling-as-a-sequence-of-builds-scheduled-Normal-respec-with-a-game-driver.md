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
milestone: m-6
dependencies: []
priority: low
ordinal: 746000
card: "respecdriver"
branch: agent/skillcards
lane: waiting-owner
lane_note: "owner decision needed, recorded as a question in the card"
evidence: docs/research/skill-usage-review-2026-12-04.md
verified: U
owns:
  - "docs/research/respec-driver-2026-12.md"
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
