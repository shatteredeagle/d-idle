---
id: TASK-76195
title: 'savepointrow: scenario row, unretrieved corpse defers the save point'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T17:29:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69535000
card: "savepointrow"
serves: "evidence"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/savepointrow
lane: next
verify: live
verified: offline
result: "Rows savepoint.corpse-defer (asserts 'save point: deferred.*corpse' min 1, 'saving and re-entering' max 0, no_writes) and savepoint.corpse-inplace (knob bot.savePointInPlace 1, savePointMin 2; relaunch max 0) for Sorceress and Paladin added; merged, not verified live. Gap: the in-place row cannot assert 'saved in place' max 0, savePointDueFor skips the corpse check when in place."
live_check: "Run the rows: log shows 'save point: deferred reason=\"corpse not retrieved\"' and no 'saving and re-entering' (TASK-1597 live check)"
started: 2026-12-30
controls: "not a measurement: a scenario row, never run; class (Sorceress, Paladin) and seeds 11 to 13 are the matrix, setup is CHEATED (pre.corpse stages only the bot belief), no gate reading"
owns:
  - "tools/provingground/scenarios/savepoint.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
evidence: go run ./cmd/d2scenario validate ok; setup-golden -write; go test -p 1 -short ./cmd/d2scenario ./internal/scenario; tools/preflight-local.sh
updated_date: '2026-12-30 17:33'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows savepoint.corpse-defer (Sorceress, Paladin) and savepoint.corpse-inplace validate, setup golden regenerated
- [ ] #2 Live check: Run the rows: log shows 'save point: deferred reason="corpse not retrieved"' and no 'saving and re-entering' (TASK-1597 live check) (live check)
<!-- AC:END -->
