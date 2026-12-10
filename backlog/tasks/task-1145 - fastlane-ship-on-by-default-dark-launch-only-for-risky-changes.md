---
id: TASK-1145
title: 'fastlane: ship on by default; dark launch only for risky changes'
status: Done
assignee:
  - pro-runner
created_date: '2026-11-28T14:18:00Z'
updated_date: '2026-11-28T14:44:00Z'
labels:
  - ops
  - chore
milestone: m-9
dependencies: []
priority: high
ordinal: 542000
card: "fastlane"
result: "New work ships on by default (docs/process/fast-lane.md: lanes, ship-on checklist, canary judging, revert); dark-launch.md is the exception path; card key ship on|dark (evidence or knob plus ledger row) checked by tools/backlog/check.py and written by new_task.py; audit found no check that needs a ledger row without a dark knob; ops pipeline_status reads the per-knob ledger (ops branch agent/fastlane). Docs and tooling only, not verified live; nothing build-specific."
lane: next
ship: on
evidence: "tools/backlog/test_check.py test_ship_key; no bot code changes, nothing to watch on the canary"
owns:
  - "docs/process/fast-lane.md"
  - "docs/process/dark-launch.md"
  - "docs/backlog-howto.md"
  - "tools/backlog/check.py"
  - "tools/backlog/test_check.py"
  - "tools/backlog/new_task.py"
  - "tools/backlog/test_new_task.py"
  - "AGENTS.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Owner goal 2026-11-28: new work ships ON by default to the canary with autodeploy rollback; a default-0 knob plus ledger row only for risky changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/fast-lane.md: ship-on vs dark policy, checklist, canary judging, revert path
- [x] #2 dark-launch.md header points at fast-lane.md
- [x] #3 no check requires a ledger row for a change without a new dark knob (audited)
- [x] #4 card key ship: on|dark in backlog-howto.md and tools/backlog/check.py with tests
- [x] #5 ops repo: pipeline_status reads the per-knob ledger
<!-- AC:END -->
