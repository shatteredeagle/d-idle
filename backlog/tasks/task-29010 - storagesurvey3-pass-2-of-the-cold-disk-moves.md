---
id: TASK-29010
title: 'storagesurvey3: pass 2 of the cold-disk moves'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-10T19:00:00Z'
updated_date: '2026-12-10T19:00:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 29010000
card: "storagesurvey3"
no_milestone: "coordinator brief 2026-12-10"
branch: agent/storagesurvey3
lane: next
verified: U
owns:
  - "docs/research/lab-storage-cleanup-pass2-2026-12-10.md"
exclusive: []
result: "Moved about 80 GB of cold lab data to the cold disk (d2d-lab scratch, phase2, pr outputs, slots run dirs, earned-run summaries, tick runs) with verified copies and stubs; compare.py output unchanged. Fork worktree and build-tree removals listed for the owner, not executed. Not verified live."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner ordered everything that needs no SSD speed moved to the cold disk. Done when: the pass 2 log lists the moves, the fork removal list and the findings for the tick cache and labrun.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the pass 2 log lists each area moved with files and GB, plus the owner lists
<!-- AC:END -->
