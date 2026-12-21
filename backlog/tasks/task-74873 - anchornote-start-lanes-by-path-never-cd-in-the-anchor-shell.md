---
id: TASK-74873
title: 'anchornote: start lanes by path, never cd in the anchor shell'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T15:21:00Z'
updated_date: '2026-12-17T15:52:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68958000
card: "anchornote"
no_milestone: "lane process card, owner request 2026-12-17"
branch: agent/anchornote
lane: next
ship: on
evidence: "bash tools/lanes/supervise_test.sh; tools/preflight-local.sh | closing basis: offline class O; tests/commits as listed above, not re-run in the cleanup"
verified: "offline"
result: "Docs line in lanes/README.md, lane-supervisor.md and lanes/coordinator/CLAUDE.md; supervise.sh start notes a linked worktree (anchor_note), pinned in supervise_test.sh. Offline test only, merged, not verified live. | Closed Done offline 2026-12-20 (bclean-verify8): offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence"
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
  - "docs/process/lane-supervisor.md"
  - "lanes/README.md"
  - "lanes/coordinator/CLAUDE.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: cd in the d.idle anchor shell flattened the sidebar lane rows on 12-16 and 12-17. Done when: the docs say to start by path or subshell and supervise.sh start notes a linked worktree.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs line in lanes/README.md, lane-supervisor.md and lanes/coordinator/CLAUDE.md
- [x] #2 supervise.sh start prints a note from a linked worktree, with a test
<!-- AC:END -->
