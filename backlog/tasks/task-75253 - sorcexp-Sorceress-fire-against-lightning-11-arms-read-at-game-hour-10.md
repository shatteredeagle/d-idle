---
id: TASK-75253
title: 'sorcexp: Sorceress fire against lightning, 11 arms, read at game hour 10'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:41:00Z'
labels:
  - ops
  - drill
  - lane-lab
dependencies:
  - TASK-75247
priority: medium
ordinal: 69144000
card: "sorcexp"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/lab-cards-2026-12-21
lane: next
verify: live
partial: true
partial_reason: "read 1 of cells A and B done, cell C and read 2 pending"
verified: U
controls: "1 claim: which Sorceress build (fire or lightning) lives with low life lost per kill on one tip; label Earned. 2 event: arm reaches game hour 10 (else VOID, rerun). 3 entry: fresh Sorceress, row start, no setup writes. 4 gear and supply: as the row; nothing from setup. 5 seeds: same 4 fresh seeds per cell (3 in C), registered for both rows before start, independent n. 6 code: one pin of main containing crowdtrip, same bot_sha256 and d2d build in all arms; only the cell factor differs (C: two drink knobs). 7 clock: row budget in virtual minutes, wall cap VOID only, at most 4 slots, no arm baseline knobs. 8 judge: runner verdict from the committed rows, no hand stop. 9 can fail: the decision rule has an UNCLEAR outcome and void arms are replaced once. 10 rule: written in the description before the run."
result: "READ 1 DONE for cells A and B (cell C not started: held by load, starts when wave 1 arms end), read 2 running; UNCLEAR by the fixed rule (no verdict word beyond that). Pin origin/main ca943f4844 (crowdtrip in), tree nightSX, effcfg --app hash e328955b7c52, engine d2d.line20261209-e882f88b-linuxbuild, no arm baseline knobs, D2BOT_PPROF_HTTP=1, nice 19, seeds 3009 3010 3011 6199 (registered by number) plus replacement seed 6200. Definitions (R3 pre.py parse): life lost per kill = sum of minute-line lifeLost over minute age 300..600 / (kills at age 600 minus kills at age 300); potions bought per vh = 'shop: bought' lines Healing/Mana, Town Portal not Tome, age 300..600 / 5; age = game minute-line age. LIFE LOST PER KILL (clvl h10, kills 5-10, healing bought per vh): A fire row level.fresh-andariel-sorc-b: 3009 0.42 (13, 2892, 0.0); 3010 0.82 (13, 2484, 4.2); 3011 0.34 (13, 2756, 0.2); 6199 0.32 (13, 2623, 0.2): 4 of 4 full reads at or under 1.0. B lightning row level.fresh-andariel-sorc-b-recert: 3009 1.65 (15, 3674, 23.6); 3011 2.63 (15, 2897, 32.0); 6199 1.75 (15, 3430, 26.2); 6200 2.51 (15, 2641, 24.0, unpaired replacement): 2 of 4 at or above 1.8, 0 at or under 1.0; seed 3010 VOID (SXB3010 paused at age 367, read 5.79 on 521 kills withdrawn). PAUSE REGISTER: only SXB3010 paused ('paused after too many deaths', 8 deaths in the last hour, death.go:202, no bot.deathPauseResumeMin because the freeze dropped it): wall 23:01:02 game age 367 deaths 9 kills 3348, before age 600, stopped and replaced once by SXB6200 on the coordinator's word; the other seven arms had no pause at game age 976-2252. VALIDITY (journal engage-attack lines after vt 120): A Fire Bolt 81.5-88.3%, Fire Ball 8.9-16.5%, melee Attack 0.5-0.8% except A3011 2.4% (0.4 over the 2% line: observation, not a void, decision-neutral); B Charged Bolt 36.5-56.1% then Nova 9.9-23.4% from clvl 12, Fire Bolt 8.6-19.3%, melee 6.2-8.6%. Cell C rule input: A healing bought per vh 0.0 / 4.2 / 0.2 / 0.2 (all under 5); C not run yet. Counts against the fixed rule text: A >= 3 of 4 at or under 1.0 holds (4); B >= 3 of 4 at or above 1.8 does not (2); A at or above 1.8: 0; B at or under 1.0: 0. Not verified live beyond this: read 2 (per attempt at clvl 18 or more, lowest boss life and end cause, kills with intervals) and cell C come later; arms run on to a kill or 4000 vmin. Numbers are from the live bot.log files of the arm dirs under ~/.cache/andyrecert/night-2026-12-18-L/SX<cell><seed>; script sx_read.py/sx_pause.py in ~/.cache/andyrecert/scratch."
owns:
  - "docs/probes/sorcexp-2026-12-20.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 7.2, owner approved the experiment 2026-12-20. Cost: 11 arms, about 8 arm wall hours to read 1, about 35 to the end; at most 4 slots at once. Read 2 (information): arms run on to the row budget; per attempt at clvl 18 or more, lowest boss life and end cause; kills with intervals, decide nothing. Decision rule, fixed before the run: BUILD CONFIRMED = at least 3 of 4 arms in A at or under 1.0 life lost per kill AND at least 3 of 4 in B at or above 1.8 (historic 0.35 to 0.59 and 2.11 to 4.77). NOT THE BUILD = at least 3 of 4 in A at or above 1.8; then the old fire result was the pin or the seeds, the build question closes and pace and supply questions open. LIGHTNING FIXED ON THE TIP = at least 3 of 4 in B at or under 1.0; keep lightning and run a recert group. Anything else is unclear, reported as such; the only follow-up is 4 more arms in the unclear cell. Cell C: the drink row is a cost lever if C's healing purchases are at least 15 per vh while A's stay under 5; it is a damage cause only if C's life lost per kill is at or above 1.8. It cannot decide kills or why lightning degrades at clvl 11 to 15. Seeds: 3009 to 3011 are registered for the fire row and unused; lane-lab says whether the same numbers can be registered on the recert row, else 4 new numbers on both. D2BOT_PPROF_HTTP=1 on all arms or none. The pin is chosen by lane-lab when slots are free. Depends on panel2 for read 1 (a hand read with the same definitions is acceptable if panel2 is late). result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cells: A fire (row level.fresh-andariel-sorc-b) 4 arms; B lightning (the tip's lightning_nova profile, row level.fresh-andariel-sorc-b-recert) 4 arms; C fire plus combat.drinkLifePct 75 and combat.drinkManaPct 65, 3 arms. Same tip pin (contains crowdtrip), same 4 seeds in A and B and 3 of them in C, registered for both rows before the start so runs label Earned. No arm baseline knobs
- [ ] #2 Validity per arm: A and C show Fire Bolt and Fire Ball with melee under 2 percent of attacks; B shows Charged Bolt and, from clvl 12, Nova; a failing arm is void and replaced once
- [ ] #3 Read 1 at game hour 10 of every arm: life lost per kill in hours 5 to 10 (primary), healing potions bought per vh (secondary), by the panel2 command
- [ ] #4 Verdict written with the fixed decision rule (BUILD CONFIRMED, NOT THE BUILD, LIGHTNING FIXED ON THE TIP, else unclear; cell C rule); at most 4 concurrent arm slots, two waves
<!-- AC:END -->
