---
id: TASK-75451
title: 'itemsreply: bot copes with the runner-line items reply (+50% Damage to Undead tooltip line)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T21:39:00Z'
labels:
  - bot
  - chore
  - lane-core
dependencies: []
priority: medium
ordinal: 69245000
card: "itemsreply"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/itemsreply
lane: next
verify: live
verified: U
result: "test only, not verified live: ParseItems copes with the runner-line items reply (sorc, pal, necro); only display code reads Tooltip"
evidence: "go test -p 1 ./internal/d2dctl (TestItemsRunnerLineReply, TestItemsRunnerLinePaladinByteIdentical); grep of Tooltip readers; merge fbf98d25f0 of agent/itemsreply on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a runner-line lab run starts with the new d2d and the bot reads items without a parse error"
owns:
  - "internal/d2dctl/items_runnerline_test.go"
  - "internal/d2dctl/testdata/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live check: a runner-line lab run starts with the new d2d and the bot reads items without a parse error (live check)
<!-- AC:END -->
