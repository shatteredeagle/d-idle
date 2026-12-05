---
id: TASK-1901
title: 'packbuffer: a pack buffer of potions separate from the belt (SoloLeveling idea)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 760000
card: "packbuffer"
no_milestone: "follows sololeveling research"
branch: agent/packbuffer
lane: later
verified: U
result: ""
owns:
  - "internal/resource/packbuffer.go"
  - "internal/resource/packbuffer_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-05 22:02'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling carries spare potions in the pack outside the belt (Sorceress 10 mana from clvl 1, Paladin 2 hp and 6 mp from clvl 6; docs/research/sololeveling-deep-read-2026-12-05.md section 4 idea 1). The Sorceress here hits `route guard: blocked monastery (0 mana potions)` because the belt is the only store (TASK-1792). Done when: a per class pack buffer count by clvl is data, the kit planner buys belt first and buffer second, and the route guard still counts belt potions only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 kit planner returns a pack buffer count per class and clvl from data, no class literal in Go
- [ ] #2 offline test with two classes (Sorceress 10 mana, Paladin 6): 400 gold buys belt first, buffer second
- [ ] #3 route guard keeps counting belt potions only (test)
<!-- AC:END -->
