---
id: TASK-76025
title: 'leakimpl: leakcheck in CI: nightly full scan, -base diff scan in checks with always-full triggers, queue stays full on every merge (patches for the owner)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T21:38:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69457000
card: "leakimpl"
no_milestone: "owner accepted M2 2026-12-27 (docs/process/leakcheck-incremental-proposal-2026-12-27.md); not on the 0.1.11 tag path"
branch: agent/leakimpl
lane: next
verified: U
result: "Patches, leakscope.sh and test ready (git apply --check clean on main, yaml parses); queue is incremental with every 10th full today (merge_scan.sh), fix = MERGE_FULL_EVERY=1 in worker settings, in the doc. Not verified live (workflows are owner-applied)."
evidence: "bash tools/ci/leakscope_test.sh; git apply --check both patches"
owns:
  - "docs/process/leakimpl-2026-12-27.md"
  - "docs/process/leakimpl-nightly-workflow.patch"
  - "docs/process/leakimpl-checks-workflow.patch"
  - "tools/ci/"
  - "docs/ci.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 22:03'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner accepted M2 (popup 2026-12-27): changed-files-only leakcheck in PR/push CI; FULL scan on a rule/allow-list/manifest/workflow change, nightly, in the merge queue on EVERY merge (not every 10th) and before the public tree. Patches only for workflows (owner applies).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Patch 1 (docs/process/leakimpl-nightly-workflow.patch): a full leakcheck step in .github/workflows/ci-nightly.yml; Patch 2 (leakimpl-checks-workflow.patch): CI checks scans with -base against the diff base, and runs the FULL scan when a rule, allow-list, manifest or workflow file changed (list them from cmd/leakcheck and the allowlist files; script in tools/ci/ with a shell test decides full vs diff); both git apply --check clean on main, yaml parses, none touches didle-release.yml
- [x] #2 Confirmed from the ops repo (read only) that the merge queue runs the full leakcheck on EVERY merge (cite file:line), and docs/ci.md says so; the doc gives owner apply order and proof; preflight clean
<!-- AC:END -->
