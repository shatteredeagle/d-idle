---
id: TASK-76034
title: 'uigatescope: ui-gates.sh --check-workflow accepts the ciscope scope step (the old inline docs/|backlog/|ui/ regex is gone after the ciscope patch)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T23:58:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 69460000
card: "uigatescope"
serves: "infra"
no_milestone: "blocks the CI patch rollout verify step (ci-apply-patches.sh step 2), found by --check-only on main f69e195c89 2026-12-27"
branch: agent/uigatescope
lane: next
verified: U
owns:
  - "tools/ci/ui-gates.sh"
  - "tools/ci/ui-gates_test.sh"
exclusive: []
contracts: []
result: "ui-gates.sh --check-workflow accepts the old inline regex or tools/ci/ciscope.py in the changes job (then asserts go=none for ui/ and experiments/ paths); offline, nothing verified live"
evidence: "bash tools/ci/ui-gates_test.sh; bash tools/ci/ci-apply-patches_test.sh; ci-apply-patches.sh --check-only --from <throwaway repo of this HEAD>"
updated_date: '2026-12-28 00:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ci-apply-patches.sh --check-only applies all five patches but step 2 fails: ui-gates.sh --check-workflow demands the literal text '^(docs/|backlog/|ui/|experiments/|' in ci.yml (tools/ci/ui-gates.sh:57). ciscope-workflow.patch removes that inline regex: test-job scope now comes from tools/ci/ciscope.py (GOFREE_LANES ui, board, decomp; PROSE). Replace the check so it accepts BOTH shapes (old inline regex, or the test job's scope step calling tools/ci/ciscope.py) and prove with ciscope.py that a ui/-only and an experiments/-only diff select no Go packages. Do not touch .github.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui-gates.sh --check-workflow passes on ci.yml with the whole patch chain applied AND on today's ci.yml; still fails when the test job has neither the old regex nor a ciscope.py scope step; shell test (new tools/ci/ui-gates_test.sh or extend an existing one) covers the three cases; ci-apply-patches.sh --check-only --from <origin/main clone> exits 0; preflight clean
<!-- AC:END -->
