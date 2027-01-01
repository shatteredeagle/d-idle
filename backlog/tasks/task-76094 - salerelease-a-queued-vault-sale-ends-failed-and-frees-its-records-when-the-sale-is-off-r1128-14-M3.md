---
id: TASK-76094
title: 'salerelease: a queued vault sale ends failed and frees its records when the sale is off (r1128-14-M3)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T20:07:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69488000
card: "salerelease"
serves: "player:vault sale never leaves records held"
no_milestone: "owner decision 2026-12-28 on r1128-14-M3 (fix14c held it), coordinator request"
branch: agent/salerelease
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "A queued order with the sale knob off ends failed and its records can be sold or kept again (player-visible on the vault page)"
started: 2026-12-28
owns:
  - "internal/vaultkeep/sale.go"
  - "internal/vaultkeep/sale_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
resumeSale returned before settleSale when SaleOn was false, so a queued order kept its records held. Owner 2026-12-28: release them. Busy (game unreachable) still waits. The file is in the hero lane by manifest; built by lane-bot at the coordinator's word.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 resumeSale ends a non-credited order failed with the SaleOn reason and releases its records, except while the game is busy
- [ ] #2 Test on two classes (knob off, measured) fails before the fix and passes after
- [ ] #3 Live check: A queued order with the sale knob off ends failed and its records can be sold or kept again (player-visible on the vault page) (live check)
<!-- AC:END -->
