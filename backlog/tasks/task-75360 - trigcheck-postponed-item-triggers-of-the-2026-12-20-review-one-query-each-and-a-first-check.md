---
id: TASK-75360
title: 'trigcheck: postponed-item triggers of the 2026-12-20 review, one query each and a first check'
status: "Done"
assignee:
  - credit-runner
created_date: '2026-12-22T13:59:00Z'
labels:
  - docs
  - probe
  - lane-ops
dependencies: []
priority: medium
ordinal: 69219000
card: "trigcheck"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: "agent/board-1223c"
lane: next
verified: "offline"
controls: "free: docs-only read of git and card files, no measured run"
owns:
  - "docs/probes/postponed-triggers-2026-12-22.md"
exclusive: []
contracts: []
result: "docs/probes/postponed-triggers-2026-12-22.md: 9 rows, none fired (arm-based rows 1,3,4 have no data on the new tip, no counting script for 1 and 4); crowdTripBreakMin removal date 2027-01-03 by git merge date (brief says 01-05). Offline, not verified live."
evidence: "git log ef7de74410; grep ^status of cards 1598-1600, 75352, 75353; find in the lab data dir newer than 2026-12-21 for bot.log (empty)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 4.2 and TASK-75278 box 14: IMPLEMENTATION.md does not exist, so the trigger list has no home and no weekly check. This card is the home and the first check (read-only).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One table row per POSTPONED item of R3-final.md 4.2 (9 rows): the trigger text, the exact command or file that measures it today, its current value, and whether it fired
- [x] #2 Each row with a fired trigger names the card to file; the doc says who re-runs it and when (the weekly hygiene tick)
- [x] #3 No row is answered from memory: each value cites the command run
- [x] #4 The table also carries the removal date of the one knob the freeze exempted (`bot.crowdTripBreakMin`, merged 2026-12-20 (git ef7de74410), so 2027-01-03; decision card at the 2026-12-28 tick): by that date it is a constant or the card is reverted
<!-- AC:END -->
