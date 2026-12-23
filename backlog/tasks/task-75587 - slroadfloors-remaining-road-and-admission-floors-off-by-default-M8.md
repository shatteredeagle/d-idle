---
id: TASK-75587
title: 'slroadfloors: remaining road and admission floors off by default (M8)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:23:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: high
ordinal: 69308000
card: "slroadfloors"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slroadfloors
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/plandata/admission.json"
  - "internal/admit/admit.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S10, M8.
Owner decision 2026-12-23 item 1: remaining admission and road floors OFF by default (`route.roadFloorsOff` 1, or the life floors dropped from admission.json). The Sorceress lost 48 percent of 4000 game minutes to a road floor (sorcdoor1). Related open card act2slfloors covers the Act 2 rows; finished upfloor is cited in text only. Config card: goes alone.
Done when: default off, two-class test (Sorceress and a melee class).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Floors off by default, test on two classes
- [ ] #2 docs/knobs.md source row reflects the new default
<!-- AC:END -->
