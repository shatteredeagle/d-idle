---
id: TASK-25745
title: 'soaktrip2: merc tripwire conditional on Blood Raven'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T17:46:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - ops
  - bug
milestone: m-23
dependencies: []
priority: medium
ordinal: 25620000
card: "soaktrip2"
branch: agent/soaktrip2
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/macsoak.sh"
  - "tools/macsoak_test.sh"
  - "docs/process/soak-gates.md"
exclusive: []
contracts: []
result: "merc tripwire owed only after the Blood Raven kill (+30 min); new hour-6 Blood Raven checkpoint; synthetic tests pass, not run against a live soak"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 merc check counts from Blood Raven kill
- [x] #2 tests cover pre/post Blood Raven and hour 6
<!-- AC:END -->
