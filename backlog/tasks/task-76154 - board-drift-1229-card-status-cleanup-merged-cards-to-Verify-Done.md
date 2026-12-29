---
id: TASK-76154
title: 'board-drift-1229: card status cleanup, merged cards to Verify/Done'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-29T17:02:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69513000
card: "board-drift-1229"
serves: "infra"
no_milestone: "board maintenance 2026-12-29"
branch: agent/board-drift-1229
lane: next
verified: offline
result: "DONE: 33 merged cards to Verify/Done, 2 A cards and 1 E card closed; B and F untouched (not verified live)"
evidence: "git merge of each card branch on origin/main; python3 -I tools/backlog/check.py clean"
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Drift pass 2026-12-29: 33 merged cards to Verify/Done, 2 A cards, 1 E card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cards moved only where main proves the merge
<!-- AC:END -->
