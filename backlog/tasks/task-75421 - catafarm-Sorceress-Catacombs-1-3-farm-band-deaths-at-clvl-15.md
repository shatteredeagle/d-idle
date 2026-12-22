---
id: TASK-75421
title: 'catafarm: Sorceress Catacombs 1-3 farm band, deaths at clvl 15+'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-22T18:39:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69232000
card: "catafarm"
no_milestone: "scoped from the lab death-by-area read (act1floors family)"
branch: agent/deathcards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned Sorceress Fire Ball arm, zero writes after start: deaths per 100 game minutes at clvl 15+ in Catacombs 1-3 below the 2026-12-18 base"
owns:
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband_test.go"
  - "docs/probes/deathcards-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why the Fire Ball Sorceress farms Catacombs 1-3 at clvl 15+ and dies there. CFG (plandata tables_hash feeds the effcfg config hash, internal/effcfg/effcfg.go:89,410; the bump of release/gates.json config_hash is ship lane, the coordinator does it at merge; this card changes farmband.json only).

Evidence (V, re-run 2026-12-22 with `python3 -I ~/.cache/tick/deaths_by_area.py` over the 25 arms of ~/.cache/andyrecert/night-2026-12-18-L/): 510 Sorceress deaths; Catacombs 1-3 at clvl 15+ = 221 over all Sorceress arms (123+54+44, 43%; all of them clvl 15+); in the Fire Ball arms alone (312) 195 (Catacombs 1 110, 2 48, 3 37), with Cave 1 59 and Cathedral 25; Cathedral plus Catacombs 1-4 = 78% of all. Counts are shares, not rates (no game-minutes column). Older V base: docs/probes/sorceress-deaths-2026-12-18.md (Catacombs 1/2/3: 14/13/16 of 230; life 112 to 116 at clvl 14 to 17; killers 3+ levels under the hero; 176 of 230 entered the death zone at 90 percent life or more).

Diagnosis (V by file read, origin/main 94cb6b28f4):
- The row: Normal sorceress band id catacombs, areas [36,35,34] (Catacombs 3, 2, 1), minLevel 13, maxLevel 21, tag V, internal/plandata/farmband.json:725 (sorceress block :657, family list :17-18). Its why: Catacombs 3 and 2 pay about 600 XP/min at clvl 15-20 (internal/levelplan/areaxp.csv V).
- It is ungated: no gates.minLife. The late Pit/Tamoe rows (farmband.json:737-805, minLife 126 to 170) are fallback:true and run only when the Catacombs are guard-closed (note farmband.json:4; internal/bot/plan_farmband.go:92-129). A 112 to 116 life Sorceress is therefore never moved off the Catacombs by life from clvl 13 to 21.
- Active because knob leveler.farmSchedule defaults 1 (internal/env/tuning_leveler.go:17) and the Sorceress has no active level plan v3 (levelplan-normal.json, active only for paladin).
- Catacombs 1 (area 34, 110 deaths) is last in the band order but lies on the walk to 2 and 3, and the road row act1_cathedral_catacombs (internal/plandata/admission.json:21: minLevel 11, kit healing 1, no life floor) lets the hero in. U whether those deaths are transit or farming: the lab read has no per-visit field.

Proposed data change (U numbers; pick one after the per-visit table; Sorceress Andariel gate stays NONE, slgate-none):
- A: add gates {minLife 140} to the sorceress catacombs band (:725) so a 112-116 life hero falls through to the gated fallback rows or the shipped rows. What the picker returns at life 115 is U: AC 1 is a unit test of exactly that; if it returns the shipped Catacombs 13-17 rows (progression-normal.json:131-145) A changes nothing and B or C is needed.
- B: cut maxLevel 21 to 17 and let caster_pit2_late (18-21, minLife 140) take over; weak, deaths start at clvl 15.
- C: areas [36,35] only (34 is still crossed in transit); only if the per-visit table shows farming deaths in Catacombs 1.
Recommendation: A as an arm on one seed set against the 2026-12-18 base of 14.8 deaths per 100 game minutes in the Monastery/Catacombs. Nova arms die in the Cathedral (91) and Catacombs 4 (62): not this card (road floors, see monasteryfloors scope in the report).

Test arm (for lane-lab, after the fix merged): Fire Ball Sorceress, default Normal start, registered seeds `sorc-b-recert` 6110 to 6119 in data/seeds/heldout.d/andyrecert.json (the QD arms SXQD6110-6112 of the base ran on 6110-6112; spares in the same file), treatment arm and control arm (same seeds, same host, current main) in one batch. Read: deaths per area per arm vs the control arm (areas 34, 35, 36 at clvl 15+, deaths per 100 game minutes via the death summary lines, same script ~/.cache/tick/deaths_by_area.py), plus boss_killed and writes after start 0. Gate on start: this card must NOT start code until the CFG chain (manasupply TASK-1792, slsmall-town TASK-75319, census3h TASK-75352, drustartband-hero TASK-75307) has merged.

Hard constraint: no Sorceress quest gate level, no antidote field, no boss.andarielGateFromPlan flip.
Verify live: an earned arm (zero writes after start); until then result says merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Picker test: Normal Sorceress at clvl 15 to 21 with life 112 to 116 shows which band is picked; the chosen data change (A, B or C) is covered for the Sorceress and one other caster-family class; Paladin rows untouched
- [ ] #2 farmband.json only (no code, knob, Andariel gate, andarielGateFromPlan or antidote field); go test -p 1 ./internal/plandata and the FarmBand tests of ./internal/bot pass
- [ ] #3 Live check: earned Sorceress Fire Ball arm, zero writes after start: deaths per 100 game minutes at clvl 15+ in Catacombs 1-3 below the 2026-12-18 base (live check)
<!-- AC:END -->
