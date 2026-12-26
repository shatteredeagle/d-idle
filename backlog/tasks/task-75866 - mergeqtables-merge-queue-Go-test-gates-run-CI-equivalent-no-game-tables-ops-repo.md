---
id: TASK-75866
title: 'mergeqtables: merge queue Go test gates run CI-equivalent (no game tables) (ops repo)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T03:08:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69398000
card: "mergeqtables"
no_milestone: "ops hygiene"
branch: agent/mergeqtables
lane: next
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: main went red twice on 2026-12-25 (tslogweapon #4343 TestWeaponStateOf, tslogminute #4346 TestMinuteLineWeaponAmmo/KeepsSoakKeys): the queue's go test gate runs on the worker host WITH game tables, GitHub CI has none, and a table-dependent test that does not skip panics 'gear: tables not extracted' only after the merge. Done when: the ops-repo branch agent/mergeqtables-ops (git worktree, never switch the primary ops checkout) is ready for the owner's hand merge and the result names its tip. Order: owner yes via didle-coordinator 2026-12-25.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ops repo branch agent/mergeqtables-ops: tools/merge.sh go-whole, per-package and flake-retry go test gates run with E=$(mktemp -d) D2_MPQ_DIR=$E D2_TABLES_DIR=$E env -u D2_DATA_DIR (CI-equivalent); any gate that legitimately needs tables is a separate, labelled with-tables lane
- [ ] #2 Shell test next to the script proves the env wrapper (tables env empty, D2_DATA_DIR unset, temp dir removed) and that a table-dependent non-skipping test fails in the gate; documented in docs/merging.md; ready for owner hand merge, tip named in the result
<!-- AC:END -->
