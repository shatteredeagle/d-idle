---
id: TASK-76027
title: 'redimpl: class-scoped red hold (M6 option B) in the ops-repo merge queue, not deployed, rollback env switch'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T22:03:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69457000
card: "redimpl"
no_milestone: "owner chose M6 option B 2026-12-27 (docs/process/red-class-hold-proposal-2026-12-27.md); not on the 0.1.11 tag path"
branch: agent/redimpl
lane: next
verified: U
owns:
  - "docs/process/merge-queue-red-class-hold.md"
exclusive: []
contracts: []
result: "implemented in the ops repo on agent/redimpl-ops (not deployed, not verified live: fake-gh tests only); design and deploy/rollback in docs/process/redimpl-2026-12-27.md"
evidence: "python3 -m unittest test_mergeq_redclass (15 ok), test_mergeq, test_procq; git merge-tree with agent/pfbudget-ops clean"
updated_date: '2026-12-27 22:15'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner chose option B after ciwrap merged (done). Read docs/process/red-class-hold-proposal-2026-12-27.md (branch agent/redclass, queued as #4504) first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Ops-repo worktree branch agent/redimpl-ops (own worktree, primary ops checkout stays on master, not deployed) makes red_hold class-scoped at job/step level: docs-only items may pass a Go-class red, ui-only items stay held (shared wirecheck), everything else held; keyed on the failed JOB names of the head sha's runs (not run-level); env switch MERGEQ_RED_CLASS=0 restores today's hold-everything; events.jsonl line; tests for docs item passes Go red, ui item held, Go item held, hygiene/leakcheck/checks red holds all, switch off
- [x] #2 docs/process/redimpl-2026-12-27.md: design, V file:line, risks (hygiene inside test job; _fixed_by clearing), exact deploy and rollback commands, verification greps; public branch preflight clean
<!-- AC:END -->
