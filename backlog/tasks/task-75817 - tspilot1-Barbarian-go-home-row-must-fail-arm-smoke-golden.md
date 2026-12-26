---
id: TASK-75817
title: 'tspilot1: Barbarian go-home row, must-fail arm, smoke golden'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T20:41:00Z'
labels:
  - ops
  - drill
  - lane-lab
dependencies:
  - TASK-75816
priority: medium
ordinal: 69392000
card: "tspilot1"
no_milestone: "test scope plan (owner 2026-12-25)"
branch: agent/tspilot1
lane: next
ship: on
result: "merged, not verified live: rows pilot.barb-gohome.scroll, .noscroll, .control (must-fail arm), pilot.sorc-gohome; CHEATED/Unverified (life_pct); live slot box #6 open"
evidence: "go run ./cmd/d2scenario validate (ok, 452 scenarios); go test -short ./cmd/d2scenario ./internal/scenario ok; setup-golden -write adds 4 played rows; the .control row asserts max 0 of the supply visit line the treatment rows need min 1 of"
verified: U
controls: "1 claim: offline rows only, label Unverified (CHEATED pre writes), mechanics evidence; 2 measured event: town: supply visit line within 3 vmin; 3 entry: Barbarian clvl18 gold 40 life 63 via pre verbs, Sorceress second build; 4 supply: empty belt, one or zero TP scroll; 5 seeds 11 12 13; 6 code: one main pin, knob town.classSupply 1 vs 0 only; 7 budget 5 vmin; 8 judge: runner assert rows; 9 can fail: control row (classSupply 0) fails assert 1; 10 rule: live slot by lane-lab, treatment passes and control fails, else drop the row"
owns:
  - "tools/provingground/scenarios/pilot-barb-gohome.json"
  - "tools/provingground/scenarios/tiers.json"
  - "data/smoke/rules.json"
  - "cmd/d2scenario/smoke_test.go"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Offline-buildable: needs no game, no slot, no lab d2d. Owner decisions 2026-12-25 apply: bundles yes, shared control yes, S1 evidence yes, stop-and-cap yes. Source: docs/research/test-scope-plan-2026-12-25.md section 8 row 6, lab part (section 4.1). Proving Ground S1b row: Barbarian level 18, gold 40, belt [], no potions, life_pct 63, in a field one walk from a waypoint, two variants (town portal scroll or none). Every write is a ledgered pre verb before runstart; row asserts no_writes. life_pct is outside the gate profile, so the row is CHEATED and prints Unverified: a regression test, mechanics evidence only. Start state is derived from a stored earned log line (the death lines of seed 6712; cite the line in the row). The row and the offline validate and golden are built here; the live run needs ONE slot at the end (lab lane runs it; leave that box unticked). Context: TASK-75806, TASK-75766.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Row loads and d2scenario validate passes; start state cites the 6712 death line
- [x] #2 Asserts: (1) a town entry line within 3 virtual minutes whose cause names supply; (2) at most 1 combat fight start before it; (3) no character died; (4) no leaving town with zero healing potions while life is under 60 percent (purchase or hold, per tspilotlines); (5) no_writes
- [x] #3 Must-fail arm: the same row with town.classSupply 0 must NOT satisfy assert 1, else the row does not discriminate and is dropped (offline discriminating test)
- [x] #4 Second build: the same state for a Sorceress follows her own row, asserted on her trigger
- [x] #5 d2scenario smoke golden updated and passes
- [ ] #6 Live: one slot, 3 seeds x 2 knob states x 2 classes = 12 runs (about 40 slot-minutes at parallel 2); may stay unticked, moves to docs/live-checks.md
<!-- AC:END -->
