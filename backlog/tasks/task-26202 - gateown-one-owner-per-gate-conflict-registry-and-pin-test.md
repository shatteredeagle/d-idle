---
id: TASK-26202
title: 'gateown: one owner per gate conflict (registry and pin test)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T13:05:00Z'
updated_date: '2026-12-10T13:38:00Z'
labels:
  - bot
  - chore
milestone: m-25
dependencies: []
priority: medium
ordinal: 25640000
card: "gateown"
branch: agent/gateown
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "data/gates"
  - "internal/plandata/gateowners_test.go"
  - "docs/research/gates-conflicts-2026-12-08.md"
result: "data/gates/owners.json names one owner per gate conflict (8 rows) and TestGateOwnersRegistry checks it; effcfg hash bfaf8094fdc6 unchanged (no value changed). Row 1 (resist floors 20/25 vs board 10/30) left OPEN: unifying changes board words. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 owners registry and test, effcfg hash unchanged
<!-- AC:END -->
