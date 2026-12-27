---
id: TASK-76020
title: 'ciscope: M1: path-scoped CI: import-graph scoping for Go (port of ops gate_scope.py), lanes.tsv only for non-Go classes, nightly full -count=1; workflow edits as a patch'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T21:13:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69448000
card: "ciscope"
no_milestone: "owner GO 2026-12-27 via coordinator after the Fable CI review (docs/process/ci-timing-breakdown-2026-12-27.md, cifast-2026-12-27.md); not on the 0.1.11 tag path; workflow edits only as an owner-applied patch"
branch: agent/ciscope
lane: next
verified: U
result: "tools/ci/ciscope.py (import-graph scope, 11 tests), PKGS in check.sh/test.sh (stub-go test), workflow patches for ci.yml and ci-nightly.yml, doc; merged state not verified live: patches are owner-applied, scoping measured on 150 commits only"
evidence: "python3 -I tools/ci/test_ciscope.py; bash tools/ci/test_testsh_scope.sh; git apply --check chain main+citestsplit+leakimpl+ciscope in a scratch repo; YAML parses"
owns:
  - "docs/process/ciscope-2026-12-27.md"
  - "docs/process/ciscope-workflow.patch"
  - "docs/process/ciscope-nightly-workflow.patch"
  - "tools/ci/"
exclusive: []
contracts: []
updated_date: '2026-12-27 23:37'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable M1: Lanes are ownership not dependency. Port ops gate_scope.py to the public tree, or restore GOCACHE and drop -count=1 on main (U).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc and tools/ci scripts (with tests) that scope Go test packages by import graph (port of the ops-repo gate_scope.py, incl. the periodic full run) and use tools/lanes/lanes.tsv only for non-Go classes (ui, prose, board, decomp); always-run leakcheck and hygiene content checks stay; job-level if on the never-on.paths classes; nightly full -count=1; docs/process/ciscope-workflow.patch (git apply --check clean on main, builds on the cifast and citestsplit patches, yaml parses); risks and what stays always-on; no hunk touches didle-release.yml
<!-- AC:END -->
