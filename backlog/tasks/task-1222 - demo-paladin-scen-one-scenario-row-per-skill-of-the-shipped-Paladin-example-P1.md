---
id: TASK-1222
title: >-
  demo-paladin-scen: one scenario row per skill of the shipped Paladin example
  (P1)
status: Done
assignee:
  - live-agent
created_date: '2026-11-29T07:41:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - drill
milestone: m-6
dependencies:
  - TASK-1221
priority: medium
ordinal: 574000
card: "demo-paladin-scen"
lane: next
ship: on
evidence: per-skill table in docs/probes/paladin-proof-2026-11-29.md
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "tools/provingground/golden/"
  - "docs/probes/paladin-proof-2026-11-29.md"
  - "docs/probes/paladinproof/"
exclusive:
  - "instance:pg-slots"
  - "d2d-lab-binary"
contracts: []
result: "Verified live, 3 zero-write runs (fresh EARNED Paladin, 1200 virtual min, clvl 14 to 18, writes after start 0 each): Attack, Zeal, Might, Prayer, Holy Fire GREEN (2 or 3 of 3); Blessed Hammer and Concentration not reached (plan clvl 21, 23), Thorns and Holy Shield never learned by the plan, Charge has driver none and runs only with combat.deliveryUpkeep above 0. Demo build NOT proven completely, no proven.json rows. Build-specific data: the Paladin profile and plan table, none in Go."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the demo build is proven completely first (user 2026-11-28). Done when: the per-skill table exists with honest tags; P2 promotion only if all green.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The Paladin example's skills and delivery types are listed from profiles.json and capabilities.json
- [x] #2 A zero-write scenario exercises each reachable skill and attributes casts per skill from the bot's own log lines
- [x] #3 3 lab runs (hidden slots, lockstep, nice 19), 2 of 3 green per skill with writes after start 0, recorded per run
- [x] #4 Skills that cannot be proven are listed with the exact reason; no proven.json rows unless every skill is green
<!-- AC:END -->
