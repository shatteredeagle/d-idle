---
id: TASK-75771
title: 'driftdfix: drift rule D skips card-only merges'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T23:09:00Z'
updated_date: '2026-12-24T23:51:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 69374000
card: "driftdfix"
branch: agent/driftdfix
lane: next
verify: live
verified: offline
result: Rule D skips merges that changed only backlog/ and generated shared files (D 208 -> 113 on origin/main); drift report and --summary/--json show cards merged <7 days ago and not Done; 14 tests pass. Not verified live (offline tool).
live_check: "n/a offline tool; python3 -I tools/backlog/test_drift.py"
started: 2026-12-24
owns:
  - "tools/backlog/drift.py"
  - "tools/backlog/test_drift.py"
exclusive: []
contracts: []
evidence: "python3 -I tools/backlog/test_drift.py (14 OK); python3 -I tools/backlog/drift.py --json before D=208 after D=113; verified offline 2026-12-25 (verifysprint): python3 -I tools/backlog/test_drift.py prints OK on origin/main tree; merge cc5c96bed0"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rule D skips merges that touch only backlog/ and generated shared files
- [x] #2 Drift summary line counts cards merged under 7 days ago and not Done
- [x] #3 test_drift.py covers both
- [x] #4 Live check: n/a offline tool; python3 -I tools/backlog/test_drift.py (live check)
<!-- AC:END -->
