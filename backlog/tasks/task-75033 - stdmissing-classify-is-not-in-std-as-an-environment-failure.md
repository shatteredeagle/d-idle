---
id: TASK-75033
title: 'stdmissing: classify ''is not in std'' as an environment failure'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T07:23:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 69005000
card: "stdmissing"
branch: agent/stdmissing
lane: next
verified: U
lane_note: "scope (backlog cleanup 2026-12-20): wingate.py lives in the private ops repo (tools/wingate.py, tests tools/test_gatelogs.py already recognise the line), not in tools/ci/; the classify and retry change is an ops-repo commit, this repo's part is tools/ci/windows-check.sh and its test"
owns:
  - "tools/ci/windows-check.sh"
  - "tools/ci/wingate.py"
  - "tools/ci/test_windows_check.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/project-review-2026-12-18.md Q3-3: sldrink #3654 failed preflight on 2026-12-18 with 'package slices is not in std' although the Go SDK is intact; it is counted as a branch failure (recurring since 12-07). Classify the line as an environment failure in wingate.py and tools/ci/windows-check.sh, dump go env, the GOROOT listing and the host load when it matches, and retry once. Acceptance: a fake go that prints the line gives the environment exit code and the dump (test in tools/ci/test_windows_check.py).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 environment class with dump, tested with a fake go
<!-- AC:END -->
