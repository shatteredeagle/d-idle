---
id: TASK-75073
title: 'seedssorc3: register Sorceress spare seeds 6180-6189 before any run'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T16:18:00Z'
updated_date: '2026-12-18T18:01:00Z'
labels:
  - bot
  - chore
  - lane-ops
milestone: m-14
dependencies: []
priority: high
ordinal: 69022000
card: "seedssorc3"
branch: agent/seedssorc3
lane: now
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): config-only: Sorceress spare seeds 6180-6189 are registered; arms on those seeds (RN6180 to RN6185, GA6186 to GA6189) ran in night-2026-12-18-L, so the runner accepted them. Original result: merged, not verified live; config only"
evidence: "python3 -I -m json.tool data/seeds/heldout.d/andyrecert.json OK; both sorc-b-recert lists equal, 30 entries, 6180-6189 present in both; hygiene: python3 -I data/seeds/check.py and tools/ci/check.sh (see preflight run); cleanup 2026-12-20: data/seeds/heldout.d/andyrecert.json; python3 -I data/seeds/check.py at merge; arm dirs RN6180 to RN6185; merge b44d63db42 (agent/seedssorc3)"
owns:
  - "data/seeds/heldout.d/andyrecert.json"
  - "internal/scenario/runlabel_spare_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Same job as seedssorc2 (TASK-75018): add Sorceress seeds 6180-6189 to andyrecert_g1.spare_seeds.sorc-b-recert AND to andyrecert_g1_spares.seeds.sorc-b-recert (the two lists stay identical), note 'registered 2026-12-18 before any run on them'. JSON stays valid; nothing else changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 6180-6189 in both lists, JSON valid, tools/seeds or hygiene check green
<!-- AC:END -->
