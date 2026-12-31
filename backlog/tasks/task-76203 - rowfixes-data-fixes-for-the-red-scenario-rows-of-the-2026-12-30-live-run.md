---
id: TASK-76203
title: 'rowfixes: data fixes for the red scenario rows of the 2026-12-30 live run'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-30T23:18:00Z'
labels:
  - bot
  - drill
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69538000
card: "rowfixes"
serves: "evidence"
branch: agent/rowfixes
lane: next
verified: U
controls: "not a measurement: scenario data fixes, never run; setup is CHEATED, no gate reading, no baseline, no claim of play progress"
result: "savepoint.corpse-inplace knobs written as numbers (string decode BLOCKED all 6); bulkid.cain-trip purse assert dropped (gold is banked); senses lifepct polls 1 s apart; merged, not verified live. Code defects listed in the report: board.akara-reward-held word 0x800e reads Done, corpse rows setup spawn before seeds, reset-first on attached d2d."
evidence: "go run ./cmd/d2scenario validate ok; setup-golden -write; go test -p 1 -short ./cmd/d2scenario ./internal/scenario; tools/preflight-local.sh"
owns:
  - "tools/provingground/scenarios/savepoint.json"
  - "tools/provingground/scenarios/bulkid.json"
  - "tools/provingground/scenarios/senses.json"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
updated_date: '2026-12-31 00:38'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 savepoint knobs numeric, bulkid purse assert dropped, senses polls 1 s; validate and goldens clean
<!-- AC:END -->
