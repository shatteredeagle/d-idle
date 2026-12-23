---
id: TASK-75594
title: 'slbossflatdef: boss.retreat off by default if flat kills >= staged'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:26:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-75593
priority: high
ordinal: 69315000
card: "slbossflatdef"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slbossflatdef
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/env/tuning_boss.go"
  - "internal/boss/encounters.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S5, M4.
Owner decision 2026-12-23 item 3: the default flips to the flat boss fight (staged retreat off, all rows) if kills in the flat arm are >= the staged arm on the paired seeds of slbossflat; otherwise this card closes with the result as the reason. Config card: goes alone.
Done when: default per the verdict, two-class test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Default follows the slbossflat verdict
- [ ] #2 Two-class test
<!-- AC:END -->
