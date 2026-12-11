---
id: TASK-56200
title: 'gidgverify: independent verification of the Gidbinn guardian roll PR candidate'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-11T05:30:00Z'
updated_date: '2026-12-11T05:30:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 56200000
card: "gidgverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/gidgverify
result: "pending"
lane: next
verified: U
owns:
  - "docs/probes/gidbinn-guardian-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for prnext2 (task-55400, fork branch didle/gidbinn-pack-pr tip c099fb929): PASS / PASS WITH CHANGES / FAIL. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 entry path read from the timer FUN_005b9a30 to FUN_005a0c00
- [ ] #2 per-seed check of the rule on the oracle's recorded seeds
- [ ] #3 d2d tip re-run seed by seed from the game's own seed state
- [ ] #4 verdict written with evidence lines
<!-- AC:END -->
