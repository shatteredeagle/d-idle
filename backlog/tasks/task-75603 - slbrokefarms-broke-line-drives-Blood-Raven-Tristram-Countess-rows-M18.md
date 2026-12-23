---
id: TASK-75603
title: 'slbrokefarms: broke line drives Blood Raven, Tristram, Countess rows (M18)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:31:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69324000
card: "slbrokefarms"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slbrokefarms
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/plandata/farm-runs.json"
  - "internal/plandata/progression-normal.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.2 G13, M18.
Align: `brokeAf` (10 000 / 25 000 / 50 000 from clvl 15) and `Check.Gold` (25 000 / 50 000 / 100 000) drive the Act 1 gold farms, as brokefarm (done, Andariel row only) did for one row (KS Globals.js:734-759).
Done when: the three rows read the same broke line, test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Blood Raven, Tristram and Countess rows read the broke line, test
<!-- AC:END -->
