---
id: TASK-75033
title: 'stdmissing: classify ''is not in std'' as an environment failure'
status: Done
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
size: S
ordinal: 69005000
card: "stdmissing"
branch: agent/stdmissing
result: "windows-check.sh: package X is not in std is an ENVIRONMENT failure (exit 3, retried once, dumps go env, GOROOT listing, host load); real vet errors still exit 1. Offline, not verified live. wingate.py is not in this repo (private ops repo), removed from owns; ops-repo part is a separate coordinator commit."
lane: next
verified: offline
evidence: "python3 -I tools/ci/test_windows_check.py (6 tests OK, 2 new with fake go); bash -n tools/ci/windows-check.sh; merge 0aa41e8776 of agent/stdmissing on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
lane_note: "scope (backlog cleanup 2026-12-20): wingate.py lives in the private ops repo (tools/wingate.py, tests tools/test_gatelogs.py already recognise the line), not in tools/ci/; the classify and retry change is an ops-repo commit, this repo's part is tools/ci/windows-check.sh and its test"
owns:
  - "tools/ci/windows-check.sh"
  - "tools/ci/test_windows_check.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/project-review-2026-12-18.md Q3-3: sldrink #3654 failed preflight on 2026-12-18 with 'package slices is not in std' although the Go SDK is intact; it is counted as a branch failure (recurring since 12-07). Classify the line as an environment failure in wingate.py and tools/ci/windows-check.sh, dump go env, the GOROOT listing and the host load when it matches, and retry once. Acceptance: a fake go that prints the line gives the environment exit code and the dump (test in tools/ci/test_windows_check.py).

Done when: both tests pass and `shellcheck`-free `bash -n tools/ci/windows-check.sh` is clean.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `python3 -I tools/ci/test_windows_check.py` passes with a new test: a fake `go` that prints `package slices is not in std` makes `tools/ci/windows-check.sh` exit with the environment code (not the branch-failure code) and print the `go env` and GOROOT listing dump.
- [x] #2 The same test with a fake `go` that prints a real vet error still exits with the branch-failure code, so only the std line is classified as environment; one retry is made before the environment exit.
<!-- AC:END -->
