---
id: TASK-75591
title: 'slrespecrepl: one earned respec replication per class (lab)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:25:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-1661
priority: high
ordinal: 69312000
card: "slrespecrepl"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slrespecrepl
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
controls: TODO
owns:
  - "tools/provingground/scenarios/slrespecrepl.json"
  - "docs/probes/slrespecrepl-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.1 B3, M3.
Owner decision 2026-12-23 item 3: one EARNED replication per class of the SoloLeveling respec into the Leveling build (Paladin 19, Druid 24, Amazon 25, Necromancer 26, Sorceress 28, Assassin 30, Barbarian 32) before the respec is turned on. Needs the respec driver (card respecdriver, open) in the arm.
Done when: per class a registered seed set, `writes after start: 0`, earned label; verdict per class in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Seven classes: earned replication row each, verdict recorded
- [ ] #2 Each run has `writes after start: 0`
<!-- AC:END -->
