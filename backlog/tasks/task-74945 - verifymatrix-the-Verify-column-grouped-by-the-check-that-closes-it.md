---
id: TASK-74945
title: 'verifymatrix: the Verify column grouped by the check that closes it'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:31:00Z'
updated_date: '2026-12-17T16:59:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: medium
ordinal: 68969000
card: "verifymatrix"
no_milestone: "owner go 2026-12-17 verify triage"
branch: agent/verifymatrix
lane: next
verified: offline
result: "docs/probes/verify-matrix-2026-12-17.md classifies all 891 Verify cards (L 382, O 257, X 207, D 37, S 8) into 15 largest clusters, lane counts and a close rule for L cards; script embedded; nothing run live, 891 of 891 classified, tags V or U per row"
evidence: "classify.py over backlog/tasks (command in the doc section 1); tools/preflight-local.sh"
owns:
  - "docs/probes/verify-matrix-2026-12-17.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-17: no verify lane; live checks batched through lane-lab drain nights, offline ones closed by the creating lane.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the doc groups every Verify card into a check, a lane and a close rule
<!-- AC:END -->
