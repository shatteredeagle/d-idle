---
id: TASK-76206
title: 'questwordbit15: quest word with bit 15 and reward pending reads as done, so the Akara reward hold never fires'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T23:40:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: high
ordinal: 69539000
card: "questwordbit15"
serves: "player:the hero never claims a reward the player claims"
branch: agent/questwordbit15
lane: next
ship: on
evidence: "board.akara-reward-held live run: log 'quest board: search_for_cain/report waits for your hand-in tap'; go test ./internal/quest"
verified: U
owns:
  - "internal/quest/state.go"
  - "internal/quest/state_test.go"
  - "internal/quest/quest_test.go"
exclusive: []
contracts: []
result: "merged, not verified live: Interpret reads bit 15 with bit 1 set and bit 0 clear as not done (0x800e = started, pending); the game sets bit 15 on Save and Exit while a reward waits (V live TOWNFIX-1 0x8002/0xa002)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Interpret reads bit 15 with the reward-pending bit set and bit 0 clear as not done (pending), two builds tested
- [ ] #2 Live check: board.akara-reward-held (Paladin, Sorceress): log has 'quest board: search_for_cain/report waits for your hand-in tap'
<!-- AC:END -->
