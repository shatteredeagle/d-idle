---
id: TASK-27910
title: 'cut017: how to cut stable 0.1.7 so its binary is the 0.1.6 rc code'
status: In Progress
assignee:
  - pro-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - docs
  - chore
  - lane-ship
dependencies: []
priority: high
ordinal: 27910000
card: "cut017"
no_milestone: "owner decision 2026-12-10: 0.1.7 = rc contents"
branch: agent/cut017
lane: next
verified: offline
result: "docs/process/didle-cut-0.1.7-from-rc.md: evidence from the workflow, tag rulesets and gate scripts that a tag off the rc commit plus one metadata commit builds the rc code; shipped-code diff of main vs the rc listed; options ranked with exact commands. Read-only analysis, nothing tagged, pushed or run."
evidence: "docs/process/didle-cut-0.1.7-from-rc.md"
controls: "free: docs only"
owns:
  - "docs/process/didle-cut-0.1.7-from-rc.md"
  - "backlog/tasks/task-27910 - cut017-how-to-cut-0.1.7-from-the-rc-code.md"
exclusive: []
contracts: []
---

## Description

Owner decision 2026-12-10: stable 0.1.7 is the 0.1.6 rc contents with only version, seq, channel and notes changed.

## Acceptance Criteria
- [x] #1 Workflow, ruleset and gate-script evidence for tagging off the rc commit
- [x] #2 Shipped-code diff between the rc commit and main listed
- [x] #3 Options ranked with exact commands
