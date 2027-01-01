---
id: TASK-76287
title: 'genlabel: split the scenario ledger tag GENERATED vs CHEATED and add a measures field to scenario rows (owner decision 2027-01-01)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T17:56:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69561000
card: "genlabel"
serves: "evidence"
no_milestone: "lab tooling, owner decision 2027-01-01 on setup realism vs run integrity"
branch: agent/lab-cards-2027-01-03
lane: next
verified: U
result: "owns widened to the barbpoints card file task-76290 (same lab-cards branch, pre-approved by the coordinator); not started: card only (verified live: not applicable)"
partial: true
partial_reason: "code card filed by the lab lane on the owner decision; a worker implements it"
owns:
  - "internal/scenario/setup.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup_test.go"
  - "tools/provingground/golden/setup-*.tsv"
  - "backlog/tasks/task-76290*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decisions 2027-01-01 via coordinator: CHEATED redefined. Setup realism (fresh / played / generated-realistic / impossible) is separate from run integrity (clean / tampered). A generated setup is evidence for everything except the quantity it handed over. CHEATED = tampered, impossible, or handed-over. G1 and release stay Earned only. Code: internal/scenario/setup.go lines 413-433 (the cheated boolean and the tag switch: SetupGate / SetupEquipped / CHEATED). Realism check must be mechanical. Compatibility: code that greps the CHEATED label (runner labels, run-labels doc docs/process/run-labels.md, andyrecert report) must keep working; list consumers of the tag in the result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Setup tags split: a setup whose generated state passes the mechanical realism check (legit audit, herokit validate, gear tier) is tagged GENERATED, not CHEATED; CHEATED stays for tampered (gameplay write after start or unknown count), impossible setups, and handed-over quantities
- [ ] #2 Scenario rows carry a 'measures' field naming what the run can speak about (a generated gold purse cannot speak about economy); the field is validated and printed in reports
- [ ] #3 Goldens regenerated (go run ./cmd/d2scenario setup-golden -write), validate ok, go test -p 1 ./internal/scenario/ passes, prequeue clean
<!-- AC:END -->
