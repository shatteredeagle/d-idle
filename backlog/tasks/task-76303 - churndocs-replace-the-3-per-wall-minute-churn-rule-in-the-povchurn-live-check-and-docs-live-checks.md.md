---
id: TASK-76303
title: 'churndocs: replace the 3 per wall-minute churn rule in the povchurn live check and docs/live-checks.md'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T19:30:00Z'
labels:
  - docs
  - chore
  - lane-bot
dependencies: []
priority: low
ordinal: 69565000
card: "churndocs"
serves: "evidence"
no_milestone: "follow-up of churnmetric"
branch: agent/churndocs
lane: next
verified: U
result: "docs only: the 3 per wall-minute rule replaced by the game-minute metric in the povchurn live_check and docs/live-checks.md; verified live: n/a"
evidence: "git diff of docs/live-checks.md and TASK-76281; tools/preflight-local.sh"
owns:
  - "docs/live-checks.md"
  - "backlog/tasks/task-76281 - povchurn-poverty-town-churn-breaker-unaffordable-kit-no-portal-stop-the-leave-panic-return-loop.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 20:19'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator ask 2027-01-01 after churnmetric (TASK-76298).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 povchurn live_check and docs/live-checks.md name the game-minute metric, not 3 per wall minute
<!-- AC:END -->
