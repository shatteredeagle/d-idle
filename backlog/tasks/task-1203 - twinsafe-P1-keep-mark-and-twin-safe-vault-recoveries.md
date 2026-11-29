---
id: TASK-1203
title: 'twinsafe: P1 keep mark and twin-safe vault recoveries'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T04:53:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: high
ordinal: 568000
card: "twinsafe"
lane: next
ship: on
evidence: "go test ./internal/vaultkeep -run Twin (TestTwinKeepCrash, TestTwinEquip, TestTwinSell, TestTwinCarry, Sorceress and Paladin); canary log line 'twinsafe: set aside'"
owns:
  - "internal/vaultkeep/twins.go"
  - "internal/vaultkeep/twins_test.go"
  - "internal/vaultkeep/keep.go"
  - "internal/vaultkeep/sell.go"
  - "internal/vaultkeep/carry.go"
  - "internal/vaultkeep/equip.go"
  - "internal/vaultkeep/equipdirect.go"
  - "internal/vaultkeep/equipmerc.go"
  - "internal/vaultkeep/mercjournal.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 3 of docs/design/vault-tabs-2026-11-28.md section 7 (v1 section 3.4 of docs/design/loot-vault-player-agency-2026-11-28.md). Must land before the bot may hold twins. Done when the twin tests pass and today's recovery tests are unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Keeper.BotOwned seam: recoveries subtract unmarked backpack items before any byte count
- [ ] #2 P1: every Keep, Equip and Sell copy created into the backpack gets the keep mark at once
- [ ] #3 Identical units: in-flight Keeps of the same content are completed only as far as the count explains
- [ ] #4 Existing vaultkeep tests pass unchanged; twin tests for Keep crash, Equip, Sell, Carry with two classes
- [ ] #5 cmd/d2bot wiring of BotOwned (one method on equipHand) handed to the coordinator
<!-- AC:END -->
