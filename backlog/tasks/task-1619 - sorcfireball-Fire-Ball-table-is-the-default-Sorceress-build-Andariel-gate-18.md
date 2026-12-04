---
id: TASK-1619
title: 'sorcfireball: Fire Ball table is the default Sorceress build, Andariel gate 18'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T13:52:00Z'
updated_date: '2026-12-04T14:21:00Z'
labels:
  - bot
  - bot-fix
milestone: m-6
dependencies: []
priority: high
ordinal: 732000
card: "sorcfireball"
branch: agent/sorcfireball
lane: next
ship: on
evidence: docs/probes/sorceress-atk-arena-2026-12-03.md
verified: offline
allow-adr: true
result: "The Fire Ball table sorceress_normal30_atk is the fresh Sorceress default (leveler.SorceressFireBall, the freshBuild registry; no skill-id literal in Go); the cold table sorceress_normal30 is opt-in by name. Andariel gate rows sorceress and caster: 18 with or without a merc (torso, potions, retreat unchanged). Stat rows unchanged (all Vitality). Played-hero setup golden rows of the Sorceress regenerated (15 rows: skills left now Fire Bolt). Verified offline (unit tests, two builds); NOT live. The earned Sorceress track runs (agent/earnedsorc, seeds 401-403) used the OLD default and must be re-run on new seeds. A hero above clvl 1 that owns Charged Bolt or Static Field now falls to the class default table (fallback) unless the cold table is named."
owns:
  - "internal/leveler/build.go"
  - "internal/leveler/buildv3_test.go"
  - "internal/leveler/early_test.go"
  - "internal/leveler/palzeal_test.go"
  - "internal/leveler/sorcfire_test.go"
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "internal/plandata/act2plan.json"
  - "internal/plandata/levelplan-normal.json"
  - "internal/plandata/build-sorceress_normal30.json"
  - "internal/plandata/build-sorceress_normal30_atk.json"
  - "internal/plandata/build-catalog.json"
  - "internal/plandata/sorcnormal30_test.go"
  - "internal/buildfile/sorcatk_test.go"
  - "cmd/d2bot/class_test.go"
  - "cmd/d2bot/sorcready_test.go"
  - "docs/probes/sorceress-atk-arena-2026-12-03.md"
  - "docs/process/boss-arena.md"
  - "docs/decisions.md"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-04 (popup, Both: Fire Ball default and field fix): the Fire Ball table killed Andariel in the arena 2/3, 3/3, 3/3, 3/3 at clvl 16/18/20/22 against 0/0/2/1 for the cold default (CHEATED kit, mechanics only; docs/probes/sorceress-atk-arena-2026-12-03.md, docs/research/act1-leveling-curve-2026-12-04.md). Done when: fresh Sorceress gets the Fire Ball table, gate is 18, tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fire Ball table (sorceress_normal30_atk) is the fresh Sorceress default by data, cold table opt-in by name
- [x] #2 Sorceress and caster Andariel gate 18 with or without a merc
- [x] #3 tests for two builds pass; decisions.md line
<!-- AC:END -->
