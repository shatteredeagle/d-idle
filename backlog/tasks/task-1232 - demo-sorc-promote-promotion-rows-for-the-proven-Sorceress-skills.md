---
id: TASK-1232
title: 'demo-sorc-promote: promotion rows for the proven Sorceress skills'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T11:02:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 581000
card: "demo-sorc-promote"
lane: next
ship: on
evidence: docs/probes/sorceress-proof-2026-11-29.md section 3
owns:
  - "data/capabilities/proven.json"
  - "internal/delivery/proven_test.go"
exclusive: []
contracts: []
result: "Not started: no run of the Sorceress rows was judged GREEN yet (docs/probes/sorceress-proof-2026-11-29.md section 4); proven.json unchanged."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: proven skills lift to supported through the existing ProvenSkills mechanism. Done when: rows and test land, unproven skills stay as they are.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Rows in data/capabilities/proven.json only for skills GREEN in 2 of 3 zero-write runs
- [ ] #2 TestProvenRowsAreEvidenced covers the Sorceress rows
<!-- AC:END -->
