---
id: TASK-51601
title: 'gidverify: independent verification of the Gidbinn drop trigger PR candidate'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T01:57:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 50302000
card: "gidverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/gidverify
lane: next
verified: U
owns:
  - "docs/probes/gidbinn-pr-verification-2026-12-10.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for gidpr (task-50800): PASS / PASS WITH CHANGES / FAIL. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 oracle re-run from FUN_00543a30 and compared with decomp78-kill.txt
- [ ] #2 record 0x11 binding checked (which units run the slot)
- [ ] #3 before/after columns rebuilt and run
- [ ] #4 verdict written with evidence lines
<!-- AC:END -->
