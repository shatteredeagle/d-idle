---
id: TASK-18301
title: >-
  modeguard: test that fails on a hardcore-flag read outside the consequence
  allowlist
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T12:59:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 15004100
result: AST guard in internal/bot/modeguard_test.go; passes on main, fails on fixture violations; not live (offline test).
card: "modeguard"
no_milestone: "small guard test for ADR 0035"
branch: agent/modeguard
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/bot/modeguard_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 guard test passes on main and fails on a fixture violation
<!-- AC:END -->
