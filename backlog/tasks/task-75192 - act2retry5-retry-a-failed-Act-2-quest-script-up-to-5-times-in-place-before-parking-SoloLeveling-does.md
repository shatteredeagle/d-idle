---
id: TASK-75192
title: 'act2retry5: retry a failed Act 2 quest script up to 5 times in place before parking (SoloLeveling does)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69106000
card: "act2retry5"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/bot -run Act2Retry; live: log 'retry 3/5' on an Act 2 chunk"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/bot/questboard.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act2-code-vs-sololeveling-2026-12-20.md sections 1, 3 to 5 and card 4 (V: the measured Act 2 stalls, cube bounce, shaft 63 bounce and amulet wander to the budget, came from a park or skip without a retry in place; SoloLeveling retries the same script). Scope: chunks with risk routine on Act 2 ids only, count 5, then park as today. No measured failure of SoloLeveling behind the removed number. Check first that quests.autoRetryNoCap (set by TASK-75173) does not already cover it; if it does, narrow the card to the data row and say so in the result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: a routine Act 2 chunk that fails is re-run in place up to 5 times and parked on the 6th; a non-Act-2 chunk keeps today's policy
- [ ] #2 Two-build test: Paladin and Sorceress boards, same count from data (not a literal in the Go branch)
- [ ] #3 LIVE (U): the earned Act 2 run shows 'retry n/5' lines instead of a park on the first failure
<!-- AC:END -->
