---
id: TASK-75742
title: 'pr4diff: a real game.exe differential for the PR4 setup operations (owner 2026-12-24: the ladder exception does not cover PR4)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T16:00:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69362000
card: "pr4diff"
no_milestone: "upstream PRs, decomp lane"
branch: agent/pr4diff
lane: next
result: "plan doc written docs/upstream/pr4-differential-plan.md: per op function/harness/traps/cost/pass rule; nothing run (docs only); addresses are S from earlier traces, not re-read"
evidence: "doc review; tools/preflight-local.sh"
verified: U
owns:
  - "docs/upstream/pr4-differential-plan.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 20:37'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-24: PR4 (headless test runner: WorldSession, Driver, ScriptDriver, 8 setup ops refused after tick 0) needs a real game.exe differential for the setup ops; the ladder exception (two runs, five parallel processes) does NOT cover it. Scope doc: docs/upstream/pr4-scope-2026-12-24.md. Deliverable here: a plan doc that names, per setup op, the game.exe function to compare, the harness (mind the dropped-return and zeroed-record traps from pierce and hire-list), the lab cost, and what would count as pass; no run until PR3 is merged or answered. PR4 stays at scope until then.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Plan doc names the differential per setup op with harness traps, lab cost and pass rule
<!-- AC:END -->
