---
id: TASK-25768
title: 'zeromod: item tooltip never shows +0 Life or Mana'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T22:47:00Z'
updated_date: '2026-12-10T13:38:00Z'
labels:
  - bot
  - bug
milestone: m-20
dependencies: []
priority: medium
ordinal: 25631000
card: "zeromod"
branch: agent/zeromod
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/data/statdesc.go"
  - "internal/data/statdesc_test.go"
exclusive: []
contracts: []
result: "Cause: StatLines shifted values right by ValShift (8) though decoded item lists are whole points, so +20 Life showed +0. Fixed, zero values dropped. Not verified on the owner's item."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a rare tooltip showed +0 to Life and Mana. Done when: decoded life/mana print their real value and zero values never print.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 StatLines does not shift life/mana values and drops zero values
<!-- AC:END -->
