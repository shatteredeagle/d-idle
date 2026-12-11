---
id: TASK-58000
title: 'councilverify: independent verification of the Council rounds PR candidate'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-11T08:00:00Z'
updated_date: '2026-12-11T08:00:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 58000000
card: "councilverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/councilverify
result: "in progress"
lane: next
verified: U
owns:
  - "docs/probes/council-rounds-verification-2026-12-11.md"
  - "docs/probes/data/councilverify/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for prnext3 (task #2887, fork branch didle/council-rounds-pr tip 1c2249909): PASS / PASS WITH CHANGES / FAIL. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 oracle re-run with the record from the game's own factory and first-join path, the real carry test and the real superunique test
- [ ] #2 d2d before/after and mutants re-run from a fresh build on the worker host
- [ ] #3 multi-player model (d2d split levels vs game.exe's player list) and the single-player case checked
- [ ] #4 verdict written with evidence lines
<!-- AC:END -->
