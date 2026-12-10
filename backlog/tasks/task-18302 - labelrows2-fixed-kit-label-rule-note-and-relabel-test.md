---
id: TASK-18302
title: 'labelrows2: fixed-kit label rule note and relabel test'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T12:59:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - chore
milestone: m-14
dependencies: []
priority: medium
ordinal: 15004100
card: "labelrows2"
branch: agent/labelfix
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/process/run-labels.md"
  - "internal/scenario/labelrows_test.go"
result: "Not verified live (offline). No code change: fixed-kit-only is already Verified; tests and a run-labels.md note added. The shipped official rows write more than the kit, so they stay Unverified."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fixed-kit-only is Verified, other pre writes and post-start writes stay CHEATED (tests, two classes)
- [x] #2 run-labels.md notes the 2026-12-08 decision
<!-- AC:END -->
