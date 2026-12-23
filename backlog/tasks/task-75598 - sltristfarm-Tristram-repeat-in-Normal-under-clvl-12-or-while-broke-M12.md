---
id: TASK-75598
title: 'sltristfarm: Tristram repeat in Normal under clvl 12 or while broke (M12)'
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
ordinal: 69319000
card: "sltristfarm"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/sltristfarm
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
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 1.1 row 4, D3, M12.
Align: SoloLeveling reruns Tristram in Normal while clvl is under 12 (Barbarian 6) or the hero is broke, with the 14-point clear (KS Globals.js:456-460, tristram.js). Add a farm row with that predicate.
Done when: row plus a data test on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Tristram farm row with the SoloLeveling predicate, two-class test
<!-- AC:END -->
