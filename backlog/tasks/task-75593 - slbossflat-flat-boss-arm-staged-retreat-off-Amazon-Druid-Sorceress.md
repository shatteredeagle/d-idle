---
id: TASK-75593
title: 'slbossflat: flat boss arm, staged retreat off (Amazon, Druid, Sorceress)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:26:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 69314000
card: "slbossflat"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slbossflat
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
controls: TODO
owns:
  - "tools/provingground/scenarios/slbossflat.json"
  - "docs/probes/slbossflat-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S5, M4.
Owner decision 2026-12-23 item 3: FLAT BOSS ARM experiment as paired arms on Amazon, Druid and Sorceress: arm A staged retreat (`boss.retreat` rows as shipped), arm B retreat off for every row; same pin and seeds. The Amazon log shows 55 retreat decisions and no kill (amazonboss2). The finished card amazonandyrow is cited in text only.
Done when: paired kills per class with seeds and a verdict line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paired arms registered for Amazon, Druid, Sorceress
- [ ] #2 Kills per arm and verdict in the probe doc
<!-- AC:END -->
