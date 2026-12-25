---
id: TASK-9610
title: 'navexec: one transition executor with a single obstacle handler (Act 1 table)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T19:00:00Z'
updated_date: '2026-12-07T19:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 734100
card: "navexec"
no_milestone: "owner-approved nav rebuild step T3 (nav-root-cause-2026-12-07), ordered by nav-ledger-2026-12-07"
branch: agent/navexec
lane: next
verified: U
ship: on
knob: "nav.executor"
owns:
  - "internal/nav/"
  - "internal/env/tuning_nav.go"
  - "internal/bot/goal.go"
  - "docs/nav-transitions.md"
evidence: "grep the canary log for 'nav: obstacle on the way to the gate', 'walking around through it', 'crossing ended on another level'; offline: NAV_CORPUS=<raw dir> go test -run TestCorpusCrossings ./internal/nav/ (old 88.5 %, executor 91.0 % of 4608 Act 1 crossings) | 2026-12-24 verifybatch1, tip 8c98abb7e5: not run: TestCorpusCrossings needs the navinfer raw corpus directory on a lab host (NAV_CORPUS), not available in this batch; stays Verify"
result: "Transition table (internal/nav/transitions/act1.json, 74 rows) and Cross executor behind nav.executor (default 1, 0 = old ExitTo for one release): one obstacle handler (first door/breakable on the freed plan), far-side rows fail fast, detour through a neighbour when the gate's part joins only through it (Monastery Gate south rim), local border gate, ErrArrivedElsewhere with one reason line and a replan (nav, then travelTo). Offline corpus 31 seeds: 88.5 % -> 91.0 %; Monastery Gate to Outer Cloister 83 -> 167 of 169, Barracks 17 -> 27 of 27. NOT verified live (coordinator schedules the smoke). Build-specific: none (no class read; tests run a walking and a Teleport hero)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner asked why nav keeps having one-off issues; the root-cause review (nav-root-cause-2026-12-07) found that transitions are not first-class, and the ledger (nav-ledger-2026-12-07) ranks the Monastery gate, the far-side door, the Burial Grounds mouth and the Barracks as the costliest classes. Done when: a level transition is one data row, one executor handles every row with one obstacle handler, the old special cases are rows, and the offline proof (corpus walk share before/after, regression tests for the top four classes with two heroes, the arrived-elsewhere failure path) is green. docs/nav-transitions.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Transition table schema and Act 1 rows; the special cases (Monastery gate, far-side doors, Barracks, Burial Grounds mouth, Tower Cellar barrels) are rows; TestTransitionTableRows
- [x] #2 Cross executor with one obstacle handler behind nav.executor (default 1, 0 = old ExitTo)
- [x] #3 Offline proof: corpus walk share before/after over every Act 1 row and recorded seed (full corpus via NAV_CORPUS, 3-seed subset in CI)
- [x] #4 Regression tests for the top four ledger classes with a walking and a Teleport hero
- [x] #5 Failure path: arrival on an unexpected level replans from that level and logs one reason
- [ ] #6 Live smoke (coordinator)
<!-- AC:END -->

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): not run: TestCorpusCrossings needs the navinfer raw corpus directory on a lab host (NAV_CORPUS), not available in this batch; stays Verify
