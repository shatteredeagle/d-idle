---
id: TASK-75432
title: 'belthp-rootcause: why a Necromancer reaches the Andariel door with 0 healing potions'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T19:46:00Z'
labels:
  - docs
  - probe
  - lane-bot
dependencies: []
priority: medium
ordinal: 69239000
card: "belthprootcause"
no_milestone: "probe on the necrogate follow-up"
branch: agent/beltrootcause
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a necro Andariel arm after the fix card shows zero boss decisions with potions 0 while gold >= one potion price"
controls: TODO
owns:
  - "docs/probes/belthp-rootcause-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Root cause read from the 2863 bot log; see docs/probes/belthp-rootcause-2026-12-22.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live check: a necro Andariel arm after the fix card shows zero boss decisions with potions 0 while gold >= one potion price (live check)
<!-- AC:END -->
