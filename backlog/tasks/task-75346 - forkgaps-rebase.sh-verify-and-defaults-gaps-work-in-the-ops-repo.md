---
id: TASK-75346
title: 'forkgaps: rebase.sh verify and defaults gaps (work in the ops repo)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T05:12:00Z'
updated_date: '2026-12-22T05:24:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69211000
card: "forkgaps"
no_milestone: "found in round 20261221"
branch: agent/forkcards
lane: next
verified: U
result: "card filed only; the work is for the owning lane, nothing verified live"
partial: true
partial_reason: "filed for the commons/ops lane to do; boxes tick when that lane lands the change"
owns:
  - "docs/process/fork-sync-cadence.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: round 20261221 found gaps in ops tools/fork/rebase.sh: verify does not build mpq-cat and drlg-dump (oracle needs them); cubemake_d2d.py gets no data dir; dependency-source defaults FORK_CLI11_SRC and FORK_SENTRY_SRC point at deleted builds; drift.conf DRIFT_DAYS/DRIFT_DAYS_MAX to 5/7. Done when: an ops-repo branch fixes them and a dry round passes verify without hand steps.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 verify builds mpq-cat and drlg-dump
- [ ] #2 cubemake gets the data dir
- [ ] #3 dep-source defaults valid
- [ ] #4 drift.conf thresholds 5 and 7 days
<!-- AC:END -->
