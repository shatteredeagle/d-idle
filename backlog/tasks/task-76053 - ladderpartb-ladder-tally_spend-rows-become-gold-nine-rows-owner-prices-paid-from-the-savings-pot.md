---
id: TASK-76053
title: 'ladderpartb: ladder tally_spend rows become gold (nine rows, owner prices) paid from the savings pot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T03:29:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69465000
card: "ladderpartb"
serves: "player:unlock ladder"
branch: agent/ladderpartb
lane: next
verified: U
result: "Nine ladder rows priced in gold (owner-confirmed 2026-12-27: repair_break 220, orderqueue2 220, senses_loot 290, repair_hour 360, alerts 430, repair_half 500, orderqueue3 540, senses_danger 570, worthmaking 860); trigger kind tally_spend renamed gold_spend in data/unlocks/ladder.json, internal/unlock and the tests; teasers say gold; watch.GoldSpender pays through automation.Payer and BuyHandler answers a typed automation.Refusal as 402 insufficient and no payer as 503 buy-off (was tally-off); FunConfig.Spend replaces the tally strip as the unlock spender; goldens of senses ladder regenerated; three buy tests moved to a fake gold payer. The ADR 0046 text twelve rows is nine. Wired in cmd/d2bot/funwire.go: cfg.Spend = watch.GoldSpender over activeBuyPayer (ladderpayer, on main), so a hero in play buys from the savings pot and stash; before the payer exists, or in a measured run, buying answers 503 buy-off; tally strip, pacts and ledger untouched (tally retirement is a later card). Not verified live."
evidence: "go test -count=1 -p 1 ./internal/unlock ./internal/automation ./internal/watch ./tools/uishots ./internal/effcfg ok; golden senses-ladder-step0..3 regenerated with -update; go test -count=1 -p 1 ./cmd/d2bot full ok; -race -count=3 over TestUnlocksBuy, TestSensesLadderBuyTiers, TestOrderQueueBuySlotWithGoldOnce, TestAlertsAPI, TestBuyPayer, TestSavingsFeed ok"
owns:
  - "data/unlocks/ladder.json"
  - "internal/unlock"
  - "docs/unlock-ladder.md"
  - "docs/senses-unlock.md"
  - "internal/automation/spend.go"
  - "internal/watch"
  - "cmd/d2bot/funwire.go"
exclusive: []
contracts: []
updated_date: '2026-12-28 05:17'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ADR 0046 part B, owner pricing 2026-12-27. Order after ladderspend, savingspot, ladderpayer. Tally retirement is a separate later card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the nine tally_spend rows price in gold (owner 2026-12-27): repair_break 220, orderqueue2 220, senses_loot 290, repair_hour 360, alerts 430, repair_half 500, orderqueue3 540, senses_danger 570, worthmaking 860; trigger kind renamed, tests with two heroes
- [x] #2 /api/unlocks/buy pays from the savings pot (savingspot TASK-76049 first) with lane-api; the ADR 0046 text says twelve rows, it is nine
<!-- AC:END -->
