---
id: TASK-76015
title: 'ciwrap: M3: public CI-equivalent env wrapper so preflight and agents'' per-package tests see the game tables a CI run sees'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T21:09:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69448000
card: "ciwrap"
no_milestone: "owner GO 2026-12-27 via coordinator after the Fable CI review (docs/process/ci-timing-breakdown-2026-12-27.md, cifast-2026-12-27.md); not on the 0.1.11 tag path; workflow edits only as an owner-applied patch"
branch: agent/ciwrap
lane: next
verified: U
owns:
  - "tools/ci-env.sh"
  - "tools/ci-env_test.sh"
  - "tools/preflight-local.sh"
  - "docs/process/ci-env-wrapper-2026-12-27.md"
  - "docs/agents/rules-short.md"
result: "tools/ci-env.sh (run and source mode) + ci-env_test.sh + preflight sentinel step wrapped + doc; shell test passes; not exercised on the worker host sentinel run, not verified live"
evidence: "bash tools/ci-env_test.sh -> ci-env_test: ok; tools/preflight-local.sh"
exclusive: []
contracts: []
updated_date: '2026-12-27 21:44'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable M3: preflight still runs without the CI-equivalent env, so a table-needing test fails at the gate (~10 min) instead of locally.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A public tools/ci-env.sh runs a command with the same env as the CI/gate (the table-needing tests pass or skip the same way); tools/preflight-local.sh (sentinel step near line 87) and the agent rules use it; shell test; doc says how the gate's private gate-ci-env.sh relates and lists the by-name skip of TestFloorsReport as debt for the hero/bot lane (do not fix it); preflight clean
<!-- AC:END -->
