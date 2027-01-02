---
id: TASK-76408
title: 'deadcodeci: advisory deadcode and staticcheck scripts in tools/ci, allow-list, register rows'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-02T05:04:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69608000
card: "deadcodeci"
serves: "infra"
no_milestone: "owner 2027-01-05 lifted stdlib-only; step 2 of deadcodeexp TASK-76404"
branch: agent/deadcodeci
lane: next
ship: on
evidence: "bash tools/ci/deadcode_test.sh and tools/ci/staticcheck_test.sh ok; real run of deadcode.sh on main shows 103 reported, 42 allowed, 61 NEW (the deadfn1 deletions, clean once it merges); staticcheck cold 39 s 2.0 GB; tools/preflight-local.sh"
verified: U
result: "merged-not-live; advisory scripts, 42-line allow-list (103 reported minus 61 deleted by deadfn1), dead-code-report.md with costs, two register rows; tools ran for real on the worker host, no game needed"
owns:
  - "tools/ci/deadcode.sh"
  - "tools/ci/deadcode_test.sh"
  - "tools/ci/deadcode-allow.txt"
  - "tools/ci/staticcheck.sh"
  - "tools/ci/staticcheck_test.sh"
  - "docs/process/dependencies.md"
  - "docs/process/dead-code-report.md"
exclusive: []
contracts: []
updated_date: '2027-01-02 06:18'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Step 2 of deadcodeexp (TASK-76404). Coordinator go 2027-01-05 after agent/moddec landed. Advisory only. Tools run via go run pkg@version (no go.mod change).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/deadcode.sh runs the pinned deadcode -test ./... and prints the diff against tools/ci/deadcode-allow.txt (path: func), advisory exit 0; allow-list seeded with today's 103 minus the 61 deleted by agent/deadfn1 (cb99d93a73) so the report starts clean
- [x] #2 tools/ci/staticcheck.sh runs the pinned staticcheck -checks SA*,U1000 on ./internal/... ./cmd/...; whole-repo cost measured at nice 19 and written in docs/process/dead-code-report.md; advisory exit 0
- [x] #3 Two register rows in docs/process/dependencies.md (golang.org/x/tools v0.54.0 BSD-3-Clause, honnef.co/go/tools v0.8.2 MIT, h1 hashes, maintainer, vetting date) following the page's own row format and guardrails; go.mod/go.sum unchanged; tests for both scripts; tools/preflight-local.sh clean
<!-- AC:END -->
