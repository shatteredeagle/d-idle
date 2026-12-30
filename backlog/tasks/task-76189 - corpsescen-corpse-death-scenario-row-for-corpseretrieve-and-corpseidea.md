---
id: TASK-76189
title: 'corpsescen: corpse death scenario row for corpseretrieve and corpseidea'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T14:22:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69532000
card: "corpsescen"
serves: "evidence"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/corpsescen
lane: next
verify: live
verified: offline
result: Row corpse.stonyfield.death-retrieve (Sorceress and Paladin, seeds 11 to 13, CHEATED setup, label Unverified) added for TASK-4010 and TASK-11400; merged, not verified live.
live_check: "Run the row: grep character died, corpse decision, corpse attempt retrieved=true or corpse: recovered in town; none of the not-found-giving-up or buff-failed lines"
started: 2026-12-30
controls: "not a measurement: a scenario row, never run; class and seeds (11 to 13) are the matrix, setup is CHEATED (life_pct, spawn), no gate reading"
owns:
  - "tools/provingground/scenarios/corpse.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
evidence: go run ./cmd/d2scenario validate ok; setup-golden regenerated; tools/preflight-local.sh
updated_date: '2026-12-30 14:43'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Row corpse.stonyfield.death-retrieve validates for Sorceress and Paladin, setup golden regenerated
- [ ] #2 Live check: Run the row: grep character died, corpse decision, corpse attempt retrieved=true or corpse: recovered in town; none of the not-found-giving-up or buff-failed lines (live check)
<!-- AC:END -->
