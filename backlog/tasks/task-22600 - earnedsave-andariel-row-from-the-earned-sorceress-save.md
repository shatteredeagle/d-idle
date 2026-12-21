---
id: TASK-22600
title: 'earnedsave: Andariel row that starts from the earned Sorceress before_andariel save'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T20:00:00Z'
updated_date: '2026-12-08T20:00:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 736000
card: "earnedsave"
no_milestone: "follows earnedsnap (TASK-19000)"
branch: agent/earnedsave
lane: later
lane_note: "arena-from-save row; earned fresh rows now carry the Sorceress, run only when a from-save Andariel trial is wanted"
live_check: "Run row arena.andariel.sorceress.from-earned-save (seeds 3600-3607) on the lab d2d, first on an unregistered seed such as 13: read the prep line for 'hero level 18' in the Act 1 town; success: the save loads (else BLOCKED) and the run is labelled Earned with writes after start 0."
verified: offline
owns:
  - "tools/provingground/scenarios/earnedsave.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/earned16.json"
  - "docs/probes/earned-save-row-2026-12-08.md"
  - "docs/probes/test-characters.md"
  - "backlog/tasks/task-22600 - earnedsave-andariel-row-from-the-earned-sorceress-save.md"
evidence: "d2splits promote exit 0 (Sorceress clvl 18 EARNED, writes after start 0); d2scenario validate: row best Earned, expect Earned; setup-golden regenerated"
result: "Earned run 2730 before_andariel snapshot promoted to the lab hero corpus as sorc-earned-before-andariel-2730; row arena.andariel.sorceress.from-earned-save (pre.from_save, no setup write, expect Earned, seeds 3600 to 3607 registered). Offline only: not run, and whether the save loads on the lab d2d is U (cheap test in the probe doc). No Paladin twin: no before_andariel snapshot yet."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the official Andariel rows use setup writes; a played clone removes them. Done when: the row validates with expect_label Earned and the run command is written down.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 snapshot promoted into the lab corpus and recorded in test-characters.md
- [x] #2 row validates (expect_label Earned), seeds registered, tiers and golden updated
- [ ] #3 live: the lab d2d loads the save and the row runs (coordinator, see the probe doc)
<!-- AC:END -->
