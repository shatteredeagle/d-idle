---
id: TASK-21700
title: 'hcarena: hardcore Andariel arena row, trigger.mode hardcore writes the operator field, A/A seeds registered'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T20:00:00Z'
updated_date: '2026-12-08T20:00:00Z'
labels:
  - bot
  - feature
  - unverified-live
  - lane-lab
  - parked
dependencies: []
priority: medium
ordinal: 735000
card: "hcarena"
no_milestone: "coordinator brief 2026-12-08: first unblocked card of the hardcore chain (design note mode-keyed-variables section 7)"
branch: agent/board-1220n
lane: parked
lane_note: "owner 2026-12-20: reopen after Act 1 is green for all classes"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
live_check: "Live: hardcore character created through the OOG flow, flag read back, A/A cell run in the night window (lab step, not done here)"
owns:
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/newkinds_test.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/main_test.go"
  - "tools/provingground/scenarios/loadout-atk.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "data/seeds/heldout.d/hcarena.json"
exclusive: []
contracts: []
evidence: "merge c6573fee55 on origin/main changed files under the card owns (git diff --name-only c6573fee55^1 c6573fee55); drift.py code D before; board-drift-1229d"
result: "merged, not verified live: open box needs a live or lab run (Live: hardcore character created through the OOG flow, flag read back, A/A cell run in the night window (lab s); closed by board-drift-1229d after a git check of the merge. Earlier result: DEFERRED (owner 2026-12-20): hardcore is outside the Act 1 earned-run priorities; reopen after Act 1 is green for all classes. Merged, never run live."
partial: true
partial_reason: "closed or moved by the coordinator on the owner answers of 2026-12-20 (Verify walk-through); the unticked live boxes were not run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the hardcore overlay (data/modevars/hardcore.json) has 12 UNVERIFIED rows and no cell that runs a boss arena with it on. Done when: a registered arena row runs with the hardcore mode set the supported way (operator field), seeds and tiers are in place, offline tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trigger.mode accepts softcore or hardcore (unknown refused by name), reaches Setup and config.json for two classes
- [x] #2 hardcore arena row with tiers row, setup golden and registered seeds 2900-2915
- [ ] #3 Live: hardcore character created through the OOG flow, flag read back, A/A cell run in the night window (lab step, not done here)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
