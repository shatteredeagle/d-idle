---
id: TASK-1145
title: 'fastlane: ship on by default; dark launch only for risky changes'
status: In Progress
assignee:
  - pro-runner
created_date: '2026-11-28T14:18:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: high
ordinal: 542000
card: "fastlane"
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Owner goal 2026-11-28: new work ships ON by default to the canary with autodeploy rollback; a default-0 knob plus ledger row only for risky changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/process/fast-lane.md: ship-on vs dark policy, checklist, canary judging, revert path
- [ ] #2 dark-launch.md header points at fast-lane.md
- [ ] #3 no check requires a ledger row for a change without a new dark knob (audited)
- [ ] #4 card key ship: on|dark in backlog-howto.md and tools/backlog/check.py with tests
- [ ] #5 ops repo: pipeline_status reads the per-knob ledger
<!-- AC:END -->
