---
id: TASK-76039
title: 'ciscopeenv: test_ciscope.py ignores the FULL_CHECKS/CISCOPE_FULL environment so the nightly full-hygiene job passes'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T02:22:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 69463000
card: "ciscopeenv"
serves: "infra"
no_milestone: "first ci-nightly run 52207320180 failed full-hygiene (relayed by coordinator 2026-12-27)"
branch: agent/ciscopeenv
lane: next
verified: U
owns:
  - "tools/ci/test_ciscope.py"
exclusive: []
contracts: []
result: "offline: test_ciscope.py now clears FULL_CHECKS, CISCOPE_FULL, CISCOPE_BASE in setUp; new test asserts FULL_CHECKS=1 gives go=full; 12 tests pass plain, with FULL_CHECKS=1 DRIFT=1 and with CISCOPE_FULL=1. Not verified live."
evidence: "python3 -I tools/ci/test_ciscope.py under the three env settings"
updated_date: '2026-12-28 02:34'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cause (reproduced locally): ci-nightly.yml full-hygiene sets FULL_CHECKS=1; ciscope.py honours it (forced, go=full), so the CLI test test_cli_files_and_github_output (expects go=none for docs/a.md) fails. Run FULL_CHECKS=1 python3 -I tools/ci/test_ciscope.py to see it. Test-side fix: drop FULL_CHECKS and CISCOPE_FULL from the subprocess env and from the in-process environment in setUp; add a test that FULL_CHECKS=1 does force go=full.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 FULL_CHECKS=1 DRIFT=1 python3 -I tools/ci/test_ciscope.py passes, and passes without the env; a test asserts FULL_CHECKS=1 forces go=full; preflight clean
<!-- AC:END -->
