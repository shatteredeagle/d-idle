---
id: TASK-1166
title: 'zoneretire: retire bot.zoneModel and its zone-model code path'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-28T22:51:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 553000
card: "zoneretire"
lane: next
ship: on
evidence: "removal only: plan tables already chose the zone with the knob at its default 0; unit tests of the plan picker and trip return stay green"
owns:
  - "internal/bot"
  - "internal/survival"
  - "internal/env"
  - "cmd/d2bot"
  - "tools/knobdump"
  - "tools/survival"
  - "data/darklaunch"
  - "docs/survival"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-11-28: retire bot.zoneModel. Zone danger is mostly predictable; no behaviour is modelled for affix outliers. A/B: Sorceress XP ratio 0.355, no measurable safety win on the Paladin.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 bot.zoneModel, its dark code path and the knobs only it read (bot.mercReviveLoopN/Min) are deleted; RetiredKnobs lists them; ledger row retired
- [ ] #2 bot.zoneDial and the shadow ledger/glance stay (consumers checked); plan tables are the zone chooser
- [ ] #3 gofmt, vet, tests of touched packages, contracts/backlog/darklaunch checks, leakcheck pass
<!-- AC:END -->
