---
id: TASK-75808
title: 'tsasserts: assert table and evaluator with pin guards'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T20:31:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies:
  - TASK-75807
priority: medium
ordinal: 69385000
card: "tsasserts"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tsasserts
lane: next
ship: on
evidence: evaluator over stored arms prints PASS, FAIL or NOT-EXERCISED per card with count, first minute, arm, pin, seed, label, writes after start
verified: U
owns:
  - "tools/provingground/asserts/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 2 (section 3.2, 6). A data file with one line per Verify card (card id, merge commit, class filter, knob that must be on, and one assert: count(pattern) >= n, count(pattern) == 0, metric op value, metric not worse than control by more than band) and an evaluator over finished arms. Data rows are supplied by the hero and bot lanes (lane-ops class 2 patterns and section 7.3 rows 7 to 14: manatriplog, obsdps, palrepl, firesorcrows, econstall, panel2, bossrunmetric, ticklogfix, necroslstart, slsorcdefault); this card ships the evaluator, the guards and those first rows with the patterns the plan already names. Context: TASK-75806.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Evaluator writes per card PASS, FAIL or NOT-EXERCISED with the count, first virtual minute, arm id, pin, seed, label and writes after start (the Verify closing sentence)
- [ ] #2 Guard: the card's merge commit must be an ancestor of the arm's pin, else NOT-EXERCISED, never PASS (test with an arm whose pin lacks the commit)
- [ ] #3 Guard: the knob must read on in effcfg.json, else NOT-EXERCISED (test)
- [ ] #4 A == 0 assert needs a companion count(trigger) >= 1, else NOT-EXERCISED (test)
- [ ] #5 Outcome metrics of a bundle arm print 'bundle, not attributed'; an outcome card is never closed from group C; wall-time asserts are refused (virtual time only)
- [ ] #6 Evaluator runs on RED arms as well as GREEN (survivorship rule); the table prints arms started, judged, VOID and cut
- [ ] #7 First rows: the lane-ops class 2 patterns and section 7.3 rows 7 to 14; evaluator test passes on stored nights 12-23 and 12-24
<!-- AC:END -->
