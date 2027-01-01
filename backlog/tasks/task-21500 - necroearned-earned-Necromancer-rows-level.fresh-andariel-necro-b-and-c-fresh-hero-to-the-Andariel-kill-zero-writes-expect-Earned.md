---
id: TASK-21500
title: 'necroearned: earned Necromancer rows level.fresh-andariel-necro-b and -c (fresh hero to the Andariel kill, zero writes, expect Earned)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-08T18:20:00Z'
labels:
  - bot
  - feature
  - unverified-live
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 18207000
card: "necroearned"
branch: agent/lab-cards-2026-12-22b
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
live_check: "Run Earned rows level.fresh-andariel-necro-b (seeds 2860-2865) and level.fresh-andariel-necro-c (2866-2871) through the andyrecert drain; success: ledger run_label Earned, writes after start 0, a boss_killed assert or a judged RED with the log. docs/probes/act1-ready-necromancer-2026-12-20.md lists the data gaps to close first."
verified: U
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/necroearned.json"
evidence: "andyrecert.sh run level.fresh-andariel-necro-b Necromancer <seed> for 2860 to 2863 on pin cf5d8010d9; results.json asserts no_writes ok and boss_killed ok; ledger run_label Earned writes_after_start 0; python3 -I tools/provingground/andyrecert.py report"
result: "Two earned Necromancer rows in levelfresh.json: level.fresh-andariel-necro-b (sololeveling_necromancer_start, seeds 2860-2865) and -c (necromancer_summoner_normal30, seeds 2866-2871), leveler.gearScore 1, needs read.minions, expect_label Earned (d2scenario validate ok), registered in data/seeds/heldout.d/necroearned.json, tiers T4, setup golden regenerated. No kit_extra or setup (earned). reachcheck: summoner_normal30 no flags; sololeveling_necromancer_start flags only act2_duriel_lair (life 192 vs 220 at clvl 26, met clvl 31; beyond Andariel). Not run live. LIVE READ 2026-12-22 (lane-lab, row necro-b only, pin cf5d8010d9, no knobs, effcfg hash f03b01837e15, writes after start 0, all four Earned, verdict GREEN): 4 of 4 seeds killed Andariel: seed 2860 2060 vmin 144 min wall 6 deaths 9 boss runs; 2861 3162 vmin 273 min 8 deaths 23 runs; 2862 1353 vmin 109 min 9 deaths 22 runs; 2863 2655 vmin 194 min 20 deaths 56 runs; each arm one boss run killed:true. necro-c (summoner table) not run, so the AC 3 box stays open."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Two Necromancer earned rows (SoloLeveling start table, shipped summoner table) with read.minions, gearScore 1, expect_label Earned, 6 registered seeds each from 2860
- [x] #2 tiers.json rows, setup golden regenerated, d2scenario validate ok
- [ ] #3 Live: run both rows (not done, no lab run)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
