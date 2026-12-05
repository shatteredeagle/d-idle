---
id: TASK-2192
title: 'townbuyact: potionact: pure chooser of the town to buy potions in (newest unlocked reachable act)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T22:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: high
ordinal: 2192000
card: "townbuyact"
no_milestone: "owner priority 2026-12-05: implement the research strategies"
branch: agent/townbuy
lane: now
verified: U
owns:
  - "internal/town/potionact.go"
  - "internal/town/potionact_test.go"
result: "Chooser PotionActFor(unlocked, reachable) added with a table test. Today every chore buys in the current town (V by reading internal/town/chores.go); the walk to another act's town is NOT wired (needs waypoint travel), a follow-up. No effect on the Andariel gate cell (only Act 1 is open before her). Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling buys potions in the newest open act (TownOverrides lines 421-431). Read: our chores buy in the town the hero stands in, never walking to another act, so the idea is NOT done. Done when: a pure chooser with a fake reachability exists; the walk is a later card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Read the town code and say what we do today (result)
- [x] #2 Chooser picks act N and falls back when the shop is unreachable
<!-- AC:END -->
