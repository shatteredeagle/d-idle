---
id: TASK-75733
title: >-
  slresupply: why the town resupplying state never completes with a near-empty
  purse in Lut Gholein (read-only research)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T10:40:00Z'
updated_date: '2026-12-24T10:55:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: high
ordinal: 69358000
card: "slresupply"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slresupply
lane: parked
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: owner reads the doc and decides the fix (skip/degrade resupply when gold is short)); closed by board-drift-1229d after a git check of the merge. Earlier result: research doc written (docs/research/sl-resupply-stall-2026-12-24.md): the stall is the Act 2 healer and shop NPC not found (no unit, no preset), not gold; low-life town hold then trips the 240 s failsafe; six ranked NEEDS OWNER changes; read-only, from arm logs, not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
evidence: "merge 8c4128d587 on origin/main changed files under the card owns (git diff --name-only 8c4128d587^1 8c4128d587); drift.py code D before; board-drift-1229d"
live_check: "owner reads the doc and decides the fix (skip/degrade resupply when gold is short)"
started: 2026-12-24
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "docs/research/sl-resupply-stall-2026-12-24.md"
exclusive: []
contracts: []
lane_note: "owner decision 2026-12-28 (drift triage Q14): fix NPC lookup in Lut Gholein only (the Act 2 healer/shop NPC not found); no other ranked change; card stays open for that fix"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence (lane-lab 05:46): Druid R1 6724 and Assassin R1 6721 reached Act 2 (Lut Gholein, area 40) and were then parked by their own failsafe: 'Failsafe: no progress in state resupplying for 240s (bot: no progress). Esc, town, re-entry and restart did not help; paused itself, retrying in 1h0m0s.' Druid: clvl 15, gold 126, potions 0, tp 0, kills frozen 4119 minute lines, 16 restarts. Assassin: clvl 13, gold 70, potions 0, tp 0, 9 restarts. Earlier: Amazon R1 6716 same family (gold 13, potions 0, 344 restarts, planner 'mana_starved via=act1:too_hard'). Related cards: TASK-75545 bosskitbudget (Proposed), TASK-75547 potiontier. Read internal/town (chores, resupply, shop, trip), internal/bot failsafe code, the SoloLeveling Town.js and what it does with no gold (see docs/research/sololeveling-alignment-audit-2026-12-23.md). Arm logs may be under ~/.cache/andyrecert/night-2026-12-23-*/ (SXD26724, SXX26721, SXA26716), specific paths only, read-only. No code changes. Done when: doc with V/S/U tags and a recommendation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc answers: what the resupplying state needs to finish (gold, items, steps; file:line), why it never completes at 70-126 gold with 0 potions and 0 tp, what SoloLeveling does with no gold in town, and a ranked change list tagged NEEDS OWNER
- [ ] #2 Live check: owner reads the doc and decides the fix (skip/degrade resupply when gold is short) (live check)
<!-- AC:END -->
