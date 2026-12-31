---
id: TASK-9503
title: 'choiceboard: awaiting_choice board state, choose routes and reward-state verified spend'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T18:00:00Z'
updated_date: '2026-12-07T18:30:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 951000
card: "choiceboard"
no_milestone: "imbue and socket choice UI, card C1 of docs/design/imbue-socket-ui-2026-12-07.md"
branch: agent/choiceboard
lane: parked
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): blocked on TASK-9301 (itemsvc engine capability); reopen after it passes"
live_check: "After TASK-9301 passes: one hero with a pending imbue choice shows board state awaiting_choice, choose posts confirm:true with a nonce, and the reward state confirms the spend (journal choice-waiting event once per quest and chunk). Needs a real Charsi hand-in."
verified: offline
result: "merged, not verified live: offline: awaiting_choice board state and choose routes tested offline, no live choice was served. Earlier result: Board state awaiting_choice (run status choosing, reason choice_wanted), Chunk.Choice data flag (imbue, sockets, personalize), ChoiceSource interface (candidates, spend, reward state), Desk Choose / ChooseCancel / ChooseSkip and the routes choose, choose/cancel, choose/skip with confirm:true and nonce, informational GearHint, spend verified through the game's reward state before it counts, one choice-waiting event per quest and chunk. Offline only, NOT verified live. NOT done: no data chunk sets choice yet and nothing binds the ChoiceSource or OnChoiceWaiting (card C2, which adapts input.ItemServiceVerbs from agent/itemsvc), no UI (C3)."
evidence: "go vet ./internal/questboard ./internal/watch ./internal/bot ./cmd/...; go test -p 1 ./internal/questboard (also QUESTBOARD_SM=1) ./internal/watch, bot/task/d2scenario quest tests on the worker host at nice 19; offline only"
owns:
  - "internal/questboard/"
  - "internal/watch/questsapi.go"
  - "internal/watch/questschoice_test.go"
  - "docs/questboard.md"
exclusive: []
contracts: []
board_note: "agent/choiceboard card merged to origin/main (4319039c1c, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the player, not the bot, picks the item for Charsi's imbue, Larzuk's sockets and Anya's personalize (design docs/design/imbue-socket-ui-2026-12-07.md). Done when: the board waits in awaiting_choice, the routes record, defer or clear a choice with the double-spend guards, and the spend counts only after the game's reward state confirms it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 board state awaiting_choice and run status choosing: table tests for imbue, sockets and personalize on Sorceress and Paladin
- [x] #2 routes choose, choose/cancel, choose/skip: headless HTTP tests for stale nonce, double click, item moved or sold, skip, cancel, confirm and gate
- [x] #3 spend verified through the reward state, Skip never consumes, one notification event per quest and chunk
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
