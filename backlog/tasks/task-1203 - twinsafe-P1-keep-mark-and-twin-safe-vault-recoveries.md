---
id: TASK-1203
title: 'twinsafe: P1 keep mark and twin-safe vault recoveries'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T04:53:00Z'
updated_date: '2026-11-30T13:24:00Z'
labels:
  - bot
  - feature
milestone: m-5
dependencies: []
parent_task_id: TASK-1333
priority: high
ordinal: 568000
card: "twinsafe"
branch: agent/twinsafe-card
lane: next
ship: on
evidence: "go test ./internal/vaultkeep -run Twin (TestTwinKeepCrash, TestTwinIdenticalUnitsKeptAndCarried, TestTwinDupClaimsTheUnmarkedCopy, TestTwinEquipWearsThePlayersCopy, TestTwinSellCrash, TestTwinCarryRepair; Sorceress and Paladin); canary log line 'twinsafe: set aside'"
owns:
  - "internal/vaultkeep/twins.go"
  - "internal/vaultkeep/twins_test.go"
  - "internal/vaultkeep/keep.go"
  - "internal/vaultkeep/sell.go"
  - "internal/vaultkeep/carry.go"
  - "internal/vaultkeep/equip.go"
exclusive: []
result: "Keeper.BotOwned seam (nil = old behaviour) and P1 marks on backpack Keep and Sell copies; Keep, Sell, Carry recoveries and Equip unit lookup count only the player's items, a lost-mark copy under the flow's key is claimed (rule of doubt); identical units consumed per in-flight record. Existing vaultkeep tests unchanged and green, twin tests with Sorceress and Paladin. Not build-specific. Not verified live; live only after cmd/d2bot wires BotOwned (coordinator)."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Card 3 of docs/design/vault-tabs-2026-11-28.md section 7 (v1 section 3.4 of docs/design/loot-vault-player-agency-2026-11-28.md). Must land before the bot may hold twins. Done when the twin tests pass and today's recovery tests are unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Keeper.BotOwned seam: recoveries subtract unmarked backpack items before any byte count
- [x] #2 P1: every Keep, Equip and Sell copy created into the backpack gets the keep mark at once
- [x] #3 Identical units: in-flight Keeps of the same content are completed only as far as the count explains
- [x] #4 Existing vaultkeep tests pass unchanged; twin tests for Keep crash, Equip, Sell, Carry with two classes
- [x] #5 cmd/d2bot wiring of BotOwned (equipHand.BotOwned in cmd/d2bot/vaultequip.go, already on main)
<!-- AC:END -->
