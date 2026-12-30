---
id: TASK-76194
title: 'lifepctrow: two-class lifePct poll rows for sensestarget'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T16:39:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69534000
card: "lifepctrow"
serves: "evidence"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/lifepctrow
lane: next
verify: live
verified: offline
result: "Rows senses.target.lifepct.paladin and .sorceress (Fallen pack, pre.senses tier 3, 12 view polls of /api/senses, api_falls on units[target=true].lifePct plus max 99 on the last poll) added for TASK-186 AC 2; merged, not verified live. Gap: cmd/d2scenario does not call Pre.Senses.Seed yet."
live_check: "Run the rows: GET /api/senses on the view listener falls in the attacked target's lifePct across polls and is at most 99 later (TASK-186 AC 2)"
started: 2026-12-30
controls: "not a measurement: a scenario row, never run; class (Sorceress, Paladin) and seeds 820 to 822 are the matrix, setup is CHEATED, no gate reading"
owns:
  - "tools/provingground/scenarios/senses.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
evidence: go run ./cmd/d2scenario validate ok; setup-golden -write; go test ./cmd/d2scenario ./internal/scenario; tools/preflight-local.sh
updated_date: '2026-12-30 16:44'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows senses.target.lifepct for Sorceress and Paladin validate, setup golden regenerated
- [ ] #2 Live check: Run the rows: GET /api/senses on the view listener falls in the attacked target's lifePct across polls and is at most 99 later (TASK-186 AC 2) (live check)
<!-- AC:END -->
