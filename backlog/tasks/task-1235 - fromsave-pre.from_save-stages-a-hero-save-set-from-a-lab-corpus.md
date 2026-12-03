---
id: TASK-1235
title: 'fromsave: pre.from_save stages a hero save set from a lab corpus'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T12:41:00Z'
updated_date: '2026-11-29T12:58:00Z'
labels:
  - bot
  - feature
milestone: m-11
dependencies: []
priority: medium
ordinal: 582000
card: "fromsave"
lane: next
ship: on
evidence: internal/scenario/herosave_test.go (missing key, copy not original, provenance tag, no .d2s in tree), go test ./internal/scenario ./cmd/d2scenario
owns:
  - "internal/scenario/"
  - "cmd/d2scenario/"
  - "docs/process/test-heroes.md"
  - "docs/process/proving-ground.md"
exclusive: []
contracts: []
result: "Offline: corpus set staged as a verified copy, provenance and sha in result and ledger, created is CHEATED; unit tests only, NOT verified live (d2d load of a staged save is U)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pre.from_save stages a verified copy of a corpus set before the d2d starts
- [x] #2 provenance class and sha recorded in result and ledger; created is CHEATED
- [x] #3 docs in test-heroes.md section 3a
<!-- AC:END -->
