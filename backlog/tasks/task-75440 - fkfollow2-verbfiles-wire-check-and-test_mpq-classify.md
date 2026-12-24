---
id: TASK-75440
title: 'fkfollow2: verbfiles wire check and test_mpq classify'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T20:41:00Z'
updated_date: '2026-12-24T22:42:00Z'
labels:
  - docs
  - probe
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69241000
card: "fkfollow2"
no_milestone: "decomp lane card"
branch: agent/fkfollow2
lane: next
verified: U
controls: "free: headless wire grammar check and a unit test, no hero, no seeds, no measured run; claim is equality of two binaries on the golden set (V run), builds named in the doc"
owns:
  - "docs/probes/dx-fkfollow2.md"
exclusive: []
contracts: []
result: "dx-verbfiles (b4e94518a) and line tip 16d447f33 give a byte-identical wirecheck (same 17 failing blocks); test_mpq is upstream's test with the same bug, fixed on fork branch dx-mpqtest (919d07413, private remote only); headless runs, not verified live"
evidence: "tools/d2ddet/wirecheck.sh -v on both builds, diff empty; test_mpq rc 134 before, rc 0 after with D2_MPQ_DIR set; git ls-remote dx-mpqtest"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: dx-fkverbfiles AC2 (wire unchanged) was unmet and test_mpq failed on the lab data. Done when: both are recorded in docs/probes/dx-fkfollow2.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 dx-verbfiles wirecheck compared with the line tip
- [x] #2 test_mpq classified and fixed on a fork branch
<!-- AC:END -->
