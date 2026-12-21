---
id: TASK-1792
title: 'roadmanasupply: why the Sorceress runs out of mana potions on the Monastery road'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T04:04:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: low
ordinal: 753000
card: "roadmanasupply"
no_milestone: "follows dlgrad2"
branch: agent/roadmanasupply
lane: later
verified: U
result: "Diagnosis in the card text stands; the supply fix is card 1901 (pack buffer). Row route.manakitfit-sorc seeds 930-937 with the buffer: 30 block lines versus 37 without, 3 deaths versus 1, so AC 2 is NOT met (blocks remain from the broke start, more deaths at the Gate, 8 seeds). Lab only. docs/probes/pack-buffer-2026-12-05.md"
owns:
  - "docs/research/roadmanasupply.md"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: kept To Do. AC 1 done; AC 2 (row route.manakitfit-sorc clean) not met with packbuffer (TASK-1901 Done) and route.manaKitFit is now default-on (V ledger). The current Sorceress Act 1 death analysis is sordeath (TASK-75026, docs/probes/sorceress-deaths-2026-12-18.md); rerun the row on main after that work lands."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: with route.manaKitFit on, the Sorceress still hits `route guard: blocked monastery (0 mana potions < 1)` 50 times in 8 seeds (dlmana2 probe): she uses her single potion and the road closes until the next shop visit. Done when: the reason a clvl 16 hero carries one potion is known, what a played hero carries is written down, and the row below is clean.

Diagnosis from code and the first-pair logs (V: read from the Mac lab run job 20261204-194638-2ce43e-05740d, 8 seeds, knob 1 inert in the task guard so the floor read 3; the second-pair job ids were not recorded in the probe doc, U):
- Does the hero go back to town for mana? YES. internal/bot/kitgate.go raises a kit trip when mana potions fall below the build minimum (`town trip` reason `[kit: mana potions 0/2 ...]`, `[low on mana potions]`), and the visit buys kitManaFor = guard minimum + 1 (task.go). Per seed (8 seeds, 120 virtual minutes): 15 to 27 town trips, 5 to 21 of them with a mana reason; the Townsman bought Minor Mana Potions on 8 to 22 visits per seed (1 to 3 per visit, e.g. 2 potions for 320 gold with a Town Portal scroll).
- Why 0 potions on the road then? (1) Fixture: it starts with 0 gold and 1 potion, so the first visits are broke (21 'broke' visits over 8 seeds, 6 of them at gold 0); the hero must earn gold in the Stony Field first, then buys (max gold at a visit 1349 to 2970). (2) Between the trip trigger and the visit the guard line is printed every tick the hero is in the field, so most 'blocked' lines are the window between 'potion used' and 'next shop visit', not a missing trip. (3) The buffer is 1: the guard asks 1 at 35 max mana, the shop buys 2, and a Sorceress at 35 mana drinks 1 per fight or two.
- Mid-fight: no emergency town trip for mana. The 'emergency' flag is set only for healing ('0 healing potions'; 1 to 7 per seed). Out of mana mid-fight raises a normal `[low on mana potions]` trip (15 in the 8 seeds) that waits for the fight to end. The combat loop has no rest-for-mana or melee fallback that I found (U: grep only, no code read of the combat loop).
- Missing: a larger mana buffer for a hero whose pool is small (35 mana drains in one fight), buying more than the guard minimum when gold allows, and timing the kit trip before the guard line closes the road. What a played hero carries at clvl 16 (belt column of mana, a few extra in the pack): not measured, U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 diagnosis: why one mana potion at clvl 16, what a played hero carries
- [ ] #2 route.manakitfit-sorc seeds 930-937 with the default on: no 'blocked ... 0 mana potions < 1' lines and no extra deaths versus the dlmana2 knob-on arm (4 deaths)
<!-- AC:END -->

remaining: route.manakitfit-sorc seeds 930-937 with the default on: no 'blocked ... 0 mana potions < 1' lines a. (To Do 2026-12-17 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 12 days (limit 3), not in the merge queue; set In Progress when work restarts.)
