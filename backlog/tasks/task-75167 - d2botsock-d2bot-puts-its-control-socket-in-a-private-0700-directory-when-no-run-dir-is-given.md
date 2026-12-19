---
id: TASK-75167
title: 'd2botsock: d2bot puts its control socket in a private 0700 directory when no run dir is given'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T23:07:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-12
dependencies: []
priority: medium
ordinal: 69087000
card: "d2botsock"
branch: agent/d2botsock
lane: next
verified: U
owns:
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/d2dbackend_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
dxshipcheck audit section 6 item 2. Note card featsread (TASK-75163) also edits cmd/d2bot/d2dbackend.go: queue one at a time.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 when --d2d-sock is unset and the run dir is empty, d2bot creates <tmp>/d2bot-<uid> at 0700 (refusing a wider existing dir or a symlink) and puts the socket there, not directly in the temp dir
- [ ] #2 test; GOOS=windows vet clean
<!-- AC:END -->
