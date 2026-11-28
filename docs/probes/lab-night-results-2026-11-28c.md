# Lab night results 2026-11-28, part c: head-of-main reruns

> status: current (lab operator labops3, no task card; docs and scenario data, lab slots only, no live game). Continues `lab-night-results-2026-11-28b.md`. Consumer: the coordinator (flip lines, none new), cards navbarracks (TASK-1102), summonerstall (TASK-1104), townnight (TASK-1108), drilldrivers (TASK-1127), zone5 (TASK-1129), evid1 (TASK-1118), cls1 (TASK-1111), cls2 (TASK-1109), and the four cards opened here: zonek (TASK-1135), missilekind (TASK-1136), amazonbow (TASK-1137), auraoffclass (TASK-1139).

Tags: V = read in a run's `results.json`, bot log, journal or ledger under `provingground-out/` of the labops3 lab checkout (run directory named in each row), in the A/B logs under the work directory `d2d-lab/labops3-zm` on the worker host, or in the code named; S = from a scenario note or an older doc; U = unverified.

Every Proving Ground setup is CHEATED (level, position, items, quest words by debug verbs) unless the row says "zero setup writes": the rows test mechanics, never balance or parity. All runs used hidden lab slots through `tools/provingground/run.sh` or `tools/survival/abq.sh` under `tools/agentrun.sh labops3`, nice 19, with `D2D_SLOTS=12` (the pool ceiling; the user gave free capacity for this night).

Classes of a non-GREEN row: (a) product bug, (b) stale or wrong scenario expectation, (c) harness or setup, (f) fork (the lab d2d), (d) expected RED.

## Bot under test

| batch | wall start (EST) | bot | how known |
|---|---|---|---|
| 1 (nav, act2, combat, necro, evid, points, class levelling, zone A/B) | 05:11 to 05:30 | main `88afb1633` (adds fix14, evid1, savesafe to the head part b tested) | V `prov.bot_commit` in every result; A/B logs say `d2bot start version=88afb16` |
| 2 (controls and reruns after fix8b) | from 05:47 | main `5eec412f7` merged as `cf50b482e` (adds fix8b) | V `prov.bot_commit` |

drv2 (the drill drivers, TASK-1127) was not on main during this night (V `git branch -a`: only `agent/drv2`), so the combat and necro rows repeat part b on a newer main and are not a test of that fix.

Host load: 13 to 45 during batch 1 (this operator's 15 instances plus other agents' gates). Lockstep keeps the verdicts independent of the load except for wall-second triggers (board rows; none in batch 1).

## Batch 1 table

| scenario | class/seed | result | vs part b | class | evidence (V unless tagged), run dir |
|---|---|---|---|---|---|
| nav.barracks-return, 4 arms (off, grid, gridwarp, all) | Paladin 11, 3 | RED x8 | same | a, and c for the warp cell, see below | 284 log lines per run, the hero never leaves the warp cell; `k3-051232` |
| drill.act2.shaft.stepexec | Paladin 11 | GREEN | GREEN | - | 60 virtual min, 199 s wall; `20261128-052012` |
| drill.act2.cube.stepexec | Paladin 11 | GREEN | GREEN | - | 45 virtual min; same dir |
| drill.act2.summoner.stepexec | Paladin 11 | RED | part b: three shapes on three builds | a or f, U | the same verdict as part b batch 5 after 90 virtual min (1515 s wall): `quest_bits record 13 set 0x0001, got 0x2006`. `Kill The Summoner`, `Touch the Summoner's journal`, `interact done, but post [quest_state(summoner,done)] not observed after 4 looks`, `town: no town portal available`, `parked summoner/kill_summoner`. No auto-finish and no campaign stall this time; after the park the hero sweeps the Canyon of the Magi (12336 x `roam: done`, 33852 log lines). U which side is wrong (the scenario's bit 0, the bot's read of the word, or the fork's word after the journal); TASK-1104 for the credit, TASK-1103 for the sweep; same dir |
| combat.whirlwind-clears.control | Barbarian 11 | GREEN | same | - | `20261128-051250` |
| combat.whirlwind-clears | Barbarian 11 | RED | same | a | 0 `combat move`, 0 `move shadow`; kills by Attack 42, Double Swing 47, Bash 9 (the same counts as part b); TASK-1127 |
| combat.hold-interruptible | Paladin 11 | RED | same | b | only `^combat potion` fails; kills Attack 74, Zeal 25; `20261128-051350` |
| combat.hammer-in-pack, .control | Paladin 11 | BLOCKED x2 | same | c | `build paladin_hammerdin_guide at clvl 24: main attack Blessed Hammer gets no point from the plan (banked: 0 skill points)` |
| combat.teleport-reposition | Sorceress 11 | RED | same | b | no `use=escape` leg; `20261128-051505` |
| combat.point-spell-hits, .druid | Sorceress 11, Druid 11 | GREEN, GREEN | same | - | `20261128-051505`, `-052141` |
| combat.corpse-explodes | Necromancer 11 | RED | same | a | 0 `combat corpse-explosion`; kills Attack 69, Teeth 13, Amplify Damage 1; TASK-1127; `20261128-051605` |
| combat.army-holds.control | Necromancer 11 | GREEN | same | - | same dir |
| combat.army-holds, combat.pets-hold | Necromancer 11, Druid 11 | RED, RED | same | b, U | stance line present (`kind=behindArmy casts=6 in_place=4`), 0 `combat minion` lines; `20261128-051605`, `-052141` |
| combat.traps-stand | Assassin 11 | RED | same | a | 0 `combat trap`; kills Attack 59, Fire Trauma 18; TASK-1127; `20261128-052034` |
| necro.upkeep-pack | Necromancer 11 | GREEN | same | - | `20261128-051605` |
| necro.revive-after-death | Necromancer 11 | RED | same status, a real run now | a, U | 10 virtual min (72 s wall; part b: 9 s): summons Raise Skeleton 17, Raise Skeletal Mage 7, Clay Golem 1, no Revive cast; no card |
| necro.corpse-ce1, ce5 | Necromancer 11, 12, 13 | RED x6 | same | a | `minions 1` (the setup golem) in all six; seed 11 ce5: 85 kills, 0 summon lines; TASK-1127; `20261128-052254`, `-052346`, `-052438` |
| evid.threat-dodge | Paladin 11, Sorceress 11 | GREEN, GREEN | first run | - | 5 and 7 `combat evidence rule=threatDodge outcome=kill-shooter` lines (`missiles=0 shooters=1`); no `dodge` or `no-room` outcome seen; `20261128-051306`, `-051534` |
| evid.portal-guard | both | GREEN, GREEN | first run | - | one `rule=portalGuard outcome=allowed` line each; no `refused` outcome seen |
| evid.checkpoint-idle | both | GREEN, GREEN | first run | - | `checkpoint idle why=area not in the checkpoint table` |
| evid.stand-ok.control | both | GREEN, GREEN | first run | - | 0 evidence lines, as wanted |
| evid.stand-ok | both | RED, RED | first run | b | 0 `rule=standOK` lines and 0 `never in range` lines in the arm AND in the control (65 and 75 kills each): the case did not arise, which the scenario note calls "not exercised, not a fail of the rule". The setup (six Fallen beside a clvl 30 hero) does not make a stander |
| evid.missile-dodge | both | RED, RED | first run | b and c | 0 evidence lines, 0 `sidestepping missile` lines, and the banked clvl 30 hero dies to the Gloams (2 and 3 deaths, `maxLife=55` and `40`). The journal shows a non-empty `debug missiles` reply in 6 of 2532 reads (Paladin) and 12 of 1508 (Sorceress), so missiles were listed and none counted as dangerous: by the scenario's own note this disproves the kind match for `willowisp1` (U which name the bolt has) |
| evid.checkpoint-cast | both | RED, RED | first run | c | never `to=set`: `checkpoint idle why=hostiles near` 9 and 4 times, then `life under the cast line`, then death by a Black Rogue (`maxLife=55` and `40`) |
| `d2scenario smoke` | all | pass | - | - | `smoke: static 289 scenarios, prep 4, ledger 4, blocked 0` |
| points.amazon-bow-normal30-lands-at-30, points.amazon-javelin-normal30-lands-at-30 | Amazon 11 | GREEN, GREEN | first run | - | `20261128-052027` |
| points.assassin-fireblast-normal30-lands-at-30, points.assassin-sentry-endgame90-lands-at-30 | Assassin 11 | GREEN, GREEN | first run | - | `20261128-052153` |
| points.barbarian-frenzy-lands-at-30, points.druid-fire-lands-at-30 | Barbarian 11, Druid 11 | GREEN, GREEN | first run | - | `20261128-052336`, `-052439` |

### nav.barracks-return: what the full output says

All eight runs are the same 284 lines (V, seed 11 off arm read whole):

1. `d2dworld: arrived in level 28: 0 adjacent entries, 1 levels not linked yet (pending 1, ... known 63000 of 63000 cells)`, then `link wait over after 0s, 0 polls ... linked [27]`.
2. `nav no usable gate from=28 to=27 exits=1 adjacent=0 borderCells=0 unproven=131 pending=1 cands=0 known=63000 fullyKnown=true badTTL=true`. So the nf1 fix (plan every frontier cell) had 131 unproven cells and still no candidate.
3. `exit to Outer Cloister: nav: no exit to that level: level 27 from 28 (nothing new since the last search)`, failsafe ladder steps 1 and 2, then `Failsafe: resetting in town`.
4. Every town portal click is dropped on that cell: `d2d portal: click without a portal ... portalObjNear=0 portalObjAny=0 sourceSpent=False`, three tries per attempt, every attempt, to the end of the run.
5. The `status` lines read `x=190 y=320` from the first to the last (`stuckFor` grows to 630 s): the hero never takes one step.

New in this part, two controls:

- In the same level a town portal DOES open from the plain goto cell (V `evid.checkpoint-cast` with the played hero, batch 2: `checkpoint from=none to=set`, the scroll count falls 7 to 5, the hero walks and fights there). So the frozen hero and the dropped portal click belong to the warp cell of this scenario (`pre.warp` 38 64 = subtiles 190,320): a setup fault of its own (the U the card carries: "whether warp 38 64 lies inside the real 63000 cell grid").
- The control row `nav.barracks-return.goto` (same scenario, no warp; added here) is RED too on seeds 11 and 3 (batch 2), and its log separates the two faults (V seed 11, `20261128-055106`): the hero moves and fights, opens a portal, shops, comes back through the portal, and the planner again says `nav no usable gate from=28 to=27 exits=1 adjacent=0 borderCells=0 unproven=131 pending=1 cands=0 known=63000 fullyKnown=true`, the same numbers as on the warp cell. After the failsafe reset the hero WALKS the whole road from town (Blood Moor, Cold Plains, Stony Field, Underground Passage, Dark Wood, Black Marsh, Tamoe Highland, Monastery Gate, `nav exit to=27`) and the 10 virtual minutes end before the Outer Cloister.

So the product fault of TASK-1102 stands without the warp cell: a hero who stands in the Barracks with the whole grid known has no exit to level 27 (`0 adjacent entries, 1 levels not linked yet (pending 1) ... linked [27]`), with `nav.warpRead` on as well (gridwarp and all arms RED, part b counted 18 warp trigger reads per run). nf1 did not change that in the lab (`unproven=131 cands=0` after it). Class a; U whether the lab d2d lists the stairs up of level 28 at all before the hero has walked them once (that would make it class f).

## Zone model A/B for zone5 (docs/survival/zonemodel.md section 8 checklist)

Setup of holdout 5 section 1: Sorceress (`AB_CLASS=4`), clvl 12, 500 gold, wand, played profile, speed 3, horizon 1.5 virtual hours; `tools/survival/abq.sh 1.5 legacy:S margin:S ...` in the work directory `d2d-lab/labops3-zm`, bot built from main `88afb1633`, lab d2d = the binary the scenario runs use. The only difference between the arms is `bot.zoneModel` (0 and 1). Heroes: `SaHero-<seed>`, CHEATED setup before the start (declared, see `docs/probes/test-characters.md`), `writes after start: 0` in every finished log (V). Relative A/B only.

Step 2 asked for seeds 331, 333, 335. With the capacity free, five more fresh seeds (337, 339, 341, 343, 347) ran as a second wave, so the report has the eight pairs of the gate size; it is still a screen (one host, one night).

`abreport -base legacy -arm margin -death-slack 1 -chicken-slack 1 -xp-floor 0.95 -horizon 90` (V, the command of step 3, exit 1):

| seed | arm | deaths | chickens | merc deaths | potions | gold | xp at 30 | xp at 60 | xp at the last common minute |
|---|---|---|---|---|---|---|---|---|---|
| 331 | legacy | 0 | 1 | 5 | 43 | -325 | 2188 | 2254 | 3325 (min 86) |
| 331 | margin | 0 | 1 | 5 | 53 | 1316 | 2258 | 2571 | 3400 (min 87) |
| 333 | legacy | 0 | 1 | 5 | 32 | 847 | 2172 | 2466 | 4827 (min 88) |
| 333 | margin | 0 | 3 | 5 | 41 | -326 | 1738 | 2504 | 2760 (min 89) |
| 335 | legacy | 0 | 1 | 4 | 69 | 3246 | 1310 | 3645 | 11775 (min 88) |
| 335 | margin | 0 | 0 | 5 | 48 | 1051 | 636 | 1532 | 2870 (min 88) |
| 337 | legacy | 0 | 0 | 5 | 46 | -63 | 2679 | 6066 | 9362 (min 88) |
| 337 | margin | 0 | 0 | 3 | 37 | 2584 | 2978 | 3648 | 4945 (min 88) |
| 339 | legacy | 0 | 2 | 3 | 47 | -145 | 1663 | 2875 | 3702 (min 88) |
| 339 | margin | 0 | 0 | 5 | 41 | 2340 | 356 | 896 | 1891 (min 88) |
| 341 | legacy | 0 | 2 | 5 | 53 | -340 | 2321 | 7839 | 10387 (min 89) |
| 341 | margin | 0 | 0 | 1 | 39 | 2734 | 1050 | 1898 | 2459 (min 88) |
| 343 | legacy | 0 | 1 | 5 | 53 | 998 | 304 | 3886 | 10413 (min 87) |
| 343 | margin | 0 | 1 | 5 | 39 | 1202 | 298 | 352 | 910 (min 87) |
| 347 | legacy | 0 | 0 | 4 | 49 | -320 | 1899 | 6751 | 8697 (min 87) |
| 347 | margin | 0 | 1 | 5 | 24 | -162 | 1726 | 1932 | 2903 (min 88) |

Verdict line: `FAIL (XP at 90 min is below the floor with the 95 percent interval (ratio 0.355))`; difference margin minus legacy per seed: mean -5018, sd 3554, 95 percent interval -7989 to -2047, 8 pairs (the runs end at virtual minute 86 to 89, so the report compares at the last common minute line). With the first three seeds alone (the checklist as written) the report said INCONCLUSIVE at ratio 0.453 (interval -15284 to 8018). Deaths: 0 in all 16 runs. Chickens pooled: legacy 8, margin 6.

Minutes per area over the 8 pairs (V the report's intake table, minutes in brackets there): Cold Plains legacy 138, margin 336; Stony Field 180 and 74; Dark Wood 50 and 0; Black Marsh 18 and 0; Underground Passage 57 and 15; Burial Grounds 0 and 90; town 86 and 79.

Checklist step 4, margin arm:

| seed | first `zone choice:` | choices | of them Burial Grounds, Crypt or Mausoleum | `k parts:` lines | with `hero 3.00` | with `zone 3.00` | `merc_left_dead` margin | `merc_left_dead` legacy |
|---|---|---|---|---|---|---|---|---|
| 331 | Dark Wood | 20 | 1 | 19 | 18 | 0 | 13 | 19 |
| 333 | Dark Wood | 17 | 7 | 16 | 14 | 0 | 10 | 9 |
| 335 | Dark Wood | 30 | 4 | 29 | 28 | 0 | 23 | 1 |
| 337 | Dark Wood | 12 | 3 | 11 | 10 | 0 | 3 | 5 |
| 339 | Dark Wood | 21 | 2 | 20 | 20 | 0 | 12 | 20 |
| 341 | Dark Wood | 31 | 0 | 30 | 27 | 0 | 0 | 7 |
| 343 | Dark Wood | 12 | 4 | 10 | 10 | 0 | 7 | 3 |
| 347 | Dark Wood | 19 | 6 | 18 | 18 | 0 | 14 | 1 |

`writes after start: 0` in every finished log (V).

Reading:

1. The zone5 rule does what its card says: the first pick is a field (Dark Wood) on 8 of 8 seeds, never a graveyard (holdout 5: a graveyard first on every seed).
2. It does not turn the caster result: the margin arm earns 0.355 of the legacy XP and the interval is wholly below zero. No arm died, so this is an earning failure, not a survival one.
3. Which factor is pinned (the question the zone5 diagnostic was added for): the HERO part. 145 of 153 `k parts:` lines read `hero 3.00`, none reads `zone 3.00`. Seed 331 shows the path (V): first line `Dark Wood margin 1.8 k 1.00 xp/min 376`, second `Cold Plains ... k 2.35 ... k parts: zone 1.00 hero 2.35 ... not Stony Field: too_poor`, third `k 3.00 ... xp/min 13 ... not Cave Level 1: margin_low ... not Stony Field: margin_low`. With k at the clamp every field past the Cold Plains reads `margin_low` or `too_poor`, so the margin arm stays in the Cold Plains (336 minutes against 138) while legacy walks on to the Stony Field, the Dark Wood and the Underground Passage, where the XP is.
4. The graveyards are still picked after the first choice (27 of 162 choices; seed 333: Burial Grounds 5, Crypt 2), so the supply cap alone does not keep the caster out of them once k is at the clamp.
5. `zone revive: merc_left_dead`: margin 82, legacy 65 over the eight seeds, very uneven per seed (335: 23 against 1; 339: 12 against 20). No reading from this.

New card zonek (TASK-1135). `bot.zoneModel` stays dark: its criteria text is "A/B harness passes".

## Class levelling smoke (cls1, cls2): fresh heroes, zero setup writes

`run.sh -id druid.level-1-30,barbarian.level-1-30,amazon.level-1-30,assassin.level-1-30 -parallel 4` (budget 700 virtual min each). The earned-act2 and the 3 hour kit rows were not started (the brief: smoke tier first).

| scenario | class/seed | result | virtual min run | clvl at the end | deaths | kills by | invariant lines (top) | run dir |
|---|---|---|---|---|---|---|---|---|
| amazon.level-1-30 | Amazon 11 | RED | 700 of 700 (3966 s wall) | 10 (wanted 30) | 1 | Attack 3705 of 3705 | economy-stall 285, town-thrash 155, field-entry-no-kit 142 | `20261128-052533` |
| druid.level-1-30 | Druid 11 | RED | 700 of 700 (4732 s wall) | 14 (wanted 30) | 2 (Flame Widow, Misshapen, Underground Passage) | Firestorm 2775, Attack 2373, Eruption 363 | town-thrash 148, field-entry-no-kit 86 | same dir |
| barbarian.level-1-30 | Barbarian 11 | no verdict (stopped by the operator at 06:50 for the 07:00 limit) | 617 of 700 | 14 | 0 | Attack 3180, Double Swing 1048, Bash 598 (at minute 590) | aura-off 314, town-thrash 224, field-entry-no-kit 34 | same dir (bot log only) |
| assassin.level-1-30 | Assassin 11 | no verdict (stopped by the operator at 06:50) | 584 of 700 | 16 | 0 | Fire Trauma 3952, Attack 1163, Wake of Fire Sentry 260 (at minute 570) | town-thrash 152, field-entry-no-kit 20 | same dir (bot log only) |

All four are fresh heroes (`tags: EARNED`, `writes after start: 0`), first run of these rows on the lab. The class resolution works for all four (V `class-aware start`: `levelerBuild` amazon_bow_normal30, assassin_fireblast_normal30, barbarian_melee_normal30, druid_fire_normal30; no fallback to another class).

Amazon (class a, card amazonbow, TASK-1137): `worn at zone entry` reads `4:1/47 5:2/328` (javelin and buckler) for the first 42 zone entries and only the buckler afterwards (`gear risk: medium (no weapon equipped (yours to equip))`); the points go to Fire Arrow 8, Magic Arrow 1, Multiple Shot 1 and no bow is ever worn; the loot lines skip Short Bows for `no room` (35 lines); gold 31 at the end; 346 of 700 minutes in the Blood Moor.

Reading for the cards cls1 and cls2:

1. No class reaches the level line: clvl 10 to 16 after 580 to 700 virtual minutes (the Druid: clvl 6, 8, 10, 12, 13, 14 at minutes 100 to 600; the Assassin 7, 10, 11, 14, 15 at 100 to 500). Three of the four fight with a class skill and die 0 to 2 times, so the smoke question (does a fresh hero of the class play at all) is answered yes for Druid, Barbarian and Assassin, no for the Amazon. Whether clvl 30 in 700 virtual minutes is the right line for these builds is the card owners' call (U: no Paladin or Sorceress run of the same shape was made this night to compare); the rows are RED as written.
2. Where the minutes go (V minute lines by area): Druid Blood Moor 148, Stony Field 136, Cold Plains 113, town 101; Barbarian Stony Field 132, Underground Passage 105, town 96; Assassin Stony Field 104, Cold Plains 89, Black Marsh 57, town 56. `town-thrash` (17 or more field entries an hour) fires in every run.
3. Barbarian: 314 `invariant aura-off` lines for a class without auras: card auraoffclass (TASK-1139).
4. The 3 hour kit rows and the earned-act2 rows were not started.

## Batch 2 table

Bot: main `5eec412f7` (adds fix8b), V one `bot_sha256` `009bc63ea8...` in every ledger row; the rows name `cf50b482e`, `50a8fc82c`, `71ec0a351`, `aca4c89a4` or `dc12dbc47`, local commits of this branch (the merge, scenario data, docs) with the same bot sources. Batch 1 was `250fceceb0...`. `writes_after_start` is 0 in every ledger row of both batches (V).

| scenario | class/seed | result | vs earlier | class | evidence (V unless tagged), run dir |
|---|---|---|---|---|---|
| evid.checkpoint-cast (played hero, scenario change here) | Paladin 11 | GREEN | batch 1 RED (c) | - | `checkpoint from=none to=set` after the first fight; idle reasons seen before and after: `hostiles near`, `cast gap`, `far from the entry`, `checkpoint already set here`; no death; `20261128-053049` |
| evid.checkpoint-cast (played hero) | Sorceress 11 | RED | batch 1 RED (c) | b | no death now, and still no cast in 6 virtual min: `hostiles near` 2, `cast gap` 1 (0 hostiles), `life under the cast line` 1 (11 hostiles), 51 x `out of mana`. The start cell of the goto is crowded; the budget is too short for this class; `20261128-054044` |
| evid.missile-dodge (played hero) | Paladin 11, Sorceress 11 | RED, RED | batch 1 RED | a, U | no death now (73 and 66 kills, 3 Gloams killed) and still 0 evidence and 0 `sidestepping missile` lines; non-empty `debug missiles` replies in 15 of 3037 reads (Paladin). Card missilekind (TASK-1136); `20261128-053049`, `-054044` |
| nav.barracks-return.goto (control, added here) | Paladin 11, 3 | RED, RED | new | a | see the barracks section; `20261128-055106`, `-055239` |
| nav.barracks-return (knobs off, fix8b) | Paladin 11 | RED | same | a and c | `20261128-055106` |
| act1.wp.dark-wood, act1.wp.dark-wood.layout | Paladin 11 | GREEN, GREEN | same | - | `20261128-055728` |
| act1.wp.dark-wood, act1.wp.dark-wood.layout | Sorceress 3 | RED, RED | same status, new wording | c | fix8b removed the `route_closed` refusal; the banked Sorceress still never reaches the step (663 x `out of mana`, 83 kills in 15 virtual min, last minute line in town with `mana=0 packMP=0`); `20261128-055353` |
| town.plan belt-refill-from-pack, sell-keeps-need, scroll-hoard, broke-after-bank (`town.plan` 4) | Paladin 11, Sorceress 3 | GREEN x8 | GREEN x8 (part b, two builds) | - | third bot build; `20261128-054751`, `-055939` |
| town.plan.malus-errand-gold (`town.plan` 4) | Paladin 11 | RED | same | c | `refused (route_closed) ... route guard (life N needed for the underground_passage road (max life N))`, parked after 3 tries; TASK-1108; `20261128-054751` |
| town.plan.short-gold-handover (`town.plan` 5) | Paladin 11, Sorceress 3 | GREEN, GREEN | GREEN | - | `20261128-060511`, `-061214` |
| town.plan.one-visit (`town.plan` 5) | Paladin 11, Sorceress 3 | RED, RED | same | c, U | unchanged: `route leaves out chore shop (no preset position for shop)`, the same for stash, bank, withdraw, beltbuy, ammo, then `route kept the list`, 6 visits; TASK-1108 |
| board.sm.restart-mid-chain | Sorceress 3 | GREEN | GREEN 3 of 3 (part b) | - | 90 virtual min, 1215 s wall; `20261128-055932` |
| board.park.persist-restart | Sorceress 3 | RED | GREEN 7 of 7 (part b) | c | the restart (420 WALL seconds) came before the park: the start gate waited for the recovery from 06:07:10 to 06:13:38 (host load 25 to 30), `starting chunk` at 06:13:46, restart at 06:14:06, second `starting chunk` at 06:14:18, `parked ... gave up after 3 tries ... tower guard (0 mana potions < 2 (caster))` at 06:15:16, `blocked` to the end. The park itself and the end state pass; the only failing assertion is "started at most once". Part b parked 272 to 321 wall seconds after the start. A wall-second trigger again (TASK-1106 AC 2). Rerun at load 20 below; `20261128-055932` |
| board.hold.restock | Sorceress 3 | RED | same | b, U | no `hold needs_potions` line; the chunk parks `gave_up` twice on the tower guard |
| board.hold.restock-stash-gold | Sorceress 3 | RED | same | U | `parked forgotten_tower/countess ... gave up after 3 tries` twice |
| board.retry.runs-a-step | Sorceress 3 | RED | same | b, U | no `^quest board: step` line after virtual minute 3 |
| board.park.persist-restart (rerun at host load 20) | Sorceress 3 | GREEN | RED 35 minutes earlier (c) | - | `starting chunk` at 06:39:13 (321 wall seconds after the bot start), `parked` at 06:40:24 (392 s), restart at 420 s, then `forgotten_tower/countess parked: The Forgotten Tower is stuck` and no second `starting chunk`; 904 s wall. The park came 28 s before the restart: on this build the start gate waits 5 to 6.5 wall minutes for the recovery, so `restart_at_s` 420 is marginal now (proposal, not changed here: 600, or the state-tied trigger of TASK-1106 AC 2); `20261128-063350` |
| board.sm.restart-mid-chain, board.sm.stop-cascades | Paladin 11 | GREEN, GREEN | GREEN | - | 499 s and 386 s wall; `20261128-063439` |
| board.hold.restock | Paladin 11 | RED | same | b, U | no `hold needs_potions` line; same dir |
| board.hold.restock-stash-gold | Paladin 11 | RED | same | U | `stash 6641`, wanted at most 4999 (the same number as part b) |
| board.retry.runs-a-step | Paladin 11 | RED | same | b, U | no `^quest board: step` line after virtual minute 3 |
| cain.chain | Paladin 11 | GREEN | GREEN 6 of 6 (part b) | - | 80 virtual min, 844 s wall, 0 `cancelled, nothing clicked`, 0 `portal retry`; `20261128-061644` |
| cain.scroll.stepexec, cain.read.stepexec, drill.act2.assemble.stepexec | Paladin 11 | GREEN x3 | GREEN | - | `20261128-063049` |
| combat.point-spell-hits | Sorceress 11 | GREEN x2 | GREEN | - | fix8b build; `20261128-064730`, `-064856` |
| combat.teleport-reposition | Sorceress 11 | RED x2 | same | b | no `use=escape` leg on the fix8b build either |

## Dark-ledger verdicts

Criteria text from `data/darklaunch/<knob>.json`. No row changes its verdict against part b in a way that gives a new flip line.

| row | criteria | evidence of this part | verdict |
|---|---|---|---|
| `bot.zoneModel` | A/B harness passes | 8 Sorceress pairs: FAIL on XP (ratio 0.355) | NOT met; card zonek (TASK-1135) |
| `quests.boardSM` | Restart drill green with boardSM 1 (a park survives); scenario/drill green | on the fix8b build: board.sm.restart-mid-chain GREEN on Sorceress 3 and Paladin 11, board.sm.stop-cascades GREEN on Paladin 11, board.park.persist-restart Sorceress 3 RED once (the restart came before the park, a wall-second trigger under load) and GREEN in the rerun (`20261128-055932`, `-063350`, `-063439`) | MET as in part b with its four caveats, and a fifth: the park drill passed 1 of 2 on this build because its restart time is in wall seconds and the recovery before the chunk is slower now |
| `town.plan` stage 4 | stage scenario set green (owner looks before stages 3 to 5, ADR 0028) | the four stage 4 scenarios GREEN on both classes on a third bot build (`20261128-054751`, `-055939`) | MET as in part b, same line; the owner's look comes first |
| `town.plan` stage 5 | stage scenario set green | short-gold-handover GREEN x2, one-visit RED x2 | NOT met |
| `quests.stepExec` | four scenarios green 2 of 3 each | cain.scroll.stepexec, cain.read.stepexec, drill.act2.assemble.stepexec GREEN once more on the fix8b build (`20261128-063049`; part b: 3 of 3 each); drill.act2.duriel.stepexec not run (fork: Tyrael's door, TASK-1126) | NOT met (3 of 4) |
| `nav.fullGrid`, `nav.warpRead` | A/B nav drill: no stuck regressions on 5 areas; warp drill across 5 areas | barracks-return RED in all four arms on both seeds, and RED from the plain start too | NOT met (4 of 5 areas); TASK-1102 |
| `quests.layoutRead` | quest objects found by read in 3 areas | act1.wp.dark-wood.layout GREEN for the Paladin (one area), RED for the banked Sorceress (setup) | NOT met (1 of 3) |
| `combat.missileDodge` | Live drill: dodge succeeds vs fire wall, lightning, hydra; no flail | evid.missile-dodge RED x4 (no evidence line against Gloam bolts) | NOT met; card missilekind (TASK-1136). The ledger status word is `enabled`; this lab row does not support it |
| `combat.threatDodge` | Live drill green; then scenario/drill green | evid.threat-dodge GREEN on both classes, outcome `kill-shooter` only | lab scenario green; the live drill is not a lab row |
| `combat.standOK` | Live drill with a standing Fallen | evid.stand-ok RED x2: the case did not arise | NOT exercised |
| `bot.portalGuard` | Drill R3 green | evid.portal-guard GREEN on both classes, outcome `allowed` only | the refusal side was not seen; drill R3 is not this row |
| `bot.checkpointEnable` | Live drill green (portal cast healthy, retreat at low life, return after death); scenario/drill green | evid.checkpoint-cast GREEN for the Paladin with the played hero, RED for the Sorceress; evid.checkpoint-idle GREEN x2 | cast seen once in the lab; retreat and return not covered |
| `combat.minionRead`, `combat.deliveryUpkeep`, the arbiter rows | as in part b | not rerun (necro.upkeep-pack GREEN again with the knob on) | unchanged |

Flip lines: none new. The two lines of part b (`quests.boardSM=1`, `town.plan=4`) are unchanged; this part adds one more bot build of GREEN rows under the town.plan one (run dirs above) and one GREEN park drill and two GREEN restart drills on the fix8b build under the boardSM one (`20261128-063350`, `-055932`, `-063439`). For later, when their blockers close (not now): `quests.stepExec=1` after TASK-1126; `nav.fullGrid=1 nav.warpRead=1` after TASK-1102; `bot.zoneModel=1` after TASK-1135 and the gate of `docs/survival/ab-harness.md`.

## Non-GREEN by class

| class | rows | where it goes |
|---|---|---|
| a, product bug | nav.barracks-return and its control without the warp (all arms, both seeds) | TASK-1102, AC 1 open; evidence: the barracks section |
| a | zone model, Sorceress: margin arm at 0.355 of the legacy XP, hero part of k at the clamp | TASK-1135 (new) |
| a, U | evid.missile-dodge x4: no evidence line against Gloam bolts | TASK-1136 (new) |
| a | amazon.level-1-30: clvl 10 after 700 virtual min, every kill by bare Attack, no weapon worn | TASK-1137 (new) |
| a | barbarian.level-1-30: 314 `invariant aura-off` lines for a class without auras | TASK-1139 (new) |
| a or b, U | druid, barbarian, assassin level-1-30: clvl 14 to 16 where the row wants 30 in 700 virtual min | cards cls1 (TASK-1111), cls2 (TASK-1109) |
| a | combat.whirlwind-clears, combat.corpse-explodes, combat.traps-stand, necro.corpse-ce1/ce5 x6: the driver never fires | TASK-1127 (drv2 not merged this night) |
| a, U | necro.revive-after-death: 24 skeleton and mage summons, no Revive | no card; the owner of TASK-1127 may take it as a fourth driver |
| a or f, U | drill.act2.summoner.stepexec: word 0x2006 after kill and journal, park, sweep of 12336 `roam: done` | TASK-1104, TASK-1103 |
| f, fork | drill.act2.duriel.stepexec (Tyrael's door) | not run; TASK-1126 |
| b, scenario | evid.stand-ok x2 (no stander arises), evid.checkpoint-cast Sorceress (crowded start, 6 min), combat.hold-interruptible, combat.teleport-reposition (no life drop), combat.army-holds, combat.pets-hold (minion line), board.hold.restock x2, board.retry.runs-a-step x2 | evid rows: the owner of evidence.json (card evid1 is closed; no card opened, scenario work); the combat four: TASK-1127 |
| c, setup or harness | nav.barracks-return warp cell (frozen hero, dropped portal click), combat.hammer-in-pack x2, act1.wp.dark-wood Sorceress x2 (banked caster without mana), town.plan.malus-errand-gold (hero too weak), town.plan.one-visit (no preset positions in the lab, U), board.park.persist-restart first run (restart before the park), board.hold.restock-stash-gold x2 (U) | TASK-1102 (the warp cell), TASK-1108 (town.plan); the rest noted here only |

## Scenario changes made here

| file, scenario | change | result |
|---|---|---|
| evidence.json, evid.missile-dodge | `hero_profile` banked to played (the banked clvl 30 hero has 40 to 55 life and died 2 and 3 times) | no death any more; still RED on the evidence line (TASK-1136) |
| evidence.json, evid.checkpoint-cast | `hero_profile` banked to played | Paladin GREEN, Sorceress RED (no death, no cast in 6 virtual min) |
| navexit.json, nav.barracks-return.goto | new row: nav.barracks-return without `pre.warp` | RED on seeds 11 and 3: the control that keeps TASK-1102 on the planner |
| golden/setup-banked.tsv, setup-played.tsv | regenerated with `d2scenario setup-golden -write` for the three rows | `d2scenario validate` ok (290 scenarios), `d2scenario smoke` passes |

evidence.json belongs to card evid1 and navexit.json to the nav cards; the brief of this night allowed scenario fixes.

## New cards

- zonek (TASK-1135): the Sorceress margin arm earns 0.355 of the legacy XP with the supply cap on; the hero part of k sits at the 3.00 clamp.
- missilekind (TASK-1136): `combat.missileDodge` writes no evidence line against Gloam bolts although missiles are listed.
- amazonbow (TASK-1137): a fresh Amazon on the default bow table loses her javelin, never wears a bow and levels by bare Attack.
- auraoffclass (TASK-1139): the invariant monitor writes `aura-off` for a Barbarian (314 lines in one levelling run).

Evidence for open cards, no new card: TASK-1102 (the control row), TASK-1104 and TASK-1103 (summoner: a fourth run, the same RED as part b batch 5), TASK-1108 (town.plan one-visit and malus unchanged), TASK-1127 (all drill rows unchanged on a newer main).

## Operator notes

1. Capacity: up to 15 instances at once (10 A/B runs, 4 levelling runs, lanes), `D2D_SLOTS=12`, load 13 to 45; at most three `run.sh` chains plus the A/B queue. The slot admission check (load per core above 2.0) made the lanes queue for minutes at the peak; no run was cut by load. One row turned RED by it (the park drill, wall-second trigger).
2. Disk: 150 GB free at the start, 145 GB at the end (V `df -h /` before each batch); `provingground-out/` of this checkout holds 0.6 GB, the A/B work directory 0.2 GB, the three build directories 55 MB each. Nothing was cleaned with `go clean -cache` (never under 40 GB).
3. Stopped by hand at 06:50 for the 07:00 limit: barbarian.level-1-30 and assassin.level-1-30 (no verdict rows above) and a duplicate cain.chain that had just started; `tools/agentreap.sh labops3`, then `tools/agentreap.sh --list` shows no live labops3 row and no slot is held.
4. Not run: drv2 rows (not merged), drill.act2.duriel.stepexec (fork), earned-act2 and the 3 hour kit rows of the four classes, the nav A/B on the four green areas (unchanged in part b over two passes), the arbiter soak.
5. `nav.barracks-return.goto` has a 10 virtual minute budget like its parent; the walk from town that the failsafe starts needs more, so a GREEN there would have meant the walk from town, not the exit from the Barracks. The assertion to add for TASK-1102 is `nav exit to=27` with `from=28`.
6. Created heroes are recorded in `docs/probes/test-characters.md` (SaHero-331 to 347, CHEATED setup; the four fresh class heroes, zero setup writes).
7. Flip lines were not run. No memory write outside the declared scenario and A/B setups; no live game instance was touched.
