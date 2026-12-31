---
id: TASK-75808
title: 'tsasserts: assert table and evaluator with pin guards'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T20:31:00Z'
updated_date: '2026-12-26T03:38:00Z'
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
evidence: "python3 -I tools/provingground/asserts/evaluate_test.py: 14 tests OK (fixtures in a throwaway git repo: pass, pin lacks merge, knob off, == 0 without and with trigger, bundle, vs_control, RED/VOID/BLOCKED stats, wall refused, label and writes); evaluate.py over ~/.cache/andyrecert night-2026-12-24-AF arms SXN26709 and SXA6113 prints per card PASS, FAIL or NOT-EXERCISED with count, first minute, arm, pin, seed, label, writes after start; stored nights night-2026-12-23-* and night-2026-12-24-* (110 arms: judged 86 = GREEN 49 + RED 37, VOID 19 of which cut by request 17, BLOCKED 5; nice 19, one arm at a time, about 45 min) all evaluate: 862 arm PASS, 17 FAIL (builddrift on 16 arms, a real finding; one bossrunmetric metric row, since changed to a boss run count), the rest NOT-EXERCISED with a reason; ticklogfix on pre-fix arm SXAM6214 (night-2026-12-23-V) is NOT-EXERCISED (merge 0dd51dd5f7 not an ancestor of pin 51a3cd5d3e)"
result: "merged, not verified live: tools/provingground/asserts/evaluate.py with the 27-row table asserts.jsonl (plan 7.3 rows 7 to 14 and the plain-count lane-ops class 2 patterns); guards: pin ancestry, knob on, == 0 needs a trigger, bundle arms print bundle, not attributed, wall time refused; stored-night read in the evidence"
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
- [x] #1 Evaluator writes per card PASS, FAIL or NOT-EXERCISED with the count, first virtual minute, arm id, pin, seed, label and writes after start (the Verify closing sentence)
- [x] #2 Guard: the card's merge commit must be an ancestor of the arm's pin, else NOT-EXERCISED, never PASS (test with an arm whose pin lacks the commit)
- [x] #3 Guard: the knob must read on in effcfg.json, else NOT-EXERCISED (test)
- [x] #4 A == 0 assert needs a companion count(trigger) >= 1, else NOT-EXERCISED (test)
- [x] #5 Outcome metrics of a bundle arm print 'bundle, not attributed'; an outcome card is never closed from group C; wall-time asserts are refused (virtual time only)
- [x] #6 Evaluator runs on RED arms as well as GREEN (survivorship rule); the table prints arms started, judged, VOID and cut
- [x] #7 First rows: the lane-ops class 2 patterns and section 7.3 rows 7 to 14; evaluator test passes on stored nights 12-23 and 12-24
<!-- AC:END -->
