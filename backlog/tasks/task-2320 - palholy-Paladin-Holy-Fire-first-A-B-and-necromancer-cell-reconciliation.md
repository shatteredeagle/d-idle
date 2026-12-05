---
id: TASK-2320
title: 'palholy: Paladin Holy Fire first A/B in the arena, and why two clvl 18 necromancer cells disagree'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 763000
card: "palholy"
no_milestone: "follows sololeveling research and slotest"
branch: agent/palholy
lane: next
verified: U
owns:
  - "internal/plandata/build-paladin_holyfire_first.json"
  - "internal/plandata/build-catalog.json"
  - "data/seeds/heldout.d/palholy.json"
  - "docs/probes/palholy-holyfire-ab-2026-12-05.md"
  - "docs/probes/necro-cell-reconcile-2026-12-05.md"
evidence: "U"
result: "in progress"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: slotest found the SoloLeveling-derived Paladin Start table 8 of 8 against ours 6 of 8 at clvl 18 (not separated, one strength setup write); necroready3 and slotest disagree on the summoner table at clvl 18 (7 of 7 against 0 of 8). Done when: a clean Holy Fire first A/B with A/A and a written necromancer reconciliation exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 variant table paladin_holyfire_first (no setup write needed) passes TestBuildTablesConsistent, off by default
- [ ] #2 A/B at clvl 18 and 16, 12 seeds per arm, A/A on ours, registered first, result with intervals and deaths
- [ ] #3 necromancer reconciliation doc with the cause or the narrowed candidates
<!-- AC:END -->
