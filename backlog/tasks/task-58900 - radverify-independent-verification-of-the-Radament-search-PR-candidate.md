---
id: TASK-58900
title: 'radverify: independent verification of the Radament search PR candidate (prnext4)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-11T14:00:00Z'
updated_date: '2026-12-11T14:00:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 58900000
card: "radverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/radverify
result: "pending"
lane: next
verified: U
owns:
  - "docs/probes/radament-search-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for the upstream PR candidate "Radament search outside Normal" (card prnext4, private fork branch tip 9a41ebc26): PASS / PASS WITH CHANGES / FAIL with evidence lines, attacking the hand-set state first. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 game-side oracle re-run from the real entry and compared with the branch's expect file and test rows
- [ ] #2 the candidates' +0x16 flags checked against game.exe's own makers (read and run)
- [ ] #3 every control-block byte the search reads listed from the disassembly; the co-op difficulty source read on both sides
- [ ] #4 d2d before/after re-run from a fresh build of the touched test targets on the worker host
- [ ] #5 verdict written with evidence lines
<!-- AC:END -->
