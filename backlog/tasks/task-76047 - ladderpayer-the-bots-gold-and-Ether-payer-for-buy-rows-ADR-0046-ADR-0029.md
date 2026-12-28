---
id: TASK-76047
title: 'ladderpayer: the bot''s gold and Ether payer for buy rows (ADR 0046, ADR 0029)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T03:08:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69464000
card: "ladderpayer"
serves: "player:unlock ladder"
branch: agent/ladderpayer
lane: next
verified: U
partial: true
partial_reason: "built and tested offline; not run against a live game (U); the buy route (lane-api) and the Buy button (lane-ui) are other cards"
result: "cmd/d2bot/automationpay.go: buyPayer (automation.Payer) takes gold from the hero savings pot AND the stash (ADR 0029 d2dctl.Pay, reason automation buy, once per order id) after the bot reserve, refuses with nothing paid when the pot, the stash or the reserve fall short, never in a measured run; Ether through the account wallet Pay().Spend; the pot is fed every 30 s from purse plus stash gold (startSavings) and wired in d2dbackend (wireBuyPayer, only when the gate exists, so lab and measured runs never save or pay). activeBuyPayer is what lane-api POST /api/automation/buy calls Gate.Buy with. A crash between the stash payment and the pot line is mended by the retry (tests). Vault tidy auto stays OFF for players until the route and the button land. Not verified live."
evidence: "go test -count=1 -p 1 -run BuyPayer|SavingsFeed ./cmd/d2bot ok; go vet ./cmd/d2bot ./internal/savingspot ok"
owns:
  - "cmd/d2bot/automationpay.go"
  - "cmd/d2bot/automationpay_test.go"
  - "docs/automation-unlocks.md"
  - "cmd/d2bot/d2dbackend.go"
  - "internal/savingspot/savingspot.go"
  - "docs/savings-pot.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 04:57'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Order: savingspot (TASK-76049) first; the gold Payer reads the savings pot, not the stash gold directly (owner pricing, 2026-12-27).
Split from ladderspend (coordinator 2026-12-27): 1a. Needs ladderspend (TASK-76045) merged first. 1b POST /api/automation/buy is lane-api's, 1c the Buy button is lane-ui's tree build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a Payer for automation.Gate.Buy in the bot: PayGold through the ADR 0029 path (stash gold read, bot reserve first, once per order id, never in a measured run) and SpendEther through ether.Wallet.SpendKey; tests with fakes for both
- [x] #2 vault tidy auto stays off by default until the buy route (lane-api) and the Buy button (lane-ui) land
<!-- AC:END -->
