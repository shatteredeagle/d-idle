---
id: TASK-75098
title: 'seedssorc4: register Sorceress spare seeds 6190-6209 before any run'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T22:41:00Z'
updated_date: '2026-12-19T01:39:00Z'
labels:
  - bot
  - chore
  - lane-ops
milestone: m-14
dependencies: []
priority: high
ordinal: 69031000
card: "seedssorc4"
branch: agent/seedssorc4
lane: now
verified: U
result: merged, not verified live; config only
evidence: python3 -m json.tool data/seeds/heldout.d/andyrecert.json; python3 -I data/seeds/check.py (rc 0); go test -count=1 -p 1 -run TestSeedListedSpareSeeds ./internal/scenario (ok); go vet ./internal/scenario (rc 0)
owns:
  - "data/seeds/heldout.d/andyrecert.json"
  - "internal/scenario/runlabel_spare_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Same job as seedssorc3 (TASK-75073): add Sorceress seeds 6190-6209 to andyrecert_g1.spare_seeds.sorc-b-recert AND andyrecert_g1_spares.seeds.sorc-b-recert (identical lists), note 'registered 2026-12-18 before any run on them'; update internal/scenario/runlabel_spare_test.go (expect 6190-6209 registered, 6210 stays unregistered, as seedssorc3 did for 6180-6189). JSON valid.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 6190-6209 in both lists, test updated, seed checks pass
<!-- AC:END -->
