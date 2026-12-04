---
id: TASK-1616
title: 'act1curve: Act 1 Normal leveling curve and Andariel gate levels (research)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T13:38:00Z'
updated_date: '2026-12-04T13:51:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 732000
card: "act1curve"
branch: agent/act1curve
lane: next
evidence: docs/research/act1-leveling-curve-2026-12-04.md
result: "Penalty table read from the fork source; Paladin 44/99/223/517 and Sorceress 81/228/637/1591/2459 game minutes from clvl 14 to 15/16/18/20/21; recommend Paladin gate unchanged, Sorceress 18 with the Fire Ball table; verified offline (tables and lab logs), not live"
verified: offline
owns:
  - "docs/research/act1-leveling-curve-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked why clvl 20-21 in Act 1 Normal takes so long. Done when: the penalty rule, measured minutes per clvl and gate recommendations are in the doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Experience penalty table read from game rules (fork source and tables), V-tagged
- [x] #2 Measured game-minutes per clvl for Paladin and Sorceress from lab bot logs
- [x] #3 Recommendation table: gate level, time to reach, kill rate, cheapest levers
<!-- AC:END -->
