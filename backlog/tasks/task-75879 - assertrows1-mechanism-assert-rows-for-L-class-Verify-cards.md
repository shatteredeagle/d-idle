---
id: TASK-75879
title: 'assertrows1: mechanism assert rows for L-class Verify cards'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T06:24:00Z'
updated_date: '2026-12-26T09:37:00Z'
labels:
  - docs
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69402000
card: "assertrows1"
no_milestone: "test scope"
branch: agent/assertrows1
lane: next
ship: on
evidence: "python3 -I tools/provingground/asserts/evaluate_test.py (16 tests OK); evaluate.py --card <new cards> over ~/.cache/andyrecert/night-2026-12-24-AF: 20 PASS, 2 NOT-EXERCISED, 0 FAIL"
verified: U
result: "merged-ready offline: 22 mechanism assert rows added to asserts.jsonl for L-class Verify cards (bosstriplog, bossgoldgate, leavefallog, leavefall, causefields-bot, causefields-hero, portalwire, causefields-portal, w-rogue, drinkevents, refuselog, portalstale, backfieldhero, backfieldbot, necroband, bossrun-elapsed-clock, bossrun-cancel-race, casterband, stallroot, stagefix, replanboard, andykit); over night-2026-12-24-AF (41 arms) 20 rows PASS on at least one Earned arm whose pin holds the merge, 2 are NOT-EXERCISED (portalwire, causefields-portal: no town entry with emitter fight in any arm); 0 FAIL, 0 errors; not a live run"
controls: "each == 0 row has a trigger and a unit test that its pattern matches a bad sample and not a good one (evaluate_test.py test_zero_rows_can_fail); a first pattern of bossrun-cancel-race failed 32 arms because it also matched the safety causes, narrowed to the trip-due cause"
owns:
  - "tools/provingground/asserts/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
184 Verify cards are bot logic (class L, docs/research/verify-proof-classes-2026-12-26.md); the evaluator can only close them when each has a mechanism assert row. Done when the rows with a clear bot.log signature are in the table and evaluate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Mechanism assert rows added to asserts.jsonl for L-class Verify cards with a clear log signature, each with merge commit, trigger for == 0 rows and knob where the card is one
- [x] #2 evaluate_test.py proves every == 0 row can fail
- [x] #3 The evaluator runs every new row over night-2026-12-24-AF without error
<!-- AC:END -->
