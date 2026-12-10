---
id: TASK-19100
title: 'vfromgate: Verified from gate label tier below strict Verified'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T12:59:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - chore
milestone: m-14
dependencies: []
priority: medium
ordinal: 15004100
card: "vfromgate"
branch: agent/vfromgate
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/process/run-labels.md"
  - "internal/scenario/gateprofile.go"
  - "internal/scenario/gateprofile_test.go"
  - "internal/scenario/runlabel.go"
  - "internal/scenario/ledger.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/earned.go"
  - "internal/scenario/labelrows_test.go"
  - "backlog/tasks/task-18302 - labelrows2-fixed-kit-label-rule-note-and-relabel-test.md"
result: "Not verified live (offline). New label tier \"Verified from gate\" (tag SETUP-GATE, pre.gate_profile): declared gate-state profile with zero writes after start; strict Verified unchanged and the only one the 8-of-10 gate counts. Unit tests for Sorceress and Paladin. Official town rows do not declare a profile yet (data card needed)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: user decision 2026-12-08 (Approved verified from gate). Done when: the tier exists in code and docs and the tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SETUP-GATE tag and "Verified from gate" label in setup, ledger and RunLabelOf; strict Verified unchanged
- [x] #2 Tests: banked profile reads Verified from gate (Sorceress, Paladin); extra writes stay Unverified; post-start write stays CHEATED; kit-only reads Verified
- [x] #3 run-labels.md section 6 with the user decision and the release-gate wording
<!-- AC:END -->
