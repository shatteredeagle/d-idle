---
id: TASK-25742
title: 'labdriver: tested lab driver, watchdog and compare in the repo'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T17:11:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - ops
  - feature
dependencies: []
priority: medium
ordinal: 25619000
card: "labdriver"
no_milestone: "tooling from the setupfail review recommendation 3"
branch: agent/labdriver
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/labdriver"
  - "docs/process/lab-driver.md"
exclusive: []
contracts: []
result: "tools/labdriver (queue per host, progress watchdog, rc-line finish, bound results, config assertions with a stub hook for effcfg, pause/resume, compare) with 33 fake-host tests passing; migrate verified read-only against the real phase-2 dir (21 of 24 rows imported); not run on a live host, not migrated"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Replaces the scratch phase2b.sh and compare.py. Done when the tests pass; migration is done by the coordinator at a batch boundary.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/labdriver: queue per host, progress watchdog, rc-line finish, bound results, config assertions, pause/resume, compare
- [x] #2 tests with fake hosts and clock pass
- [x] #3 docs/process/lab-driver.md with migration notes
<!-- AC:END -->
