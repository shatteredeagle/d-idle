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
result: "Not verified live as GREEN: 3 lab runs of loadout.sorceress-example-early (fresh EARNED Sorceress, profile sorceress/cold, writes after start 0 by each run ledger) show Charged Bolt, Ice Bolt, Ice Blast, Frost Nova and Frozen Armor lines in 3 of 3, but the runner marked them BLOCKED (wall bound before the virtual budget), so nothing is judged or promoted; the early row is resized (450 virtual min) to rerun in the next lab window. Glacial Spike, Energy Shield, Static Field not learned; Teleport has no info line for a moved hop; Blizzard not in the example. Build-specific data: the cold profile and sorceress_normal30, none in Go."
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
- [ ] #3 3 lab runs (hidden slots, lockstep, nice 19), per skill 2 of 3 green with writes after start 0, recorded per run
- [x] #4 Skills that cannot be proven are listed with the exact reason
<!-- AC:END -->
