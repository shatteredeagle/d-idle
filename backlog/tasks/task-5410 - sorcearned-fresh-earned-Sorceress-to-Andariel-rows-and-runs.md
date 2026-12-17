---
id: TASK-5410
title: 'sorcearned: fresh earned Sorceress to Andariel, rows and runs'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T00:20:00Z'
updated_date: '2026-12-07T04:55:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 735100
card: "sorcearned"
no_milestone: "coordinator brief 2026-12-07, Sorceress copy of the slgear earned Andariel rows"
branch: agent/sorcearned
lane: next
verified: live
evidence: "tools/agentrun.sh sorcearned -- nice -n 19 env PG_D2D_BIN=<lab d2d d7e6d776 linux build> tools/provingground/run.sh -id level.fresh-andariel-sorc-a -class Sorceress -seed 2710..2713 -parallel 1 (labrun on the worker host, MIRROR_FACTS sent), bots 087abf7b2/0e76c6835/c3b31534a then b83a6e48e; per-run bot log, taps log and cheats file read (Andariel park reasons, minute lines, shop lines); results in docs/probes/sorc-earned-2026-12-07.md"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/sorcearned.json"
  - "docs/probes/sorc-earned-2026-12-07.md"
result: "Rows level.fresh-andariel-sorc-a/-b (Sorceress copies of the Paladin earned Andariel rows), seeds 2710-2713 registered before any run, tiers and setup golden. Arm A run live on the worker host (M1 blocked by an orphan lab d2d, M4 full), lab d2d d7e6d776, 4 seeds twice, writes after start 0 everywhere: Andariel kills 0 of 4, every run censored by a blocker, none by the cap. Fixed and merged: beltslotlift TASK-5420 (belt grade click lifted the worn belt), andykit TASK-5430 (Andariel gate chores buy the antidotes it checks); a third (heal hold vs Cain hand-in) was already fixed on main by healholdtap. Open with evidence: Monastery Gate door to the Outer Cloister unreachable from the east (no run reached area 27), caster mana kit from the field without a portal, tapper stop budget. Arm B not run. Verified live (runs) / offline (fixes). Nothing build-specific changed; data in the rows only. docs/probes/sorc-earned-2026-12-07.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Paladin now kills Andariel on a fresh earned run (rows level.fresh-andariel-a/-b); the Sorceress has no such proof. Done when: Sorceress rows exist (arm A default build and equip, arm B the SoloLeveling leveling table), seeds are registered before any run, arm A has run on 4 seeds on the Mac lab and each run is read (kill or the blocker), with results in docs/probes/sorc-earned-2026-12-07.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows level.fresh-andariel-sorc-a/-b, tiers and setup golden; seeds 2710 to 2713 registered in data/seeds/heldout.d/sorcearned.json before any run
- [x] #2 Arm A run on 4 seeds and read per run (Andariel outcome, clvl, gear, game minutes, deaths, mana potions, merc revives, writes after start, label)
- [x] #3 Sorceress-specific blockers found are fixed as data or knobs (separate cards) or listed with evidence
<!-- AC:END -->
