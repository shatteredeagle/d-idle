# Act 4 monster fidelity: every class that spawns in Act 4 Normal, game.exe 1.14d vs d2d (card act4fid, 2026-12-06)

> status: research, current. Owner request 2026-12-06: do the fidelity matrix for the rest of the acts; this is Act 4 (Normal), same method and layers as the Act 1 audit ([act1-monster-fidelity-2026-12-04.md](act1-monster-fidelity-2026-12-04.md)); Acts 3 and 5 are separate cards. Docs and `tools/emu/a4_*` only: no game, no Wine instance, no d2d slot, no Go change, nothing pushed or posted. Emulator jobs ran on the worker host at nice 19, one at a time. Per-family chart data: [data/act4-fidelity-chart.json](data/act4-fidelity-chart.json); combined chart [data/fidelity-chart-act1-2.json](data/fidelity-chart-act1-2.json) (rebuilt, now carries Act 4; written compact because the indented file passed the 256 KB game-data guard, and Acts 3 and 5 will pass it again: the coordinator must add an allow-list line or split the file per act).

Tags: **V run** game.exe's own code run under the emulator against d2d's real compiled code or an oracle (counts given; "this run" = run by this card); **V read** read in the game.exe disassembly (address) or in the d2d source (file:line, fork head); **D** a 1.14d table (`am_env.sh table`); **S** an existing trace or upstream proof of ours (named, counts as cited, NOT re-run here); **I** inferred; **U** unverified. A claim a PR or a gate could rest on needs V run.

d2d read for this card: the fork worktree on branch `didle/navtruth-20261204`, head `c8e3eeeab` (the same head as the Act 1 night run, on the private fork remote). A newer line exists on the fork (`didle/rebase-20261205`, a descendant that changes `monsters.cpp`, `monsters.hpp` and `skills.cpp`); it was NOT replayed here (U: re-run `a4_replay.sh` against it before relying on these numbers for a later binary).

## 1. Answer in ten lines

1. **Class list (D):** the Act 4 Normal `mon` columns of Levels.txt (Act byte 3: Outer Steppes 104, Plains of Despair 105, City of the Damned 106, River of Flame 107, Chaos Sanctuary 108; levels in the file are named Mesa 1 to 3, Lava 1, Diablo 1) name 20 monster ids (megademon1 Balrog is in the uniques columns only); the room fill adds Trapped Souls, the Hell Meteor, Izual, Hephasto and the Malachai NPC. They fall into **15 plain families** and **5 boss groups** (20 chart rows, section 4).
2. **Population (V run, this run):** game.exe's own room fill of the five levels, 6 seeds, Normal: 194, 194, 227, 234 and 199 units per seed; the Doom Knight is 17.4 percent of all units, the Venom Lord 9.4, Bighead (Damned) 5.3, the three Regurgitators 10.6, Finger Mages 9.7, Vile Mothers 10.2, Megademon 13.8 (Venom Lord plus Pit Lord), Abyss and Oblivion Knights 7.1 together (section 3).
3. **Stats MATCH (V run, this run):** 6,124 real plain units of the room fill: level, life range, experience, defence and six resists, 0 differ against the head's rows (`a4_stats.sh`); all 734 rows x 3 difficulties x levels 1 to 110 were already 0 differ (S monster-stats-trace R1).
4. **Think MATCH for 19 of 20 Act 4 AIs (V run, this run):** 66,000 fresh game.exe cases (60,000 Act 4 cases, 3,000 Minion, an Act 5 AI, and 3,000 unrestricted Will-O-Wisp scenes; seeds 20261206 to 20261209), replayed through the head's own `rules::mon_think`: 0 differ for Sand Leaper, Vile Mother, Vile Dog, Finger Mage, Regurgitator, Doom, Abyss and Oblivion Knight, Megademon, Will-O-Wisp (reachable states), Bat Demon, Sand Maggot, Maggot Egg, Maggot Larva, Pin Head, Izual, Smith (Hephasto), Trapped Soul and Hell Meteor.
5. **One deviation (D1, V run):** Diablo's think: **72 of 3,000** cases differ (act 4 cast with no unit, act 15 unit fields); same signature as covmonai2 D4 / D5 (V run, seed 20261105, 61 of 3,000), which stay open.
6. **Cadence (V run, this run):** the animation rate of every Act 4 class in every mode, game.exe `FUN_00623f50` against `rules::monster_mode_rate`: 34,587 cases over 32 rows (at least 1,022 per row, seed 20261210) and two more seeds (13,052 and 23,896 cases), 0 differ in all three. The action frame inside a mode is the same tables (D); the fight loop stays U.
7. **The risk that remains is in the casters and the pack, not in the rules:** the outcome of every Act 4 skill (Inferno, Bone Spirit and Armor, Decrepify, Bestow, curse cast, finger-mage spider, corpse eat, nest, leap, maggot lay, Diablo's seven, Izual's Frost Nova) and the missile flight and damage records behind them were never run in game.exe (section 6 ranks them). Those families are about 62 percent of the Act 4 units.
8. **Verdicts: 20 rows, 4 MATCH, 1 DEVIATES (Diablo), 15 UNTESTED** (section 4). MATCH: Doom Knight, Damned, Urdar and Hephasto (their only open layers are the shared ones).
9. **Bot finding (B1):** `internal/combat/rules.go:74-78` treats every Finger Mage as lightning immune and forbids melee; in Normal and Nightmare the rows carry lightning resist 40 / 50 / 60 and 50 / 60 / 75 (D); only Hell is 100.
10. **No PR candidate:** D1 is a deviation in a boss think that has no after-fix run; no fork branch was made (section 9).

## 2. What changed in d2d since the older Act 4 traces (reconciliation, V read of the fork head)

- covmonai2 ran 78 of the Act 2 to 5 AIs on an older d2d (upstream `f8aab0e8`, seed 20261105). This card re-ran the Act 4 ones on the Act 1 head `c8e3eeeab`: same result (0 differ) except the two Diablo findings, which reproduce at a similar rate (72 vs 61 of 3,000).
- The head carries a dedicated Act 4 port: `components/rules/ai/thinks/act4.hpp` (481 lines, think) and `components/game/ai/act4.cpp` (211 lines, the INPUTS the think reads: the Vile Mother's young within 25 and lay spot, the Regurgitator's corpse within aip6, the Oblivion Knight's knight within 50, Diablo's kept point and chooser inputs; rows at `act4.cpp:195-203`). The replay hands these inputs in from game.exe's scene, so it proves the think and NOT the input feed (U, section 6 item 6).
- Skill do-functions of every Act 4 skill exist in `components/rules/combat/skills.hpp` with the game.exe addresses in comments (kNest 91 `FUN_005cbe00`, kMaggotLay 87, kBestow 96 `FUN_005cc840`, kMonsterBreath 95 `FUN_005cc4e0` for the Inferno, kFingerMageSpider 101 `FUN_005ccfa0`, kRegurgitatorEat 108 `FUN_005cdc10`, kMonCurseCast 112 `FUN_005ce2b0`, kDoomKnightMissile 148 `FUN_005cdfb0`, kSmite 150, kDiabLight 152, kDiabWall 102, kDiabRun 103, kDiabPrison 104). All ported from reading (V read); none differenced (UNTESTED).
- Regeneration of hostile monsters, the base 75 percent velocity, the missile physical brackets and the HitShift rule are the Act 1 fixes already on the head (act1-monster-fidelity section 2); Act 4 uses them unchanged.

## 3. Method and monster mix

1. **Class list (D):** `tools/emu/a4_classes.py` over the `levels`, `monstats` and `superuniques` tables (`bash tools/emu/am_env.sh table NAME`): every id in the five Act 4 Normal `mon` columns with AI, level, velocity, skills, Normal resists, aidel, Rarity and group size, and the spawn-model share (Rarity x mean group size, equal level weights, tag I; superseded below by the V run population, kept as a cross-check).
2. **Population (V run, this run):** `LIDS=104,105,106,107,108 tools/emu/am_batch.sh OUT 1 6 2` runs upstream's room fill under game.exe's own code for 6 seeds (the `ms_spawn.py` tracer, difficulty 0; 6,286 units), `tools/emu/a4_pop.py` summarises it; the saved summary is [data/act4-pop-summary.txt](data/act4-pop-summary.txt). Per level (units per seed, mean of 6): Outer Steppes 193.5, Plains of Despair 194.3, City of the Damned 226.8, River of Flame 234.2, Chaos Sanctuary 198.8. Caveat (I): this is the room fill of every room, not what a hero meets walking a route; there are no Act 4 kill logs, so the chart weights are population shares, not kill shares.

| level (lid) | classes in the room fill (units per seed) |
|---|---|
| Outer Steppes (104) | Razor Pit Demon 48, Doom Knight 34.5, Flesh Spawner 22.7, Venom Lord 20.5, Corpulent 18.5, Groper 18.3, Trapped Souls 31 |
| Plains of Despair (105) | Doom Knight 65.2, Flesh Spawner 31.2, Venom Lord 30.2, Corpulent 20.8, Burning Soul 15.3, Groper 5.3, Trapped Souls 25.3, Izual 1 (flag 8) |
| City of the Damned (106) | Damned (bighead5) 55.5, Dark Familiar 44.3, Strangler 26, Stygian Hag 25, Abyss Knight 23.2, Corpse Spitter 15.8, Pit Lord 9.2, Maw Fiend 4, Trapped Souls 23.8 |
| River of Flame (107) | Maw Fiend 51.2, World Killer 48.2, Pit Lord 36.5, Urdar 28, Grotesque 27.8, Abyss Knight 22.7, Strangler 10.8, Hell Meteor 6.3, Hephasto 1 (flag 0xb), Venom Lord 0.7 |
| Chaos Sanctuary (108) | Doom Knight 82.7, Venom Lord 46.7, Storm Caster 41.3, Oblivion Knight 28.2 (no Diablo, no seal boss: the seals and the act boss are object-triggered, U) |

3. **Think (V run, this run):** `tools/emu/a4_gen.py` (all cases dumped, upstream's `mon_ais.py` keeps 6 per key) runs game.exe's think natively on 3,000 random scenes per AI (same scene and hooks as the Act 1 night run, second target fed as the primary as d2d does), and `tools/emu/a4_replay.sh` replays them through the fork head's own `tests/monsters/test_monster_ai.cpp` (`rules::mon_think`), patched to count instead of abort (the five edits of act1-monster-fidelity section 14, `mf1_replay.sh`). Seeds 20261206 (16 AIs), 20261207 (Vile Dog, Maggot Egg, Maggot Larva), 20261208 (Will-O-Wisp, reachable dance states only), 20261209 (Trapped Soul, Hell Meteor).
4. **Cadence (V run, this run):** `tools/emu/a4_rates.sh`: `mode_rates.py gen` cases kept for the 32 Act 4 MonStats rows (hcIdx 14, 72, 82, 120, 140, 153, 184, 189, 194, 243, 256, 298 to 312, 360 to 362, 403, 404, 409), game side `mode_rates.py game` (FUN_00623f50), d2d side the head's `test_mode_rates` build, `compare`.
5. **Stats (V run, this run):** `tools/emu/a4_stats.sh` builds `ms_d2d_test` against the head's libraries (own output dir) and runs `ms_spawn_cmp.py` on the population file.
6. Per family I used these runs, the older traces named per row, the head by reading, and the tables. Nothing was disassembled again.

## 4. Per-family verdict rows (the cell texts of the chart)

Columns: ids and names with share of the room-fill units; stats; think; skills and missiles; mechanics; verdict. Every family has the same stats MATCH (V run, units counted per family in the chart), wake MATCH (S), melee roll MATCH (S), cadence UNTESTED partial (rate V run, fight loop U), velocity MATCH (S), regeneration MATCH (V read), status effects MATCH partial (S): they are only repeated where they differ.

| # | family (ids, names, share) | think | skills / missiles (records D from missiles.txt) | special mechanics | verdict |
|---|---|---|---|---|---|
| A4F1 | Razor Pit Demon (sandleaper5; 4.6 %; Vel 8, A1 59-118, fire 60 / light 40 / phys 20) | 3,000 / 0 differ (V run) | Leap@5 (do-func 77, missile leapknockback with no damage columns) | leap spot test and landing wait (V read, FUN_005d9d50 / 005da120), knockback never run | **UNTESTED** |
| A4F2 | Vile Mother line (vilemother1-3 Flesh Spawner, Stygian Hag, Grotesque; 10.2 %; plus Vile Dog young vilechild1-3) | Vile Mother 3,000 and Vile Dog 3,000 / 0 differ (V run) | Nest@1 (do-func 91): no missile | lay spot search FUN_005f9e30, young count and class; the inputs come from `game/ai/act4.cpp`, outside the replay; Taintbreeder is a superunique of this class | **UNTESTED** |
| A4F3 | Finger Mage line (fingermage1-3 Groper, Strangler, Storm Caster; 9.7 %; Vel 10, run 16; fire and lightning 40 / 50 / 60 in Normal) | 3,000 / 0 differ (V run) | FingerMageSpider@3..5: missile fingermagespider, phys 3-9, fire EMin 6, Vel 6, Range 80 (D); do-func 101 | spider cast sets `fingermagecurse` on the target (what it does: U) | **UNTESTED** |
| A4F4 | Regurgitator line (regurgitator1-3 Corpulent, Corpse Spitter, Maw Fiend; 10.6 %; Vel 6-8, run 12) | 3,000 / 0 differ (V run) | RegurgitatorEat@1-3 (do-func 108, eats a corpse); MissA2 regurgitatorcorpse phys 25-55 + brackets (V run S, monster-missile-trace) | corpse search within aip6 fed by `act4.cpp`; eat outcome and flight never run | **UNTESTED** |
| A4F5 | Doom Knight (doomknight1; 17.4 %, the largest; Vel 6, run 7; A1 69-151; fire 80, light 20, cold 20, poison 40) | 3,000 / 0 differ (V run) | none | pure melee | **MATCH** |
| A4F6 | Abyss Knight (doomknight2; 4.4 %; fire 40, light 80, cold 40) | 3,000 / 0 differ (V run) | DoomKnightMissile@3 (do-func 148: undeadmissile1 poison EMin 10, Vel 20, Range 40; MonBoneSpirit magic EMin 10, Range 128), MonBoneArmor@5 (do-func 18), MonBoneSpirit@2 (do-func 10) | armor absorb, spirit homing: never run | **UNTESTED** |
| A4F7 | Oblivion Knight (doomknight3; 2.7 %; all resists 60; minion class doomknight1) | 3,000 / 0 differ (V run) | the Abyss Knight's three plus Decrepify@3 (do-func 30), Bestow@2 (do-func 96), MonCurseCast@3 (do-func 112) | Decrepify slow on the hero, Bestow heal of a knight within 50, one of five curses; Lord De Seis is a superunique of this class | **UNTESTED** |
| A4F8 | Megademon line (Balrog megademon1 unique-only, Pit Lord megademon2, Venom Lord megademon3; 13.8 %; Normal fire 70, Venom Lord also poison 70; Vel 10, run 16) | 3,000 / 0 differ (V run) | MegademonInferno@6-8 (do-func 95 = the breath function of the Fetish inferno): megademoninferno fire EMin 3, Vel 12, Range 30 | flame stream, ground fire and the burning state on the hero never run; Winged Death and Infector of Souls are superuniques of megademon3 | **UNTESTED** |
| A4F9 | Burning Soul (willowisp3; 1.5 %; Vel 15; phys 60, light 70) | 3,000 / 0 differ on reachable states (V run); 47 of 3,000 differ on unrestricted scenes (state the think never writes, I) | Chain Lightning@3 (do-func 26): chainlightning has no damage columns; hop pick equal (S ch_pick 150,000 cases) | monster Chain Lightning damage and candidate set never run; The Tormentor is a superunique of this class | **UNTESTED** |
| A4F10 | Damned (bighead5; 5.3 %; light 80) | 1,500 / 0 differ (S covmonai2 F4 on an older d2d; not in this run's generator) | MissA2 bighead5: lightning, SrcDamage 128, no physical part (unblockable, I) | closes in above aip1 percent life, backs off below | **MATCH** |
| A4F11 | Dark Familiar (batdemon5; 4.2 %; Vel 12; A1 65-101, A2 106-165) | 3,000 / 0 differ (V run) | none | flight modes S2 / S3 / S4 and whether it can be hit aloft (same item as A2B-F14) | **UNTESTED** |
| A4F12 | World Killer (sandmaggot5; 4.6 %) with eggs and young | SandMaggot, MaggotEgg, MaggotLarva 3,000 each / 0 differ (V run) | MissA2 goospit5: phys 3-5 + brackets, poison EMin 8 (the poison is the attack, D) | burrow, egg lay, hatch ported by reading (same item as A2B-F8) | **UNTESTED** |
| A4F13 | Urdar (blunderbore4, PinHead AI; 2.7 %; A1 76-136, A2 121-151; DamageRegen 4) | 3,000 / 0 differ (V run) | Smite@1 (do-func 150): stun and knockback | Smite outcome not run (as A2C-C10) | **MATCH** |
| A4F14 | Trapped Soul (trappedsoul1, 2; 7.6 %, fixed placement) | 3,000 / 0 differ (V run) | skills only, no missile | drain on contact in the original (I); the bot treats "soul" as explode-range | **UNTESTED** |
| A4F15 | Hell Meteor (hellmeteor; 0.6 %, River of Flame) | 3,000 / 0 differ (V run) | skill roll, missile row not read | meteor timing, area and damage never compared | **UNTESTED** |
| A4B1 | Izual (quest boss, Plains of Despair; aidel 15 / 12 / 8; cold 75, other 30) | 3,000 / 0 differ (V run; S covmonai2 3,000) | Frost Nova@8 (do-func 22, frostnova missile, cold record U) | greeting, death-quest events; cold damage and freeze length of the caster | **UNTESTED** |
| A4B2 | Diablo (class 243; DamageRegen 0; resists 33 / 33 / 33, poison 50; aidel 15 / 13 / 12) | **72 of 3,000 differ** (V run): D1 | seven skills (Lightning Hose, Cold, Fire, Wall, Run, Prime Firewall, Prison) | weighted chooser of 17 acts equal except D1; skill outcomes never run | **DEVIATES** |
| A4B3 | Hephasto the Armorer (superunique 41, Smith AI, River of Flame once per seed, flag 0xb in the room fill) | 3,000 / 0 differ (V run) | none | mods 27 and 30, no regeneration | **MATCH** |
| A4B4 | Seal bosses: Grand Vizier of Chaos (fingermage3, group 9), Lord De Seis (doomknight3, 5), Infector of Souls (megademon3, 9) | three classes 3,000 each / 0 differ (V run) | class skills as above | seal opening, pack wake, mods 5 / 9, 5 / 30 / 24, 6 / 27 not read | **UNTESTED** |
| A4B5 | Field superuniques: Winged Death, The Tormentor, Taintbreeder, Riftwraith the Cannibal (groups 5 to 8) | four classes 3,000 each / 0 differ (V run) | class skills as above | placement not read (superuniques.txt has no area column) | **UNTESTED** |

Count: **4 MATCH** (A4F5, A4F10, A4F13, A4B3), **1 DEVIATES** (A4B2), **15 UNTESTED**. MATCH here means stats V run, think V run and no open defining mechanic; it is the Act 1 convention (F1, F12 MATCH with the cadence caveat), and A4F13's Smite and A4F10's missile flight are the same open items the Act 2 charts carry beside a MATCH.

## 5. Layers that apply to every family (status for Act 4)

| id | layer | game.exe | d2d head | Act 4 status |
|---|---|---|---|---|
| L1 | stats rows | `FUN_00573cb0`, `FUN_006538a0` | `monster_stats` | V run 6,124 units, 0 differ (this run) |
| L2 | wake radius, aidel | `FUN_005dd7f0`, `FUN_005a73e0` | same | D: aidist blank on every row, aidel 15 Normal; S 0 differ |
| L3 | think | MonAI row + 8 (addresses in the table of covmonai2 F3) | `rules/ai/thinks/act4.hpp` | V run 66,000 cases; D1 only |
| L4 | melee roll, get-hit | `0057ec10`, `0057d9b0`, `0057cb00` | `combat.hpp` | S 0 differ |
| L5 | monster missile record | `0064af20`, `005ad730` | `ai.cpp`; `Fight::boss_missile`, `deaths.cpp:349-364` (the row's element at level = monster level / 2 by default, V read) | **U for Act 4 rows** (only regurgitatorcorpse was run, S); the level at which a monster skill's missile rolls (the skill's `Sk*lvl` 3 to 8 on these rows against monster level / 2) is U in both engines' read |
| L6 | missile flight, aim, collision | `FUN_0064a930` family | `missile_flight.hpp` | **U** (upstream "MISSILES 1 of 59") |
| L7 | attack and cast cadence | `FUN_005a7c20`, `0062a710` | `npc_timing` | rate V run (32 rows, 71,535 cases over three seeds), action frame D, fight loop U |
| L8 | velocity | stat 0x43, path speed | C1 | S 122,646 x 2 |
| L9 | path and crowd | `FUN_005dec80` | `ai.cpp` path | U; Act 4 levels hold 194 to 234 units per seed (V run), the densest Act 1 level is 219 (S spawn-density-trace) |
| L10 | monster hit recovery | GH mode | `rules::get_hit` | length S 0 differ, gate U |
| L11 | regeneration | `FUN_005a6920` | `strike.cpp:1028-1031` | V read; DamageRegen 2 on every plain row, 4 Urdar, 0 Diablo, Izual, Hephasto (D) |
| L12 | pack integration (room scan, rally, corpse search, minions) | `FUN_00619790` | cell radius | U |
| L13 | population per level | room fill | generator | **game side V run (this card, 6 seeds); d2d side not compared (MA05 covers Act 1 only)** |
| L14 | skill do-functions of Act 4 | `FUN_005cbe00` ... `005ce9f0` (section 2) | `skills.hpp` | U, none run |
| L15 | think INPUT feed | scene of the replay | `game/ai/act4.cpp` | U (new layer for Act 4) |

## 6. Deviations and open layers ranked by expected effect on Act 4 kills

Deviation list for d2d vs game.exe at the head:

| id | game.exe | d2d head | tag | differential |
|---|---|---|---|---|
| D1 | Diablo think, a pending Skill1 cast (state 5, or act 4 `S4`) with the target gone casts with the unit argument of `FUN_005dead0` = the current target, null (`0x5e93b5` to `0x5e93cf`); act 15 (Skill7 at the player's command unit, `0x5e9655`) passes the unit as (id, type 2) | `cast(0)` with the default unit `target` (monsters.hpp:3009); act 15 drops the unit (monsters.hpp:3032) | V run: 72 of 3,000 (this run, seed 20261206); the signature (cast with unit none, act 15 unit fields) is covmonai2 D4 / D5 (V run 61 of 3,000, S); the rest of the 72 is not isolated (I). Effect on play: U (what `ai.cpp` does with the unit on a lay or a prison) | yes: `a4_gen.sh OUT SEED 3000 Diablo` + `a4_replay.sh` (a few minutes) |
| D2 | not a deviation: Will-O-Wisp 47 of 3,000 differ on unrestricted scenes, all in the dance state 5..12 with word 3 = 0, which the think never writes | table holds `{0, 0}` there | V run both ways (47 unrestricted, 0 of 3,000 restricted, seed 20261208); the reachability is I (S covmonai2 finding 4) | yes (same, `A4_WISP_REACHABLE=1`) |

Open layers ranked by expected effect on Act 4 Normal kills (share of units x how much a wrong rule moves the fight; the direction is unknown for all of them, I):

| rank | layer / family | why | closing step (generator input, docs only) |
|---|---|---|---|
| 1 | **Inferno of the Venom and Pit Lord** (A4F8, 13.8 % of units, the Venom Lord is the second largest class) | the only Act 4 caster that fires on a fixed cadence from range 30; fire damage record and flames never run | emulator: run the srvdofunc 95 breath (`FUN_005cc4e0`) on a caster row with a target at 3 distances, read the missile ids and the damage record (`FUN_005a89a0`), the burning state; oracle = d2d `kMonsterBreath` and `row_damage` (`deaths.cpp:356`; the missile level is the first thing to compare); inputs: class megademon2 / 3, difficulty 0, level 27 / 30, target resist 0 / 50 / 100 |
| 2 | **Abyss and Oblivion Knight casts** (A4F6 and A4F7, 7.1 %, all kill-first targets in the bot) | poison missile, Bone Spirit and Armor, Decrepify slow (changes how a bot outwalks them), Bestow heal (changes kill time), random curse | emulator: `FUN_005cdfb0`, `FUN_005c9480` (armor), `FUN_005ce2b0` (curse draw on the unit seed), `FUN_005cc840`; oracle = d2d the same functions; read the target's states and the missile records |
| 3 | **Corpse, nest and spider** (A4F2, A4F3, A4F4, 30.5 % together) | young count and rate (Vile Mother), heal from eaten corpses (Regurgitator), the spider cast and its curse state (Finger Mage); all three have inputs fed by `act4.cpp` | emulator: `FUN_005f9e30` lay search, `FUN_005cbe00` Nest start, `FUN_005cdc10` eat, `FUN_005ccfa0` spider on populated rooms; oracle = the units and states each leaves; compare with the head's `act4.cpp` feed |
| 4 | **Missile flight and records of Act 4 rows** (L5, L6: fingermagespider, undeadmissile1, monbonespirit, megademoninferno, bighead5, goospit5, chainlightning) | a monster missile that flies a quarter-turn off or stops at a wall changes the hit rate on the hero | emulator: `FUN_0064a930` family per missile row at fixed start, target and wall; oracle = d2d `missile_flight.hpp`; the Act 1 recipe (section 10 there) with the Act 4 rows |
| 5 | **Pack integration and crowd** (L9, L12; 194 to 234 units per level) | rally, corpse search and doorway crowding decide how many arrive at once; Act 4 packs are the largest of Acts 1 to 4 per room | extend the `mon-wake` harness as in the Act 1 open item 4 |
| 6 | **Think input feed** (L15) | the replay proves the think, `act4.cpp` builds the inputs from the d2d world | emulator: run the same scene through game.exe's input helpers (`FUN_00552f60`, `FUN_005f9e30`) and through `act4.cpp` with equal worlds |
| 7 | **Diablo's skills and Chaos Sanctuary spawn** (A4B2, A4B4) | one fight, but it is the gate fight; seals and spawn are object-triggered | D1 differential plus the seven do-functions; seal-open event on the game side |
| 8 | **Population on the d2d side** (L13) | game side now known; the unit level mix per level (24 / 26 / 30 in Outer Steppes) and unique counts could differ | run d2d's room fill for ids 104 to 108 and compare class counts and levels per seed (the MA05 method, spawn-density-trace.md) |
| 9 | **Leap, maggot lay, bat flight, Smite** (A4F1, A4F11, A4F12, A4F13; 14 %) | smaller; the Act 2 charts carry the same items | the Act 2 open items |
| 10 | **Cadence and hit recovery** (L7, L10) | as in Act 1: the largest single uncertainty on every family | Act 1 item 2 (`mf1_frames.py` family) |

## 7. Plainly: could a monster make Act 4 Normal easier or harder than the original?

No monster is known to be off at the rule level (stats, think, rates equal). What can differ is how the skills play out. Direction and size are guesses (I):

- **Harder on d2d, if anything:** nothing found. A Diablo that casts at no unit (D1) wastes a cast, so if anything easier.
- **Either way:** the Venom and Pit Lord Inferno (13.8 percent of units), the Abyss and Oblivion Knight casts (7.1 percent), and the three spawners and eaters (30.5 percent): their outcome rules are ported from reading and never run; the largest single unknown is the Inferno, because the Venom Lord is the most common caster and fire is its whole attack.
- **Bot side:** the Finger Mage rule (B1) is wrong in Normal and makes melee builds skip or keep away from 9.7 percent of the room fill; that is a bot cost, not a d2d one.
- **Overall (I):** no factor can be given: three of the top four open layers are skill outcomes the Act 1 audit did not have to face, so the Act 1 band of 0.9 to 1.15 on damage taken is not transferable.

## 8. Bot findings (described, NOT changed)

| id | where | finding | tag |
|---|---|---|---|
| B1 | `internal/combat/rules.go:74-78` (Finger Mage rule: `NoMelee`, `KeepRange` 5, note "lightning immune") | the three Finger Mage rows carry lightning resist 40 / 50 / 60 in Normal and 50 / 60 / 75 in Nightmare (D, `ResLi`, `ResLi(N)`); only Hell is 100 (`ResLi(H)`). The rule applies in every difficulty, so a melee build in Normal or Nightmare is told to leave or skip 9.7 percent of the Act 4 units (and the Grand Vizier, whose class it is) | V read (code) + D |
| B2 | `internal/combat/rules.go:62-66` | the Oblivion Knight rule (`NoMelee` not set, `KillFirst`, `KeepRange` 5) matches `doomknight3` only, which is also Lord De Seis (superunique, seal boss), as its comment says; the Abyss Knight (`doomknight2`) shares DoomKnightMissile, Bone Armor and Bone Spirit and has `rangedtype` 1 but no rule, so it is kited as a plain shooter (I: its three skills are not modelled) | V read + I |
| B3 | `internal/combat/target.go:79` `explodeNames` "soul" | matches Burning Soul (willowisp3, a Chain Lightning caster that does not explode) and Trapped Soul alike; that Trapped Souls drain or explode is I (the AI row has skills in S1 / S2 modes, D) | V read + I |

## 9. PR candidates

None. D1 is a deviation in Diablo's think (72 of 3,000 here, 61 of 3,000 at the older d2d), found on this card's harness; its game effect is U and it has no after-the-fix run; the candidate fix would be the two lines named in covmonai2 D4 / D5 (cast with the unit none when the target is gone; carry the unit on act 15). The rule "before more than 0, after 0" is not met because no fork branch with the fix was run; an independent verifier must re-run it on the existing harness before it becomes a PR. Nothing was posted.

## 10. Drill recipe for the fork verbs (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md; NOT run, no game was started)

One hidden slot, lockstep, fresh throwaway Sorceress `--no-save`, the lab binary named in forkcheats.md, through `d2drill -probe` so every call is ledgered; `debug goto <level id>` to an Act 4 level (104 to 108) and `step 1` between reads.
1. D1 (Diablo): `debug goto 108`, `debug spawn diablo 1`, `monsters` every `step 1` for 100 thinks; to hit the pending-cast case move the lead player out of sight right after the first Lightning Hose starts (U whether the fork can express that).
2. Inferno (rank 1): `debug spawn megademon3 1 near`, `debug mon set <id> life 9999`, `debug cast` is for the player, so read with `monsters` and `debug missiles` each tick: missile ids, start, the burning state on the hero (`dump stats`); repeat with `debug states` listing.
3. Knight casts (rank 2): `debug spawn doomknight3 1`, read `debug states` for decrepify and the missile list; `debug spawn doomknight3 2` to see whether one heals the other (Bestow, life of the second).
4. Spawners (rank 3): `debug spawn vilemother1 1`, count `monsters` over 200 steps (young per lay); `debug spawn regurgitator1 1` beside a killed monster for the eat; `debug spawn fingermage1 1` for the spider and the target's state list.
5. Population (rank 8): `debug goto 104` ... `108` on fixed `--seed`, `monsters` once per level, compare the class counts to `act4-pop-summary.txt` (per-seed totals differ by RNG; compare shares).
6. Missile flight (rank 4): `debug missiles` each tick for one cast of each Act 4 missile row from a spawned caster at a known distance; compare range and speed to the missile rows (D).

## 11. Matrix cell updates (proposed text; applied to `fidelity-matrix.md` in this branch as UPDATE 2026-12-06 lines)

- MA01: "Act 4 Normal: 6,124 real units of the five levels (game.exe room fill, 6 seeds) 0 differ against the fork head (V run, a4_stats.sh)".
- MA05: "Act 4 populations on the game side (V run, 6 seeds, lids 104 to 108: 194 to 234 units per seed, docs/research/data/act4-pop-summary.txt); no d2d per-room comparison (U)".
- MA06: "Act 4 superuniques (Hephasto, Vizier, De Seis, Infector, Winged Death, Tormentor, Taintbreeder, Riftwraith): classes' thinks 0 differ; mods runtime and seal-triggered spawn U".
- MA07: "Act 4 aidist blank on every row, aidel 15 Normal (D)".
- MA08: "Act 4 AIs: 66,000 cases at the fork head, 0 differ for 17 AIs; Diablo 72 of 3,000 (D1, covmonai2 D4 / D5)".
- MA09: "Act 4 mode rate: 34,587 + 13,052 + 23,896 cases on the 32 Act 4 rows, 0 differ (V run)".
- MA10: "Act 4 missile rows (fingermagespider, undeadmissile1, monbonespirit, megademoninferno, bighead5, goospit5, chainlightning, Diablo's): records and flight UNTESTED".
- MA13: "Act 4: Diablo DEVIATES (think D1); Izual, Hephasto, seal bosses see act4-monster-fidelity-2026-12-06.md".
- MA23 and MA24: "Act 4: nest, eat, spider, leap landing, maggot lay and the spawners' input feed (`game/ai/act4.cpp`) are the same class of open item; pack integration U".

## 12. Dead ends and generator inputs for the untested layers (docs only)

- `mon_ais.py --dump` keeps 6 lines per key: a full replay needs `a4_gen.py` (written here), which dumps all.
- `ms_build.sh` builds against an old scratch tree; `a4_stats.sh` builds against the head's libraries with its own output dir (it does not touch the shared binary).
- The upstream generator has no Bighead row: the Damned think is S (older d2d), not re-run; to run it, add address `0x5eff50` to the AI table as covmonai2's `mai3_ais.py` does.
- Missile rows of Act 4: no existing oracle takes a row name; `mon_missile.py` `roll` and `block` are formula-level. Input for a new one: for each `MissA*` / `srvmissilea` row of the five tables above, the launch function `FUN_005ad730` with the owner level 24 to 32 (stat 0xc of the units of the room fill) and the record `FUN_005a89a0`; oracle = d2d `row_damage`.
- Skill outcomes: no oracle runs a monster do-function end to end; the nearest are `leap_land_wait.py` (S) and `ch_pick.py` (S).

## 13. Reproduce

```
bash tools/emu/am_env.sh table levels > levels.txt   # monstats, superuniques, missiles, skills likewise
python3 -I tools/emu/a4_classes.py levels.txt monstats.txt superuniques.txt
LIDS=104,105,106,107,108 tools/agentrun.sh act4fid --ttl 1500 -- bash tools/emu/am_batch.sh OUT/pop.txt 1 6 2
python3 -I tools/emu/a4_pop.py OUT/pop.txt monstats.txt > docs/research/data/act4-pop-summary.txt
tools/agentrun.sh act4fid --ttl 3000 -- bash tools/emu/a4_gen.sh OUT/gen 20261206 3000            # all 16 AIs of the list
tools/agentrun.sh act4fid --ttl 2400 -- bash tools/emu/a4_replay.sh OUT                           # OUT/t holds the patched head test (see a4_replay.sh)
tools/agentrun.sh act4fid --ttl 3000 -- bash tools/emu/a4_rates.sh OUT/mr 20261210 800000
tools/agentrun.sh act4fid --ttl 2400 -- bash tools/emu/a4_stats.sh OUT/ms OUT/pop.txt
python3 -I tools/emu/a4_chart.py && python3 -I tools/research/build_fidelity_chart.py && python3 -I tools/research/check_fidelity_chart.py
```

## 14. Run record 2026-12-06 (worker host, nice 19, one job at a time, no game)

| run | cases | result |
|---|---|---|
| room fill lids 104 to 108, seeds 1 to 6, difficulty 0 | 6,286 units | summary file |
| stats vs head, plain units | 6,124 (44 without a row lookup: Hell Meteor and Malachai) | level, lvlstat, life range, exp, defence, resists: 0 differ |
| think replay, seed 20261206, 16 AIs x 3,000 | 48,000 | 0 differ except Diablo 72 and Will-O-Wisp 47 (unrestricted) |
| think, seed 20261207 (Vile Dog, Maggot Egg, Maggot Larva) | 9,000 | 0 differ |
| think, seed 20261208 (Will-O-Wisp, reachable states) | 3,000 | 0 differ |
| think, seed 20261209 (Trapped Soul, Hell Meteor) | 6,000 | 0 differ |
| mode rates, 24 / 29 / 32 rows, seeds 20261206, 20261207, 20261210 | 13,052 / 23,896 / 34,587 | 0 differ each |

Not run: missile and skill outcomes (rank 1 to 4), pack integration, d2d population, anything on the newer fork line, any live game.

## Shared-file lines for the merger

`backlog/merge-lines/agent-act4fid.txt` carries the BACKLOG, INDEX and CHANGELOG lines.
