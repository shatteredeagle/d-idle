---
id: TASK-76018
title: 'cidocsrefresh: L3: refresh docs/ci.md (stale after cifast, the hosted Mac build, the nightly workflow and the new checks)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T21:12:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69448000
card: "cidocsrefresh"
no_milestone: "owner GO 2026-12-27 via coordinator after the Fable CI review (docs/process/ci-timing-breakdown-2026-12-27.md, cifast-2026-12-27.md); not on the 0.1.11 tag path; workflow edits only as an owner-applied patch"
branch: agent/cidocsrefresh
lane: next
verified: U
result: "docs/ci.md rewritten to the current ci.yml, ci-nightly.yml and didle-release.yml (every claim V with file:line or U); docs only, not run live"
evidence: "read ci.yml, ci-nightly.yml, didle-release.yml, check.sh, checkscope.py, rerun-cancelled.sh at 7cb055303e; tools/preflight-local.sh"
owns:
  - "docs/ci.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 21:29'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable L3: docs/ci.md is stale.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ci.md describes the CI as it is on main today: jobs and what each guards, cifast changes (no sha-keyed group on main, --go-only, PG_BASE scoping, nightly, timeouts, path filter), where the gate-equivalent env lives, how a red is handled; every claim V (cite workflow lines) or marked U; preflight clean
<!-- AC:END -->
