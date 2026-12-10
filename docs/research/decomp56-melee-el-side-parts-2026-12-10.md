# decomp56: the melee El1..3 side parts of every monster row (Andariel's poison, Act 2 rows), game.exe vs d2d (2026-12-10)

> status: current, 2026-12-10 (card decomp56, Sonnet; docs and `tools/emu/d56_*` only: no game, no Go change, no fork change, nothing pushed or posted). Closes the open item "melee side parts El1..3: points or 256ths, unit conversion" of [act2-monster-fidelity-d-bosses](act2-monster-fidelity-d-bosses-2026-12-05.md) D3 and [boss-fidelity-static](boss-fidelity-static-2026-12-04.md) Q14 (both read the assembly only). Data: [decomp56-el-rows.txt](data/decomp56-el-rows.txt) (the El columns of every row, D), [decomp56-el-cmp-diffs.txt](data/decomp56-el-cmp-diffs.txt) (the differential, differences only), [decomp56-el-game-key-rows.txt](data/decomp56-el-game-key-rows.txt) (Andariel and Duriel as game.exe wrote them).

Tags: **V read** disassembly read; **V run** game.exe's own code run under the emulator (the checkout of upstream tools/emu used since decomp52, `disasm.py` for the reading); **D** tables; **I** inferred; **U** unverified. d2d side = upstream main as built in the shared act1refresh scratch build (`32caac44`); the fork head and the shipped line were NOT run here (U for them).

## 0. The answer in six lines

1. **A monster's El min and max are percent of the monster level's damage (MonLvl `L-DM`), not points.** `FUN_005a4f50` (the mode overlay) calls `FUN_006538a0` once for the unit's row and level; the numbers it gets back are the El1 min, max and length after the same `x percent` step as A1 damage (V run: Andariel El1 33 / 33 / 30 at level 12 comes back as 2 / 2 / 30, `L-DM(12)` = 8 and 8 x 33 / 100 = 2, D). The earlier read "33 means 330 a frame" skipped this step: it overstated Andariel's melee poison about 16 times. **Her melee poison on a hit at Normal is 20 per frame in 256ths (stat 0x39) for 60 frames (stat 0x3b = 2 x 30): 4.7 life in all, 1.9 life per second for 2.4 s, at zero resist (V run stats; the life arithmetic is I).** Her bolts are the poison that decides the fight (S: andariel-fight-anatomy).
2. **d2d (upstream main) equals game.exe on 640 of 640 comparable cases of 996**, with 46 differing and 310 skipped (18 type `rand`, 292 swings whose chance roll did not pass; sections 3 and 4); the poison conversion (x 10 a frame, 2 x length), the percent step, the three difficulties, the drain and stun stats all agree. Andariel and every Act 2 row that can spawn on Normal (Claw Viper 1 to 5, Sand Raider 1 to 10, Scarab, Unraveler, Mummy poison rows, Duriel's stun length 15 / 20 / 30) are in the 640 (V run).
3. **One real d2d deviation (D1): game.exe gives El2 and El3 the El1 numbers.** `FUN_005a4f50` calls `FUN_006538a0` once; the per-slot bytes only decide mode, type and chance. d2d reads each slot's own columns. 36 cases differ for exactly this reason (rows Claw Viper 8 and 9 A2, Big Head 7, 8, 10, Snow Yeti, the Will-o-the-wisps); none is a Normal Act 1 or Act 2 row (V run, section 4).
4. **The chance is rolled when the mode starts**, once per swing, from the unit's seed (`rand(100) < pct`, `0x5a5223..0x5a523f`), not per hit; a row under 100 percent carries the stats or not for that swing (V read). d2d rolls at the hit (`combat.cpp:1510`); the rate is the same, the seed draws differ (I).
5. The Nightmare Andariel row is typed `60 / 33 / 33` in the table; game.exe stores min 24 and max 13 for it and rolls min when max does not exceed min (`57a880`, V read), so the poison is the min: d2d clamps max up to min and gets the same value (V run stats, V read roll). No effect.
6. **No PR candidate** (section 6): D1 touches no Normal Act 1 or 2 row. Bot findings: the poison numbers quoted for her melee in the boss docs are wrong by x 16 and one claim built on them ("the worst running poison is the melee one") is false (section 7).

## 1. Questions and answers

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | What does the mode overlay do with an El row? | For each of the three slots: skip when the slot's mode byte is not the mode being entered, or its chance byte is 0; when the chance is under 100 roll `rand(100)` on the unit's seed and skip when the roll is not below it; else write the type's stat(s) from the numbers of ONE `FUN_006538a0` call: fire 0x30 / 0x31, lightning 0x32 / 0x33, magic 0x34 / 0x35, cold 0x36 / 0x37 plus length 0x38, poison 0x39 = min x 10, 0x3a = max x 10, 0x3b = length x 2, life 0x3c / 0x3d, mana 0x3e / 0x3f, stamina 0x40 / 0x41, stun 0x42 (the length alone). Type `rand` (code 10) draws `rand(5) + 1` as the type first. | `FUN_005a4f50` `0x5a5200..0x5a5437`; jump table `0x5a5444`; poison arm `0x5a5388..0x5a53b3` | V read; the stats V run (Q5) |
| Q2 | Where do the numbers come from? | `FUN_006538a0(row, difficulty, ..., level)` fills a 0x38-byte record; its words at +0x2c, +0x30 and +0x34 are El1's min, max and length. They are the table's percent applied to the level's damage (`pct(L-DM, min)`), the same step as A1 min / max. | `0x5a5245..0x5a527a`; Andariel 33 -> 2 at level 12 | V run (996 overlays), D for `L-DM(12)` = 8 (`monlvl.txt`) |
| Q3 | Andariel's melee poison as game.exe writes it | Normal level 12: min 20, max 20, length 60 (= 20 / 256 a frame for 60 frames = 4.7 life at 0 resist, 1.9 life per second, 2.4 s). Nightmare level 49: 240 / 130 / 66. Hell level 75: 280 / 280 / 450 (= 280 / 256 a frame for 450 frames = 492 life at 0 resist; I, not in the gate). | [data](data/decomp56-el-game-key-rows.txt) | V run (stats), I (life) |
| Q4 | A row with max below min (Nightmare Andariel: `60 / 33`)? | The record builder rolls `57a880(unit, min, max, mastery)`: a roll only when max is above min, else the value is min (`0x57a8ac cmp esi, edi; jle`). So min 240, max 130 gives 240. d2d stores max = min: same value. | `0x57bb60..0x57bba3`, `0x57a880` | V read, V run (stats) |
| Q5 | Does d2d's `monster_stats` give the same stats? | Yes for 640 of 996 cases; of the 46 differences 36 are D1, 3 are a row the d2d probe has no line for (Fire Golem, level 0), 2 are the min-above-max rows (Q4) and 5 are Act 5 crab rows or Snow Yeti Normal (section 4); the percent step, the poison x 10 and 2 x length convention, drains and stun length agree on every comparable case. | `monsters.cpp:316-325`, `combat.cpp:1510-1540` | V run |
| Q6 | Is the poison delivered as a per-frame rate in 256ths? | The record builder adds the rolled poison to the damage record (`[rec+0x28]`, x SrcDam / 128) and stat 0x3b to its length (`[rec+0x2c]`); the missile record's poison is the same pair (andypoisonbolt L1 32 to 64 x 800 = 100 to 200 points, S: boss-fidelity-static). So 20 x 60 / 256 = 4.7 points. | `0x57bb60..0x57bbd1` | V read |
| Q7 | When is the chance rolled? | At the mode overlay, once per swing, before any hit (Q1). | `0x5a5223..0x5a523f` | V read; V run for the rows with a passed roll (a row under 100 percent shows its stats only when its one roll passed: Radament 25, Mummy 10, Zombie 50 did not in the one seed run, so their numbers are I) |

## 2. Why the old numbers were wrong (dead end closed)

[boss-fidelity-static](boss-fidelity-static-2026-12-04.md) Q14 read `0x5a5388..0x5a53b3` and `0x57bb62..0x57bbd1` correctly (x 10, x 2) but took `edi` as the table's 33. `edi` is `FUN_006538a0`'s scaled value (`0x5a509a..0x5a50b7`, `0x5a5279`): the table's percent of `L-DM`. The "thousands of life" that [act2 d-bosses D3](act2-monster-fidelity-d-bosses-2026-12-05.md) found absurd for Radament (181 to 272) and the Unravelers (116 to 160 over 1,000) are percents: Radament at level 16 is 11 x 181 / 100 = 19 points, x 10 = 190 a frame in 256ths (I; his chance is 25 percent per swing). The result is still large over his 1,000-frame length (2,000 frames: about 1,480 life at 0 resist, I) but the rule is the same in d2d (the Unraveler rows compare equal, 4 of 4 comparable) and unit conversion is no longer open.

## 3. Method

`tools/emu/d56_el_game.py game`: for each of the 3 difficulties a fresh game; for every MonStats row with an El slot (and every mode its slots name) spawn the real unit (`FUN_00555230`, class = `hcIdx`), set the overlay with game.exe's `FUN_005a4f50`, read the unit's level and every stat 0..0xff that the overlay changed (`FUN_00625480`). 996 cases (3 difficulties x rows x modes); 38 s. `tools/emu/d56_el_d2d.cpp` is d2d's own `rules::monster_stats` on the real loaded tables at every level; `d56_el_game.py cmp` joins them on (difficulty, row, game-reported level). Run: `D2_LABRUN_HOST=<worker> tools/emu/run-on-worker.sh --ttl 3000 d56_el_run.sh game OUT`, `tools/emu/d56_build.sh`, `d56_el_d2d`, `d56_el_run.sh cmp OUT D2D_OUT`. Table dump: `d56_el.py` (D). Seeds: none, each unit has the seed the game gave it (one chance roll per swing per row: Q7).

Counts (V run): cases 996; equal 640; differ 46 = 36 explained by D1 + 3 "no d2d line" (Fire Golem, level 0) + 2 min above max (Andariel Nightmare, Uber Andariel: equal in outcome, Q4) + 5 Act 5 rows (Baal's crab, Uber Baal: `frze`, the game wrote nothing, U; Snow Yeti Normal: D1 with a d2d stun slot 0, so the hypothesis cannot reproduce it); `rand` type cases skipped 18 (d2d types them -3: the game draws the element by the seed); the cmp keeps a d2d slot under 100 percent only when the game wrote that type; 90 `OTHER-STATS` lines list the physical damage stats 0x13, 0x15, 0x16 the A2 overlay also moves (not compared here: [monsterhit](monsterhit-trace.md) and decomp48 own them).

## 4. Deviations D1.. (d2d upstream main against game.exe)

| id | rule, game.exe | rule, d2d | tag | differential |
|---|---|---|---|---|
| D1 | El2 and El3 take El1's min, max and length (one `FUN_006538a0` call; slots 2 and 3 only give mode, type and chance). Example: Claw Viper 9 El2 poison A2 33 / 33 / 75 is written as 6 x 10, 6 x 10, 2 x 25 (El1's 25 / 25 / 25); Snow Yeti El2 cold (Normal columns blank) is written 8 to 12 (El1's stun 32 / 48 at 25 percent). 36 cases, hypothesis "every slot takes slot 0's numbers" fixes all 36 and breaks none | each slot reads its own columns (`monsters.cpp:323`) | V run (stats; the cause is I: one call site) | yes, built and run (this doc); fix: slots 1 and 2 use slot 0's min / max / dur with their own type, mode, chance. Affected Normal rows: none of Acts 1 and 2 (Claw Viper 8 and 9 and the Big Heads 7, 8, 10 are Hell-tier rows: U which spawn lists), Snow Yeti and Will-o-the-wisp are Act 5 / 3 |
| D2 | the chance is rolled once when the mode starts | rolled per hit in `roll_elements` | V read; rate equal, draws differ (I) | no: needs a seed-level replay of one swing |
| D3 | type `rand`: element = `rand(5) + 1` drawn at the overlay | typed -3, no damage | V read game; d2d V read (`montypes.hpp`, `monsters.cpp:319`); 18 cases | yes, the same harness: for rows Doom Knight 1, 2, Skeleton Archer 10, 11, Doom Knight Fighter 2 (Act 3 / 4 rows, none in Act 1 or 2) compare the type and the stats over many seeds |
| D4 | none for Andariel: Normal and Hell equal, Nightmare equal in outcome | | V run | yes, built (this doc) |
| D5 | `frze` type rows (Baal's crab, Uber Baal, Act 5): the A2 overlay wrote no El stat in the one Nightmare / Hell case; d2d types it cold and keeps the row | | U (chance roll may have failed) | yes, more seeds |

## 5. What this changes for the Andariel gate and the Act 2 road

- Andariel's melee is 6 to 19 physical plus 4.7 life of poison per hit at Normal (V run, I). The poison that kills is the bolt and the spray (andariel-fight-anatomy: poison cloud and bolts), not the swing. Antidote potions and the `PoisonStatus` hazard matter for the bolt.
- On the Act 2 road: the Claw Viper 4 swing poisons 20 x 400 frames (31 life at zero resist, I, Normal level 22, 100 percent chance); the Mummy poison rows and Radament's are chance-gated at 10 / 25 percent per swing; the Unraveler rows are 120 / 160 for 2,000 frames at level 15 (I: about 940 life at 0 resist per poisoned swing, chance 15 percent); d2d agrees, so the fidelity question is closed, the difficulty question is not.
- Resist and length cuts (stats 0x2d, 110) apply after this record exists (S: skdefenders, 0 differ).

## 6. PR candidate

None. D1 is a proven d2d difference by the existing harness (36 cases before; after the stated change 0 by hypothesis H1 in the cmp, not built in the fork) but touches no row of the Normal Act 1 or 2 path and the expected effect is under one hit per fight on rows that are not yet reachable by the bot. Building the fix and a fork branch would need the independent verifier; kept as a drill row, not a patch. D2, D3 and D5 are not proven.

## 7. Bot and doc findings B1.. (described, not changed)

- B1. [boss-fidelity-static-2026-12-04.md](boss-fidelity-static-2026-12-04.md) Q14 and B2 (line 94): "melee poison 32 life/s for 2.4 s", "the worst running poison is the melee one". Corrected: 1.9 life/s for 2.4 s (4.7 life), bolt 3.1 to 6.3 life/s for 32 s is the worst. Q14's value 330 a frame is 20 (Q2). Proposed text in section 8.
- B2. `internal/boss/act1.go:174` (`PreAntidoteBelow: 75`, `MinPotions: 3`, the hazard list with `PoisonStatus()`): still no poison number behind it; it can now quote the bolt, the spray and the 4.7-life melee hit as the three sources (I for the life arithmetic). No code reads the melee poison as a separate danger (grep `internal/boss`, `internal/combat`: none): correct, since it is small.
- B3. [act2-monster-fidelity-d-bosses-2026-12-05.md](act2-monster-fidelity-d-bosses-2026-12-05.md) D3 (line 136) and the boss-fidelity E8 row (line 29 of [boss-fidelity-2026-12-04.md](boss-fidelity-2026-12-04.md)): "U (rule)" and "read only" become "V run, equal to d2d" (section 8).
- B4. The bot's incoming damage model has no El side part (monsterhit B5, unchanged); Claw Viper 4 (poison 31 life per swing at 100 percent) is the one Normal Act 2 row where a swing is a poison source: `internal/resource/sim.go` is flat (I).

## 8. Matrix and doc cell updates (proposed text, not applied)

- boss-fidelity-static Q14: "El1 row to stats by `5a5388..5a53b3`: stat 0x39 = min x 10 ..., where min is `FUN_006538a0`'s value, the table's percent of MonLvl `L-DM`, not the table number. Andariel Normal 20 / 20 / 60 (4.7 life), Nightmare 240 / 130 / 66, Hell 280 / 280 / 450. V run (decomp56)." B2 of that doc: replace "melee poison 32 life/s for 2.4 s" by "1.9 life/s for 2.4 s".
- boss-fidelity row E8: "V run: the melee side part equals d2d on Normal and Hell, Nightmare equal in outcome (decomp56 Q3, Q4)". MA13: add "melee poison unit and stat values V run".
- act2 fidelity d-bosses D3: "closed, decomp56 section 2: percents, d2d equal"; its ranking item "highest value" goes to 0. D7 (Duriel stun): the length 15 / 20 / 30 written by game.exe equals d2d (V run, stat 0x42); the stun on a player defender is still U.
- act2 monster fidelity rows L4b (desert) and L15 (dungeons): "El side part numbers: V run equal at upstream main for Normal rows (decomp56)"; the Black Locust stamina drain (b-dungeons D1): game stat 0x40 / 0x41 = 31 / 62 at Nightmare level 36, equal to d2d (V run), so the drain is modelled; the open part is the hero side.
- New row for the matrix: "monster El2 / El3 use El1's numbers (decomp56 D1): V run, d2d differs, no Normal Act 1 / 2 row affected".

## 9. Drill recipe for the fork verbs (NOT run; lab binary `d2d.lab-debug-skills`)

- U1 (melee poison of Andariel on the hero): `debug goto` the lair level, `debug spawn andariel 1`, give the hero a large life (`debug stat`), stand in melee range, `step` and `dump stats` every tick; take a swing that is a melee hit (the `monsters` row shows mode A1). Expected from this doc: the poison rate stat rises by 20 (256ths a frame) and the poison ends 60 frames later: 4.7 life at 0 resist. No verb forces her mode, so a bolt may land first (U: take the first swing only).
- U2 (D1): needs an Act 5 Snow Yeti or a Hell-tier Claw Viper 9 spawn (`debug spawn`); expected game: cold 8 to 12 on the A2 swing at level 40 where d2d writes none. Statistical, a few swings.

## 10. Reproduce

`tools/emu/d56_build.sh` (scratch build, as sv45), `tools/emu/run-on-worker.sh --ttl 3000 d56_el_run.sh game OUT` (set `D2_LABRUN_HOST`), `/tmp/d56-out/d56_el_d2d > D2D_OUT`, `tools/emu/d56_el_run.sh cmp OUT D2D_OUT`. Disassembly: `disasm.py 5a4f50`, `57b7d0`, `57a880`, `57a8e0` (upstream tools/emu).

## 11. Dead ends and open

- One run per unit seed: rows under 100 percent chance (Radament, Mummy 1 to 5, Zombie, Scarab 1) were not compared on a passed roll; their stats are I. A seed sweep of the overlay would close it (cheap, same script with a per-case seed write).
- Why `FUN_006538a0` returns El1's numbers for the other slots (a call-site choice, I; not a table the other slots could be read from).
- Fork head and the shipped line were not re-run (U).
- Stun and drains on a hero defender: only the stats were compared (V run), the effect path is S / U ([decomp35-combat](decomp35-combat.md)).

Missing glossary term: "El side part" (the MonStats El1..3 columns: elemental or drain or stun part of a monster swing, in percent of the level's damage).
