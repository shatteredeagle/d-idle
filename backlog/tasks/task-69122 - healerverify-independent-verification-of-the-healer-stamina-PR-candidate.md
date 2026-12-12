---
id: TASK-69122
title: 'healerverify: independent verification of the healer stamina PR candidate'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:45:00Z'
labels:
  - docs
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 68704000
card: "healerverify"
branch: agent/healerverify
lane: next
verified: U
owns:
  - "docs/probes/healer-stamina-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 FUN_00578d30 read independently and every d2d caller of rules::heal checked
- [ ] #2 differential rerun from scratch, seeds 1, 7 and a third
- [ ] #3 three mutations each fail the test
- [ ] #4 rebased on current upstream main, full ctest and pr_guard run
- [ ] #5 commit hygiene and PR claims listed, verdict written
<!-- AC:END -->
