---
id: TASK-74947
title: 'seedsmore: register more earned-run spare seeds (Paladin 8, Sorceress 6)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:36:00Z'
labels:
  - docs
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 68970000
card: "seedsmore"
no_milestone: "owner priority SL-aligned earned runs"
branch: agent/seeds-more
lane: now
verified: U
owns:
  - "data/seeds/heldout.d/andyrecert.json"
exclusive: []
contracts: []
result: "Registered Paladin spares 6140-6147 and Sorceress spares 6150-6155 in andyrecert.json (JSON valid, no collision with listed seeds or run dirs). Data only; not verified live."
evidence: "python3 json.load of the file; ls ~/.cache/andyrecert seed scan; andyrecert_drain_test.sh (intermittent engine-pin FAIL also on unedited main)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner priority 2026-12-17: lane-lab ran out of unspent Paladin spares.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 andyrecert.json lists the new spare seeds; the register check passes
<!-- AC:END -->
