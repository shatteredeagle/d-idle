---
id: TASK-76045
title: 'ladderspend: gold and Ether spenders for the unlock engine (ADR 0046)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T02:27:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies:
  - TASK-76005
priority: medium
ordinal: 69463000
card: "ladderspend"
serves: "player:unlock ladder"
branch: agent/ladderspend
lane: next
verified: U
partial: true
partial_reason: "part A built (automation buy engine); part B (ladder tally_spend rows to gold, internal/unlock, /api/unlocks/buy) and the real payer adapter and buy route are not built"
result: "Part A: Gate.Buy buys an open buy row with gold (hero) or Ether (account) through a Payer (ADR 0029 PayGold, Wallet.SpendKey; both idempotent by order key), purchases ledger automation-purchases.jsonl, a gold buy is the hero's and an Ether buy the account's, errors in the player's words, tests with two heroes and a retry after a crash; cmd/d2bot sets Gate.Buys. Vault tidy auto is now buyable in the engine but nothing calls Buy yet (no route, no real payer): it stays off for players until the route lands. Part B (ladder tally_spend -> gold) and the payer adapter are NOT built. Not verified live."
evidence: "go test -count=1 -p 1 ./internal/automation ./cmd/d2bot ok (TestBuyRowGoldAndEther, TestBuyNeedsHeroPayerAndOffDev)"
owns:
  - "internal/automation"
  - "cmd/d2bot/automation.go"
  - "docs/automation-unlocks.md"
  - "backlog/tasks/task-76044*"
  - "cmd/d2bot/automation_baal_synth_test.go"
  - "data/unlocks/automations.json"
  - "release/features.json"
  - "release/gates.json"
  - "tools/uishots/fixtures_actions.go"
exclusive: []
contracts: []
updated_date: '2026-12-28 03:20'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
ADR 0046 rounds 2, 2c. Depends on the ladderkinds data shape.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gold spender (per hero) and Ether spender (account) via the ADR 0029 path; buy row bought once, per-hero switch default On
- [ ] #2 ladder tally_spend rows move to gold; test against two classes
<!-- AC:END -->
