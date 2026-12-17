---
id: TASK-27450
title: 'gatelaunch: put the d.idle release gates into the launch path'
status: In Progress
assignee:
  - pro-runner
created_date: '2026-12-10T16:00:00Z'
updated_date: '2026-12-10T16:00:00Z'
labels:
  - ops
  - chore
  - lane-ship
dependencies: []
priority: medium
ordinal: 27450000
card: "gatelaunch"
no_milestone: "weekly review 2026-12-09 A-2"
branch: agent/gatelaunch
lane: next
verified: offline
result: "didle-release build job now runs effcfg --app --check and compares the hash with release/gates.json; tools/didle-gate-check.sh TAG prints G1..G8 as MET/PARTIAL/MISSING from release/gates.json evidence paths and exits 1 for a stable channel with a MISSING gate (rc warns). Offline self-test with fake trees; no workflow triggered, nothing signed or published."
evidence: "tools/didle-gate-check_test.sh"
controls: "free: tooling only"
owns:
  - "release/gates.json"
  - "tools/didle-gate-check.sh"
  - "tools/didle-gate-check_test.sh"
  - ".github/workflows/didle-release.yml"
  - "backlog/tasks/task-27450 - gatelaunch-release-gates-in-the-launch-path.md"
exclusive: []
contracts: []
---

## Description

Weekly review 2026-12-09 action A-2: gates G1..G8 of docs/process/didle-promote-rc-to-stable.md are checked by the release workflow, not by memory.

## Acceptance Criteria
- [x] #1 Workflow fails when the effective app config hash differs from release/gates.json
- [x] #2 tools/didle-gate-check.sh TAG prints the gate table and blocks stable on MISSING
- [x] #3 Self-test with fake evidence trees passes
