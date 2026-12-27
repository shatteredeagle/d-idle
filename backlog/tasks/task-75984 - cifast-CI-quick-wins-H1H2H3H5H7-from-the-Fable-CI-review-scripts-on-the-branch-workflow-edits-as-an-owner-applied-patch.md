---
id: TASK-75984
title: 'cifast: CI quick wins H1,H2,H3,H5,H7 from the Fable CI review (scripts on the branch, workflow edits as an owner-applied patch)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-27T18:45:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69442000
card: "cifast"
no_milestone: "ops CI speed, after 0.1.11 cut path untouched"
branch: agent/cifast
lane: next
verified: U
owns:
  - "tools/ci/"
  - "docs/process/cifast-2026-12-27.md"
  - "docs/process/cifast-workflow.patch"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner GO 2026-12-27 via coordinator after the Fable CI review. Corrections to cibreak from Fable: the table-test gap is closed at the gate (gate-ci-env.sh), MERGE_PF_CACHE=1 is set, docs/ci.md is stale, CI is not on the merge critical path. Later, not now: H6, M1-M6, L1, L3.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 H1 drop the serialising concurrency group on main (ci.yml:20-22); H2 stop running hygiene twice in a code run (--go-only mode for the test job); H3 cut the hygiene body (batch the stat loop, drift.py out of check.sh, env matrix/self-tests only when their paths change plus nightly full); H5 checkout hangs (step timeout-minutes 3, filter blob:none on fetch-depth 0, job timeout 10 min after H3, ops reruns a cancelled run that had jobs); H7 scope crossbuild and test-windows to Go changes (always on .go, go.mod, .github/, tools/ci/, packaging/). Done in this order, each with a measured or reasoned saving, V/U tagged
- [ ] #2 Script changes (tools/ci/*) are committed on the branch with shell tests; every .github/workflows edit is in docs/process/cifast-workflow.patch (git apply --check clean, yaml parses) and the doc says if any hunk touches didle-release.yml (must be none)
- [ ] #3 Doc gives the owner apply commands and the proof per item; tools/preflight-local.sh clean; no .github edit on the branch
<!-- AC:END -->
