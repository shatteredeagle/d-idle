---
id: TASK-75184
title: 'mainred1220: STATUS merges use fixed 10-char hashes; docs hygiene prints the diff when the block is stale'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T19:57:00Z'
labels:
  - ops
  - bug
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 69101000
card: "mainred1220"
branch: agent/mainred1220
lane: now
fixes: main-red
verified: offline
owns:
  - "tools/ci/docs_hygiene.py"
  - "tools/ci/test_docs_hygiene_statusdiff.py"
  - "tools/backlog/status.py"
  - "tools/backlog/test_status_abbrev.py"
exclusive: []
contracts: []
result: "Cause named and fixed: status.py printed git %h, whose length depends on repo size (10 on the queue clone, 9 on CI); now %H cut to 10 characters. A stale STATUS block prints the first 20 diff lines and sys.version (test tools/ci/test_docs_hygiene_statusdiff.py). Main CI green on every run after the merge (checked 2026-12-20 by backlog cleanup with gh run list)."
evidence: "merge b11e9b6f29; GitHub ci.yml on main green after it (runs 50690825581 to 50694881824, 2026-12-20, head bd986c0417 success)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Main CI red since db15dc46f (board-1220f merge, run 50668464377, rerun red too): tools/ci/docs_hygiene.py reports 'stale: docs/plan/STATUS.md: generated block differs from status.py status'. Not reproducible: a clean checkout of origin/main at the same commit gives an identical block (tools/backlog/status.py status == committed block, file blob ab6dcc96 same on GitHub). So CI sees different input (Python version? a file? ordering?). Change: on a stale STATUS block print a unified diff (first 20 lines) and the python version in the FAIL message so the next CI run shows the cause; add a test. Then fix the cause in a follow-up. Merge under the main-red exemption (owner runs the privileged step).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 On a stale STATUS block the FAIL message includes the first 20 lines of the unified diff and sys.version; a test covers it
- [x] #2 tools/preflight-local.sh clean; main CI green again after the merge or the cause is named
- [x] #3 status.py prints fixed 10-character merge hashes regardless of core.abbrev
<!-- AC:END -->
