---
id: TASK-31500
title: 'integcheck: do the queued branches hold together (effcfg hash, tests), 2026-12-10'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T17:10:00Z'
labels:
  - docs
  - probe
  - lane-ops
dependencies: []
priority: low
card: "integcheck"
no_milestone: "integration risk check"
branch: agent/integcheck
lane: next
owns:
  - "docs/probes/integration-check-2026-12-10.md"
  - "backlog/tasks/task-31500 - integcheck-union-of-queued-branches-2026-12-10.md"
exclusive:
contracts: []
result: "Union of notes018, hcwire, decomp60, summfix, act34auto, hopreview, act3town, winfix, towerguard merges with no conflicts; effcfg --app --check bfaf8094fdc6 holds. Two test failures: TestAct3HopKilledButInTown (act3town vs hopreview) and cmd/d2bot wiring test (hcwire SetHardcore hidden by fighterAdapter). Not verified live."
evidence: "merged to main, merge commit 34b24983c (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S. Why: many branches claim an unchanged config hash; check the union. Done when: report written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 union merged in order on a scratch branch, effcfg hash checked
- [x] #2 vet and tests of touched packages run, failures and fixes listed
<!-- AC:END -->
