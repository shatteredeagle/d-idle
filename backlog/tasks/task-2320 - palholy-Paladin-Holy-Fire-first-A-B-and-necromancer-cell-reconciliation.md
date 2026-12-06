---
id: TASK-2320
title: >-
  palholy: Paladin Holy Fire first A/B in the arena, and why two clvl 18
  necromancer cells disagree
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-06T05:46:00Z'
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
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "internal/plandata/build-paladin_holyfire_first.json"
  - "internal/plandata/build-catalog.json"
  - "data/seeds/heldout.d/palholy.json"
  - "docs/probes/palholy-holyfire-ab-2026-12-05.md"
  - "docs/probes/necro-cell-reconcile-2026-12-05.md"
evidence: "docs/probes/palholy-holyfire-ab-2026-12-05.md: clvl 16 M4 hf 8 of 12 against ours 4 and A/A 2 (p 0.11, 0.018), M1 hf 9 against ours 1 (p 0.0014); clvl 18 ceiling (M4 11 vs 10, A/A 12); necro reconciliation in docs/probes/necro-cell-reconcile-2026-12-05.md"
result: "Variant table paladin_holyfire_first (slotest table with strength 48 at clvl 18, no setup write), off by default, selectable by build name. A/B in the Andariel arena, 12 seeds per arm, writes after start 0, kit read back: clvl 18 is a ceiling (no difference); clvl 16 favours Holy Fire first beyond the A/A noise on the M4 and the M1. Necromancer cells: the same table and flags give 4 of 4 on one seed set and about half on another, per-seed outcomes are not reproducible, so the 7 of 7 and 0 of 8 are two seed sets of one noisy cell. Verified in the lab arena (runner judged), not on a live earned hero."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: slotest found the SoloLeveling-derived Paladin Start table 8 of 8 against ours 6 of 8 at clvl 18 (not separated, one strength setup write); necroready3 and slotest disagree on the summoner table at clvl 18 (7 of 7 against 0 of 8). Done when: a clean Holy Fire first A/B with A/A and a written necromancer reconciliation exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 variant table paladin_holyfire_first (no setup write needed) passes TestBuildTablesConsistent, off by default
- [x] #2 A/B at clvl 18 and 16, 12 seeds per arm, A/A on ours, registered first, result with intervals and deaths
- [x] #3 necromancer reconciliation doc with the cause or the narrowed candidates
<!-- AC:END -->
