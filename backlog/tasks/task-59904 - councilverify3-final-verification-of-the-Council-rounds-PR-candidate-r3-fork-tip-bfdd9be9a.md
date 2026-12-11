---
id: TASK-59904
title: 'councilverify3: final verification of the Council rounds PR candidate (r3, fork tip bfdd9be9a)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T15:19:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 59502000
card: "councilverify3"
no_milestone: "verification of an upstream PR candidate"
branch: agent/councilverify3
lane: next
verified: U
owns:
  - "docs/probes/council-rounds-final-verification-2026-12-11.md"
  - "docs/probes/data/councilverify3/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus final verifier for the Council rounds PR candidate r3 (fork tip bfdd9be9a, docs agent/councilfix3 641a84bce). Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 oracle re-run from FUN_00543a30 and compared with the r3 expect file
- [ ] #2 fresh d2d builds: tip, parent, r1, r2-red, mutants
- [ ] #3 M6 rule read in the disassembly; R2 single writer checked
- [ ] #4 draft text, trailers and rebase onto current upstream main checked; verdict written
<!-- AC:END -->
