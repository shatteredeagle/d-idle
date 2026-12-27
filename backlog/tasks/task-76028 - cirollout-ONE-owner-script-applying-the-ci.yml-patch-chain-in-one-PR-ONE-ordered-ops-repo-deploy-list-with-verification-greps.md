---
id: TASK-76028
title: 'cirollout: ONE owner script applying the ci.yml patch chain in one PR + ONE ordered ops-repo deploy list with verification greps'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T22:13:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69458000
card: "cirollout"
no_milestone: "coordinator relay 2026-12-27; not on the 0.1.11 tag path"
branch: agent/cirollout
lane: next
verified: U
result: "Script, shell test and runbook written; not run against GitHub or the ops repo (owner-run). Test passes offline; the full chain is refused today because ciscope patches and ciscope.py are not on main yet."
evidence: "bash tools/ci/ci-apply-patches_test.sh -> ok; --check-only on an origin/main archive -> REFUSED ciscope-workflow.patch not on origin/main"
owns:
  - "tools/ci/ci-apply-patches.sh"
  - "tools/ci/ci-apply-patches_test.sh"
  - "docs/process/ci-rollout-2026-12-27.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 22:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator asked for ONE combined owner script and ONE ordered deploy list. Templates (read only): the coordinator scratchpad gates-and-dryrun.sh and cifast-apply.sh. Nothing is run or deployed by this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/ci-apply-patches.sh applies, in order, leakimpl nightly, leakimpl checks, citestsplit, ciscope and ciscope nightly patches (taken from origin/main docs/process/) in one PR like the coordinator's gates-and-dryrun.sh: clone anywhere, git apply --check each, git status --porcelain lists only expected files, PR, merge --admin, watch the first main run, print per-job times, dispatch ci-nightly; set -euo pipefail, each step stoppable, a --check-only mode used by the shell test (no network)
- [x] #2 docs/process/ci-rollout-2026-12-27.md has ONE ordered ops-repo deploy list (pfbudget-ops, redimpl-ops, with env MERGE_FOLD_DONE=1 and MERGE_FULL_EVERY=1 already set) with a verification grep per step and rollback per step, plus the script usage and what each patch proves; preflight clean
<!-- AC:END -->
