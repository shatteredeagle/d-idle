---
id: TASK-25714
title: >-
  vaultgold: app preset turns the Vault gold reveal and finished player features
  on
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T04:41:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - bot
  - bug
milestone: m-5
dependencies: []
priority: medium
ordinal: 25611000
card: "vaultgold"
branch: agent/vaultgold-on
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/playertuning_test.go"
  - "data/darklaunch/items.advisor.json"
exclusive: []
result: "d.idle app preset (overlay on) now sets loot.vaultRevealGold, loot.vaultEquip, loot.vaultSellPrompt and items.advisor to 1, so the Vault page offers Gold; lab defaults unchanged; unit-tested for two classes, not verified live."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Vault page said gold reveal was off in the 0.1.6 Mac build. Done when: the app preset enables the finished player features.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 App preset (overlay on) sets loot.vaultRevealGold, loot.vaultEquip, loot.vaultSellPrompt, items.advisor
- [x] #2 Lab defaults unchanged; tests for two classes
<!-- AC:END -->
