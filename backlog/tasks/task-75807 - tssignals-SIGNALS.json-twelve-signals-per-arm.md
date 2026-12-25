---
id: TASK-75807
title: 'tssignals: SIGNALS.json, twelve signals per arm'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T20:30:00Z'
updated_date: '2026-12-25T23:13:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69384000
card: "tssignals"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tssignals
lane: next
ship: on
result: merged, not verified live. rowmetrics.py --panel --json adds `signals` ({min600, end}) per arm, --write-signals writes SIGNALS.min600.json and SIGNALS.json beside out/, --night-table prints rows = signals, columns = cells with the class control first. Offline only; no game.
evidence: python3 -I tools/provingground/rowmetrics_test.py (19 tests, incl. fixture signals/fixture/ARMT and a grep match on the stored finished arm SXPR6395 of night 2026-12-24-AF) and tools/provingground/rowmetrics_test.sh; live-check not done (none needed for a log reader)
verified: U
owns:
  - "tools/provingground/rowmetrics.py"
  - "tools/provingground/rowmetrics_test.py"
  - "tools/provingground/signals/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 1 (section 2, 3.1). Extend rowmetrics.py --panel --json so every arm writes SIGNALS.json at the minute-600 read and at the end: the twelve signals of section 2 as fixed keys plus pin, cell, seed; one night table (rows = signals, columns = cells, class control beside each treatment). Field names agree with what stopread.sh expects in results.json (life_lost_per_kill, potions_bought_per_vh, boss_decisions, paused, stalled) or stopread.sh is changed by a follow-up card. Context: TASK-75806 (testscope plan, Done).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SIGNALS.json carries identity (pin, engine, row, seed, cell, knobs, config_hash, table, label, writes after start), pace, deaths (count, per 1000 min, flat-low-life with no potion), refusals per virtual hour by reason, supply, stalls, bow and ammo (null when the minute line lacks it), time to kill, build executed, boss attempts, hit source (death line only), engine health
- [x] #2 Fixed keys: the file is written at the minute-600 read and at the end, with pin, cell and seed
- [x] #3 Test on the stored arms of nights 12-23 and 12-24 (rowmetrics_test.py plus a fixture): panel numbers match a hand grep of one arm (cards panel2 TASK-75247, econstall TASK-75450)
- [x] #4 A night table (rows = signals, columns = cells, control beside treatment) is printed from several SIGNALS.json
- [x] #5 python3 -I tools/provingground/rowmetrics_test.py and tools/provingground/rowmetrics_test.sh pass
<!-- AC:END -->
