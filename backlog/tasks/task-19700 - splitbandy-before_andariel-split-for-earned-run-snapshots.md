---
id: TASK-19700
title: 'splitbandy: before_andariel split so an earned run snapshots the hero before the Andariel fight'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T14:00:00Z'
labels:
  - ops
  - chore
  - lane-lab
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 15004200
card: "splitbandy"
no_milestone: "follows earnedsnap"
branch: agent/splitbandy
verified: live
owns:
  - "internal/splits/splits.go"
  - "internal/splits/splits.json"
  - "internal/splits/splits_test.go"
  - "internal/bot/splitlog.go"
  - "docs/splits.md"
evidence: "offline Go tests only; no live run | Earned run 2730 (Sorceress) and run 2628 (Paladin) wrote before_andariel snapshots promoted to the lab corpus (docs/probes/earned-save-row-2026-12-08.md: d2splits promote \"EARNED, writes after start 0\", exit 0)."
result: "Split before_andariel (state split, new when object: after, before, min_clvl, area) fires once in the act 1 town from clvl 18 after Blood Raven and before Andariel is done; the existing runner auto-snapshot (splitwatch, saved=true) then captures it, no runner change. Offline tests with two tables. NOT verified live: whether the bot is in town at clvl 18 before it walks into the Catacombs (U); the first earned rerun shows it. | Cleanup 2026-12-20 (bclean-verify4): verified live: the before_andariel split fires in an earned run and the runner snapshot is saved."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the 36 official Andariel cells read Unverified until a played clone before Andariel exists (docs/probes/earned-snapshots-2026-12-08.md). Done when: see the criteria.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 State split before_andariel in splits.json (when: Blood Raven done, Andariel not done, clvl 18 or more, act 1 town), tracker reads it, tests with two tables
- [x] #2 docs/splits.md describes the when object
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
