---
id: TASK-75612
title: 'slmercwatch: read whether a mid-boss merc trip exists (M31)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:36:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: low
ordinal: 69333000
card: "slmercwatch"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slmercwatch
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "docs/research/slmercwatch-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 3. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.3 T13, M31.
Read first: SoloLeveling turns merc watch off during the boss fight (andariel.js:47, duriel.js:23-24). Find whether our bot can leave a boss fight for a merc revive. Card only for the code change if it can.
Consumer: sldecisions2 (owner reads it for a code card).
Done when: read recorded with file and line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Read recorded with file and line
- [ ] #2 Code card proposed in the report if a trip exists
<!-- AC:END -->
