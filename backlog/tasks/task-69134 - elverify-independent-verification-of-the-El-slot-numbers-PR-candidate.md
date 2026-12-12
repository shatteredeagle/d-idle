---
id: TASK-69134
title: 'elverify: independent verification of the El slot numbers PR candidate'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T02:44:00Z'
labels:
  - docs
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 68714000
card: "elverify"
branch: agent/elverify
lane: next
verified: U
owns:
  - "docs/probes/el-slot-numbers-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the El slot numbers fork branch needs an independent verifier before the owner is asked to post it. Done when: the verification doc carries a verdict with V/U tags.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 FUN_005a4f50 and FUN_006538a0 read independently and every d2d user of the El rows checked
- [ ] #2 differential rerun from scratch with a new seed, plus a table-only check
- [ ] #3 three mutations each fail the test
- [ ] #4 rebase check, full ctest and pr_guard run
- [ ] #5 commit hygiene and PR claims listed, verdict written
<!-- AC:END -->
