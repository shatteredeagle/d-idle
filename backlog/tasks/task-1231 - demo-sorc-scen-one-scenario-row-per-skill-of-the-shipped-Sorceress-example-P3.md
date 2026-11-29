---
id: TASK-1231
title: >-
  demo-sorc-scen: one scenario row per skill of the shipped Sorceress example
  (P3)
status: In Progress
assignee:
  - live-agent
created_date: '2026-11-29T11:01:00Z'
updated_date: '2026-11-29T11:55:00Z'
labels:
  - bot
  - drill
milestone: m-6
dependencies: []
priority: medium
ordinal: 580000
card: "demo-sorc-scen"
branch: "agent/sorcproof2"
lane: next
ship: on
evidence: per-skill table in docs/probes/sorceress-proof-2026-11-29.md
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "tools/provingground/golden/"
  - "tools/provingground/scenarios/tiers.json"
  - "docs/probes/sorceress-proof-2026-11-29.md"
  - "docs/probes/sorcproof/"
  - "data/capabilities/proven.json"
  - "internal/delivery/proven_test.go"
  - "backlog/tasks/task-1232 - demo-sorc-promote-promotion-rows-for-the-proven-Sorceress-skills.md"
  - "backlog/tasks/task-1233 - nav-tele-info-first-Teleport-hop-per-level-logs-at-info.md"
  - "internal/nav/teleport.go"
  - "internal/nav/nav.go"
  - "internal/nav/teleport_infolog_test.go"
exclusive:
  - "instance:pg-slots"
  - "d2d-control-socket"
  - "d2d-lab-binary"
contracts: []
result: "Verified live (worker host, 2026-11-29): the early row loadout.sorceress-example-early (450 virtual min) was JUDGED in 3 of 3 seeds with writes after start 0 (fresh EARNED Sorceress, sorceress/cold): Charged Bolt, Ice Bolt, Ice Blast, Frost Nova, Frozen Armor GREEN 3 of 3. The full row (1800 virtual min) did not reach clvl 18: heroes stalled at clvl 15 to 16, so Teleport is unproven; Glacial Spike (clvl 24), Energy Shield and Static Field (never learned) cannot be proven; Blizzard is not in the example. Per-skill table: docs/probes/sorceress-proof-2026-11-29.md sections 6 to 8. Build-specific data: the cold profile and sorceress_normal30, none in Go."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the Sorceress proves the delivery types the Paladin cannot (projectile, nova, ground, Teleport move), user priority 2026-11-28. Done when: the per-skill table exists with honest tags.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The Sorceress example's skills and delivery types are listed from profiles.json, the plan table and capabilities.json
- [x] #2 A zero-write scenario row exercises each reachable skill and attributes casts per skill from the bot's own log lines
- [x] #3 3 lab runs (hidden slots, lockstep, nice 19), per skill 2 of 3 green with writes after start 0, recorded per run
- [x] #4 Skills that cannot be proven are listed with the exact reason
<!-- AC:END -->
