---
id: TASK-76368
title: 'dtown-bossstart: one boss-start verdict, refusal as a value (Andariel)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:56:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-76367
  - TASK-76362
  - TASK-76341
priority: medium
ordinal: 69595000
card: "dtown-bossstart"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtown-bossstart
lane: later
verify_by:
  - "oracle:p-replay"
  - "live-arm"
verified: U
owns:
  - "internal/bot/questboard.go"
  - "internal/boss/"
  - "internal/plandata/actgates.json"
  - "internal/plandata/runs.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Rank 1 (largest waste: about 1,550 game minutes, 27% in quest travel and return; 59 Andariel runs, 0 kills; 1,148 gate area skips), execution step 2d (review 4.2): one (quest, facts) -> start | not now (typed reason) reading one row in plandata/actgates.json; travel stops writing bans for guard refusals. Delete by merge the Andariel level number in 12 places (runs.json, boss_levels.go, env.DefaultAndarielMinLevel*, script MinLevel, BossGate floor, admission road row, legacyFloor) and knobs boss.andarielMinLevel, boss.andarielMinLevelMerc, quests.andarielGateLevel; potion floors 9 to 2; gateOverWall or the margin wall (owner choice, one of them). Merge the two level-slice tails, park/release/resume/retry into resume.json (removes quests.parkReleaseMin, parkReleaseRetries). One owner function per decision: the owner function and the deletion of the old path merge together (no switch, no shadow, no new layer); a revert is the rollback. arch-ok required (dtarchtags). Stop conditions: deaths per 100 game minutes more than 25% above the baseline group after a step: revert it and re-read its replay differences. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Andariel level places 12 to 1, refusing layers 6 to 1, potion floors 9 to 2, gate ban writes 1,148 per arm to 0
- [ ] #2 Start-gate golden over the grid class x level 1..30 x potions 0..6 x portals 0..2 x merc alive/dead: the single function equals the conjunction of today's layers except listed differences (P-diff)
- [ ] #3 Behaviour exit against dtbaseline: act-gate flips per arm 279 to at most 20, Andariel chunk parks 15 to at most 4, gate skips 0; Andariel kills recorded, not a criterion; the hero may still arrive too weak (falsifier 5 of the review)
<!-- AC:END -->
