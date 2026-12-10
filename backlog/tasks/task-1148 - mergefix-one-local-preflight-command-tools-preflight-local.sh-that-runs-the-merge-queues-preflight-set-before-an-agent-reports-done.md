---
id: TASK-1148
title: >-
  mergefix: one local preflight command (tools/preflight-local.sh) that runs the
  merge queue's preflight set before an agent reports done
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T14:22:00Z'
updated_date: '2026-11-28T16:05:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: high
ordinal: 542000
card: "mergefix"
lane: next
owns:
  - "tools/preflight-local.sh"
  - "tools/ci/tests/preflight_local_test.sh"
exclusive: []
contracts: []
result: "tools/preflight-local.sh runs the merge queue preflight set in the agent worktree (clean on this branch in 1 min 47 s); tools/ci/tests/preflight_local_test.sh 5 passed. Ops-side fixes and the 80.7 percent first-try measurement are in the ops repo branch agent/mergefix. Not build-specific. No game involved; not verified live (nothing to verify live)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Owner goal 2026-11-28: at least 90 percent of branches merge on the first try. Preflight failures the queue hits (leakcheck, hygiene, ownscheck, generated files) can be caught by the agent before queueing. Ops-side changes are in the ops repo branch agent/mergefix (docs/probes/merge-first-try-2026-11-28.md there).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/preflight-local.sh runs from an agent worktree: dirty-tree refusal, conflict check against origin/main (names the files the queue resolves by itself), leakcheck, check.sh --hygiene-only, backlog and contracts checks, gofmt of changed Go files, setup golden check when Proving Ground paths changed; exits non-zero on any failure
- [x] #2 Offline test with a scratch repo: a clean branch passes, a conflicting branch and a dirty tree fail
<!-- AC:END -->
