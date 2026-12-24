---
id: TASK-75541
title: 'rebasepga: record of Proving Ground A on the clean rebase build'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T11:49:00Z'
labels:
  - d2d
  - probe
  - lane-ops
dependencies: []
priority: medium
ordinal: 69293000
card: "rebasepga"
no_milestone: "docs record for an owner decision"
branch: agent/rebasepga
lane: next
verified: U
controls: "free: docs record; the cited runs are Proving Ground mechanics runs (Unverified or CHEATED setup), not gate or baseline evidence"
owns:
  - "docs/probes/fork-rebase-20261221-switch.md"
exclusive: []
contracts: []
result: 'PG A fast tier on the clean rebase build recorded: no new red row apart from the manage.equip-immediate flake (scenario vs bot sale), verified live on the worker host; full tier, B, C not run'
evidence: "run.sh -tier fast on the installed build and pg-base red sets; solo reruns of manage.equip-immediate on three binaries; bot.log sell lines; merge 685e73516a of agent/rebasepga on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Doc only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 PG A result, red-set diff and the manage.equip-immediate classification recorded
<!-- AC:END -->
