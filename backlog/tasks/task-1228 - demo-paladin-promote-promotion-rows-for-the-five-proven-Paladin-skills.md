---
id: TASK-1228
title: 'demo-paladin-promote: promotion rows for the five proven Paladin skills'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T10:20:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: medium
ordinal: 578000
card: "demo-paladin-promote"
lane: next
ship: on
evidence: "docs/probes/paladin-proof-2026-11-29.md section 3: Attack, Zeal, Might, Prayer 3 of 3 seeds, Holy Fire 2 of 3, writes after start 0"
owns:
  - "data/capabilities/proven.json"
  - "internal/delivery/proven_test.go"
  - "tools/provingground/scenarios/loadout.json"
  - "tools/provingground/golden/setup-banked.tsv"
result: "Five rows in data/capabilities/proven.json (the existing ProvenSkills mechanism, tiers computed, capabilities.json untouched); Holy Fire, Might, Prayer, Zeal now supported (Attack is a generic, no tier). Not verified live here: evidence is the paladinproof lab runs."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Card P2 of docs/design/combat-loadout-2026-11-28.md. Done when the five skills compute as supported through data/capabilities/proven.json (ProvenSkills), nothing else promoted. loadout.json is the identical copy of agent/paladinproof's file (clean merge).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 proven.json rows for Attack, Zeal, Might, Prayer, Holy Fire only, each with scenario, runs, writes_after_start 0, date
- [x] #2 test: rows name an existing scenario and zero-write runs; other five skills unchanged
<!-- AC:END -->
