---
id: TASK-75600
title: 'slapproach: approach clear on fixed points before Andariel, always (M14)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:30:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69321000
card: "slapproach"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slapproach
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/boss/encounters.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S9, M14.
Align: every encounter row carries the approach clear on the fixed points (andariel.js:30-46). First read why the Druid run skipped `outer-clear` (15 hostiles awake, druidlev 3e).
Done when: all class rows carry it, test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Reason of the Druid skip written in the card
- [ ] #2 All rows carry the approach clear, two-class test
<!-- AC:END -->
