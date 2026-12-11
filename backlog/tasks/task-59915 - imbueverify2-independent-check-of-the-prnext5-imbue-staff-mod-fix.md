---
id: TASK-59915
title: 'imbueverify2: independent check of the prnext5 imbue staff-mod fix'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T16:07:00Z'
labels:
  - d2d
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 59504000
card: "imbueverify2"
branch: agent/imbueverify2
lane: next
verified: U
owns:
  - "docs/probes/imbue-verification-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: prnext5 PR candidate needs an independent verifier before the owner is asked. Done when: docs/probes/imbue-verification-2026-12-11.md carries PASS / PASS WITH CHANGES / FAIL and a numbered change list.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 oracle entry and state read, disassembly of the 0x20 path, fresh rebuild differential parent vs fix, two mutants, upstream base and rules check; verdict written
<!-- AC:END -->
