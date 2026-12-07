---
id: TASK-5410
title: 'sorcearned: fresh earned Sorceress to Andariel, rows and runs'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-07T00:20:00Z'
updated_date: '2026-12-07T00:20:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 735100
card: "sorcearned"
no_milestone: "coordinator brief 2026-12-07, Sorceress copy of the slgear earned Andariel rows"
branch: agent/sorcearned
lane: next
verified: U
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/sorcearned.json"
  - "docs/probes/sorc-earned-2026-12-07.md"
result: "TODO"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Paladin now kills Andariel on a fresh earned run (rows level.fresh-andariel-a/-b); the Sorceress has no such proof. Done when: Sorceress rows exist (arm A default build and equip, arm B the SoloLeveling leveling table), seeds are registered before any run, arm A has run on 4 seeds on the Mac lab and each run is read (kill or the blocker), with results in docs/probes/sorc-earned-2026-12-07.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Rows level.fresh-andariel-sorc-a/-b, tiers and setup golden; seeds 2710 to 2713 registered in data/seeds/heldout.d/sorcearned.json before any run
- [ ] #2 Arm A run on 4 seeds and read per run (Andariel outcome, clvl, gear, game minutes, deaths, mana potions, merc revives, writes after start, label)
- [ ] #3 Sorceress-specific blockers found are fixed as data or knobs (separate cards) or listed with evidence
<!-- AC:END -->
