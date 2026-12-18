---
id: TASK-75018
title: 'seedssorc2: register Sorceress spare seeds 6170-6179'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T03:53:00Z'
updated_date: '2026-12-18T05:07:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 68995000
card: "seedssorc2"
no_milestone: "owner order SL alignment 2026-12-17"
branch: agent/seeds-sorc2
lane: now
verified: U
owns:
  - "data/seeds/heldout.d/andyrecert.json"
  - "internal/scenario/runlabel_spare_test.go"
exclusive: []
contracts: []
result: "Sorceress spare seeds 6170-6179 added to andyrecert_g1.spare_seeds and andyrecert_g1_spares.seeds (identical lists, sorc-b-recert); label test asserts all registered, 6180 not. No collision. Not verified live."
evidence: "go test -p 1 ./internal/scenario -run RunLabel|SeedListed|Spare ok; go vet and GOOS=windows go vet ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Sorceress replication.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 seeds 6170-6179 registered both ways; label test passes
<!-- AC:END -->
