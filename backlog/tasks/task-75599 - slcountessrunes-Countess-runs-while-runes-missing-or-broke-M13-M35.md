---
id: TASK-75599
title: 'slcountessrunes: Countess runs while runes missing or broke (M13, M35)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:29:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69320000
card: "slcountessrunes"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slcountessrunes
lane: next
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/plandata/farm-runs.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 1.1 row 6, D2, M13, M35.
Align: stop rule on the Countess farm row: run while Tal and Eth (or a Stealth armour) are missing in Normal, or broke; the Nightmare and Hell rune stop rules (M35) ride on this card (KS Globals.js:842-872).
Done when: stop rule data plus test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Countess stop rule per difficulty, two-class test
<!-- AC:END -->
