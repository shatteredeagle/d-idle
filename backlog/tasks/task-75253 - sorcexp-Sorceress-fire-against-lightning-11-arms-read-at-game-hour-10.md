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
result: "CLOSED UNCLEAR by the fixed rule (owner, 2026-12-21: the 4 extra lightning arms are not run). Not verified on a merged build beyond Unverified lab arms; all arms writes after start: 0. Read 1 (life lost per kill, game hours 5 to 10; heal potions bought per vh): A fire (pin ca943f4844): 3009 0.42 (heal 0.0), 3010 0.82 (4.2), 3011 0.34 (0.2), 6199 0.32 (0.2); end: 3009 VOID, 3010 VOID, 3011 RED, 6199 VOID, clvl 20-21, 0 Andariel attempts, 0 pauses. B lightning: 3009 1.65 (23.6), 3010 5.79 (16.8, only 521 kills, ended without results, 1 pause), 3011 2.63 (32.0), 6199 1.75 (26.2), 6200 2.51 (24.0); end: 3009 RED, 3011 VOID, 6199 GREEN (killed Andariel at age 1963, clvl 19), 6200 RED (1 pause); first Andariel attempt at age 783, 949, 844, 578. C fire + drink knobs (ca943f4844): 3009 0.61 (2.6), 3010 0.42 (1.2), 3011 0.76 (5.4); end: VOID, RED, VOID, 0 attempts, 0 pauses. F combined (f92f808147): read 1 not reached (paused before 600, kills 0 in hours 5 to 10), VOID, clvl 12 and 9, 1 pause each, no replacement. G manafull-only (6f99bf3b63): 3009 0.56 (0.2), 3010 0.92 (5.8), 3011 0.41 (0.4), 6199 0.31 (0.6); end: 3009 VOID, 3011 VOID, 3010 ended, 6199 still running; 0 attempts, 0 pauses. H manafull+navmerc: 3009 0.87 (2.6), 3010 0.45 (0.0), 3011 0.33 (1.0), 6199 0.42 (0.0); still running, 0 pauses so far. Rule: A 4 of 4 at or under 1.0 and B 3 of 5 at or above 1.8 (B3010 on 521 kills; B 1.65 and 1.75 under 1.8): neither BUILD CONFIRMED nor NOT THE BUILD nor LIGHTNING FIXED fits, so UNCLEAR. Cell C rule: C heal purchases 1.2 to 5.4 per vh, under 15, so the drink row is not a cost lever. J arms (manafull+navmerc+beltrepair, pin 8ef1cdebb6) running; probe doc through a worker brief after they read."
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
