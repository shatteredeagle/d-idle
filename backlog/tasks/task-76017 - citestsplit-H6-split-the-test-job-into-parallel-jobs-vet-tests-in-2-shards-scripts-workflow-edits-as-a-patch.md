---
id: TASK-76017
title: 'citestsplit: H6: split the test job into parallel jobs (vet, tests in 2 shards, scripts); workflow edits as a patch'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T21:11:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69448000
card: "citestsplit"
no_milestone: "owner GO 2026-12-27 via coordinator after the Fable CI review (docs/process/ci-timing-breakdown-2026-12-27.md, cifast-2026-12-27.md); not on the 0.1.11 tag path; workflow edits only as an owner-applied patch"
branch: agent/citestsplit
lane: next
verified: U
result: "Doc, patch (git apply --check clean on main, yaml parses, ui-gates --check-workflow, runner_labels, windows-check ok on the patched copy), tools/ci/shard.py + SHARD in test.sh + shard-weights.tsv + shard_test.sh on the branch. Not verified live: first main run after the owner applies the patch; saving is an estimate (U)."
evidence: "bash tools/ci/shard_test.sh; python3 -I tools/ci/shard.py --check 2; git apply --check docs/process/citestsplit-workflow.patch"
owns:
  - "docs/process/citestsplit-2026-12-27.md"
  - "docs/process/citestsplit-workflow.patch"
  - "tools/ci/"
exclusive: []
contracts: []
updated_date: '2026-12-27 22:03'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable H6: gate+tests+scripts serial 921 s (V); three jobs, ~5 min off the critical path (U).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc with measured serial 921 s (cibreak doc) and the proposed split (vet, go tests in 2 shards, scripts) with expected critical-path saving (U); docs/process/citestsplit-workflow.patch against .github/workflows/ci.yml (git apply --check clean on current main, yaml parses, rebased on the applied cifast patch); any tools/ci script change on the branch with shell tests; owner apply commands; no hunk touches didle-release.yml
<!-- AC:END -->
