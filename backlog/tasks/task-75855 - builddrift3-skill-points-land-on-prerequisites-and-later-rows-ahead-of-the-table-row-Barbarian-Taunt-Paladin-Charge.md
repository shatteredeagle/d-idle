---
id: TASK-75855
title: 'builddrift3: skill points land on prerequisites and later rows ahead of the table row (Barbarian Taunt, Paladin Charge)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T00:25:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-8330
priority: high
ordinal: 69396000
card: "builddrift3"
no_milestone: "follows builddrift 8330 (Verify, still firing in Earned arms)"
branch: agent/builddrift3
lane: next
verify: live
verified: offline
result: "partial, merged not verified live: Barbarian drift was the invariant counting a legal prerequisite buy (Howl for Taunt before the Radament point); drift walk now inserts prerequisites as PlanWhy buys them. Paladin (Charge held by the points desk, Zeal bought) is in internal/points/autoalloc.go, outside owns: patch in the report."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an Earned Barbarian and Paladin arm on a pin with the fix: zero 'invariant build-drift' lines with 100+ minute lines"
started: 2026-12-25
owns:
  - "internal/leveler/plan.go"
  - "internal/leveler/autoalloc.go"
  - "internal/leveler/drift.go"
  - "internal/leveler/leveler.go"
  - "internal/leveler/builddrift_test.go"
  - "internal/plandata/build-sololeveling_barbarian_start.json"
  - "internal/plandata/build-sololeveling_paladin_start.json"
  - "internal/bot/invariants.go"
  - "internal/bot/invariants_test.go"
exclusive: []
contracts: []
evidence: go test -count=1 -p 1 ./internal/leveler ./internal/plandata; TestPrerequisiteBoughtBeforeItsQuestPointIsNotDrift fails on HEAD~1 with the exact Barbarian texts
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-25 (assert evaluator tsasserts, stored nights 12-23/12-24, 16 arms FAIL builddrift 8330). Samples: ask the coordinator for the builddrift samples file (arm logs sit in the stored Earned nights 12-23 and 12-24, row out dir, *.bot.log.zst on the worker host; use zstd -dc | grep 'invariant build-drift'). Not Paladin only: Barbarian 6712, 6270-6273 (nights 12-23-AB, 12-23-R) and Paladin 6210. Details: 'table sololeveling_barbarian_start: skills off the first 16 table points: Howl 1 (table 0), Taunt 0 (table 1); next table point clvl 17 Mace Mastery'; later 'Mace Mastery 3 (table 4)', 'Battle Cry 0 (table 1), Howl 1 (table 0)'; Paladin 'Charge 0 (table 1), Zeal 2 (table 1); next table point clvl 14 Zeal'. Pattern: points land on Howl (a prerequisite of Taunt, not in the table), Mace Mastery and Zeal ahead of Taunt, Battle Cry and Charge. Hypotheses (U): the planner buys the prerequisite out of the row's point so the row skill slips and a later row is taken; or a table row is refused by the game (required level) and the hold rule fails for a prerequisite chain; or the invariant flags a legal prerequisite purchase. Sorceress arms: 0 lines. Class-agnostic fix, build data in the plandata tables. CFG: none expected; a knob default change goes alone. Card 8330 stays Verify until an Earned arm shows zero lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A rig test reproduces the exact detail texts for two builds (sololeveling_barbarian_start: Howl 1 (table 0), Taunt 0 (table 1) at clvl 16-17, then Mace Mastery 3 vs 4 and Battle Cry 0 vs 1; sololeveling_paladin_start: Charge 0 (table 1), Zeal 2 (table 1) at clvl 13-15) from the production plan path, and fails on current main
- [ ] #2 Root cause named (planner spends a table point on a prerequisite the table does not list, or on a later row, or the invariant counts a legal prerequisite buy as drift) and fixed at that layer; a point the next row cannot take yet is still held; item +skills never count
- [x] #3 go vet and go test -p 1 ./internal/leveler ./internal/bot (invariants) pass; TestEveryTableStaysOnItsRows still passes for all tables
- [ ] #4 Live check: an Earned Barbarian and Paladin arm on a pin with the fix: zero 'invariant build-drift' lines with 100+ minute lines (live check)
<!-- AC:END -->
