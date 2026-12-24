---
id: TASK-75432
title: 'belthp-rootcause: why a Necromancer reaches the Andariel door with 0 healing potions'
status: Verify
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
verified: offline
result: "root cause read from the 2863 bot log: 11 of 12 zero-potion boss decisions had gold under 50, a gold-starved retreat loop; fix card bossgold (75434) filed; not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a necro Andariel arm after the fix card shows zero boss decisions with potions 0 while gold >= one potion price"
controls: TODO
owns:
  - "docs/probes/belthp-rootcause-2026-12-22.md"
  - "backlog/tasks/task-75434 - bossgold-a-boss-run-does-not-start-or-restart-with-a-purse-below-one-potion-and-one-portal-scroll.md"
exclusive: []
contracts: []
evidence: "bot.log.zst of arm 2863 scripted read; docs/probes/belthp-rootcause-2026-12-22.md; merge e185826bdf of agent/beltrootcause on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Root cause read from the 2863 bot log; see docs/probes/belthp-rootcause-2026-12-22.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live check: a necro Andariel arm after the fix card shows zero boss decisions with potions 0 while gold >= one potion price (live check)
<!-- AC:END -->
