---
id: TASK-76014
title: 'readyqueue: record the 2026-12-27 ready-queue regroom (8 player-facing cards filed, 49 cards deferred)'
status: Done
assignee:
  - user
created_date: '2026-12-27T21:05:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69456000
card: "readyqueue"
no_milestone: "board record"
branch: agent/readyqueue
lane: next
verified: U
result: "8 player-facing cards filed and 49 cards deferred with lane_note; board only, not verified live"
evidence: "git diff --stat of this branch (8 new cards, 49 card status edits); tools/preflight-local.sh clean"
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
updated_date: '2026-12-27 21:21'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-27 (popups): groom the ready queue toward the player-facing game. Files 8 player-facing cards (andyquest, playcapdoc, capresume, nextunlockchip, ptsnative, tidynative, firstrunnative, loadoutedit; all merge after the 0.1.11 cut except playcapdoc) and defers 49 cards (dark-ledger mirrors, speculative arms, fork cards, later epics, skill proofs, research, and the bot features that automate a player choice, per the earned-unlock rule with respec excepted).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the 8 cards are on main and the 49 deferrals carry lane_note
<!-- AC:END -->
