---
id: TASK-76016
title: 'pfbudget: M4: ''Preflight exceeded its budget'' (top queue failure, 14 of 54) must hold and retry on load, not fail'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T21:10:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69448000
card: "pfbudget"
no_milestone: "owner GO 2026-12-27 via coordinator after the Fable CI review (docs/process/ci-timing-breakdown-2026-12-27.md, cifast-2026-12-27.md); not on the 0.1.11 tag path; workflow edits only as an owner-applied patch"
branch: agent/pfbudget
lane: next
verified: U
evidence: "python3 -m unittest tools.tests.test_mergeq_watchdog (8 OK), tools.tests.test_mergeq (81 OK), in the ops worktree"
result: "doc plus ops branch agent/pfbudget-ops (tip f9ae1c440, not deployed, not verified against the real merge.sh)"
owns:
  - "docs/process/pfbudget-2026-12-27.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 21:29'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable M4: it is load, hold and retry instead of failing (path not read yet). Ops repo work follows the rule: use a git worktree of ~/code/d2lod-ops, never switch the primary checkout off master.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc reads the actual budget path first (tools/merge.sh and tools/mergeq.py in the ops repo ~/code/d2lod-ops, find where 'Preflight exceeded its budget' is raised and how load is measured), states cause and the proposed hold-and-retry change with numbers (V/U); the ops-repo change is delivered as a commit on an ops-repo worktree branch agent/pfbudget-ops (never the primary ops checkout, not deployed) with its tests; report the branch tip
<!-- AC:END -->
