# Act 2 monster fidelity, part B: the dungeon levels of the first half of Act 2, game.exe 1.14d vs d2d (card monfid2b, 2026-12-05)

> status: research, current (static audit; the night run of 2026-12-05 is written as commands in section 13 and was NOT run, the brief allows emulator jobs only from 23:00 to 07:00 EST and this pass was written in the day). Owner request 2026-12-05: does d2d behave like game.exe 1.14d for every Act 2 monster family, so that no off-behaviour monster throws our numbers out of whack? This is part B of four: Sewers 1-3, Harem, Palace Cellar 1-3, Stony Tomb 1-2, Halls of the Dead 1-3, Claw Viper Temple 1-2 and Maggot Lair 1-3 (Levels.txt ids 47 to 64). It follows the Act 1 pass (docs/research/act1-monster-fidelity-2026-12-04.md) section by section. Docs and tools only: no game, no Wine instance, no d2d slot, no Go change, nothing pushed or posted. The proposed matrix text (section 14) is for the integrator; `fidelity-matrix.md` is not edited here.

Tags: **V run** game.exe's own code run under the emulator against d2d's code (counts from the cited trace; nothing was re-run in this pass); **V read** read in the game.exe disassembly (address) or in the d2d source (file:line, fork head below) or a text comparison I ran; **D** derived from the MPQ tables (`tools/emu/mf2b_classes.py`, `am_env.sh table`); **S** an existing trace or upstream proof of ours (named); **I** inferred; **U** unverified. A claim a PR or a gate could rest on needs V run on the head; everything else here is a pointer.

d2d read for this card: the fork worktree on branch `didle/navtruth-20261204`, head `c8e3eeeab` (private fork remote), the same head the Act 1 pass read. The older traces compared upstream `f8aab0e8`; section 6 reconciles them.

## 1. Answer in nine lines

1. **Class list (D):** 31 monster ids are named in the `mon` columns of the 17 populated levels (Harem Level 1 holds no monster); they fall into 15 behaviour families, plus the dungeon superuniques as a 16th row (section 2). The `nmon` and `umon` columns hold the same ids, so Nightmare and Hell add no class here.
2. **The rule layers match, and they cover these rows.** Base stats of every MonStats row 242,220 cases and 85,213 real Normal units, 0 differ (V run, S monster-stats-trace; its populations include these levels). Wake and think cadence 141,088 and 55,268 cases, 0 differ. Melee roll, to-hit and get-hit 100,000 / 100,000 / 100,672, 0 differ. Mode rate 100,000 and get-hit length 110,836, 0 differ at the head. Velocity 122,646 x 2 seeds, 0 mismatches (all S).
3. **The think of 17 of the 18 AIs of these families was run in game.exe against d2d: 15 by covmonai2 (1,500 cases each, 0 differ, V run, S) and Skeleton and Skeleton Archer at 3,000 each, 0 differ at the head (Act 1 night run); Skeleton Mage was never run.** Those runs used the older d2d `f8aab0e8`. I compared the think text of 21 AIs with the head by script: 18 are identical, 3 differ only by a renamed helper (`walk0` is `walk_in`), so the old runs hold for the head's think text (V read, `tools/emu/mf2b_thinkdiff.py`). The helpers `think_circle` and `think_wander` are unchanged too. A fresh replay on the head is the first night step.
4. **Verdicts (16 rows): 6 MATCH, 1 DEVIATES (Black Locusts), 9 UNTESTED** (section 4). MATCH means stats V run, think V run, head rule by V read, no family mechanic left unrun; UNTESTED means a family mechanic exists whose outcome was ported from game.exe and never run (Sand Raider Fire Hit, Greater Mummy raise, Claw Viper charge, maggot lay and hatch, Desert Wing flight, Blunderbore Smite), or the Skeleton Mage think was never run, or the row is the superunique set.
5. **One deviation found by reading (D1): Black Locusts drain stamina in game.exe (El1 type `stam`, 60 percent of MonLvl damage x 72-90 percent, ElemTypes.txt D) and d2d skips every El row whose type is not fire, lightning, cold, poison or magic** (`monsters.cpp:321`, `combat.cpp:1226`). Direction: EASIER on d2d for Maggot Lair (3.5 percent of the spawn weight, I). The game side is I until a differential runs; the differential is buildable (section 7).
6. **The largest uncertainty is the melee elemental layer (L15, new in this pass):** 18 of the 24 rows that are not Skeleton Mages carry an El row on their swing (Sand Raider Fire Hit 100-130 percent, Claw Viper lightning 5-120 percent, mummy and Hollow One poison). d2d rolls the element in whole points and the game side units are U (monsterhit D5). No differential exists. The Act 2 dungeons are where this matters, because the physical part is often smaller than the element.
7. **The shooters are 38 percent of the spawn weight here, against about 15 percent of Act 1 kills** (Skeleton Archer, Skeleton Mage, Spear Cat, maggots, Greater Mummy; I, section 3). Flight, aim and collision (L6) were never differenced, so the Act 1 top item grows in weight.
8. **No PR candidate** (section 11): D1 has no run on either side yet; nothing was run.
9. **Bot findings B1..B6** (section 10, described, not changed). **Glossary:** no missing term.

## 2. Class list (D)

`bash tools/emu/am_env.sh table levels > levels.txt`, `table monstats > monstats.txt`, then `python3 -I tools/emu/mf2b_classes.py levels.txt monstats.txt` (output kept in the reproduce notes). Level ids and names (the Name column of the patched table is a label that does not match LevelName; I used `LevelName`): 47 Sewers 1, 48 Sewers 2, 49 Sewers 3, 50 Harem 1 (no monsters), 51 Harem 2, 52 to 54 Palace Cellar 1 to 3, 55 Stony Tomb 1, 59 Stony Tomb 2, 56 to 57 Halls of the Dead 1 to 2, 60 Halls of the Dead 3, 58 Claw Viper Temple 1, 61 Claw Viper Temple 2, 62 to 64 Maggot Lair 1 to 3. Area monster level 12 to 17 (MonLvl1Ex); `NumMon` 3 types per level, so a level shows 3 of its 3 to 6 listed ids.

| family | ids (names), Level, Vel / Run | where (Normal) | AI and think address |
|---|---|---|---|
| F1 Skeleton | skeleton4 Burning Dead 13, skeleton5 Horror 14; 5 / 5 | Sewers 1-3; Stony Tomb 1-2 | Skeleton `5efcf0` |
| F2 Skeleton Archer | sk_archer4 Burning Dead Archer 13, sk_archer5 Horror Archer 18; 5 / 5 | Sewers 1-2; Harem 2, Palace Cellar 1-3 | SkeletonBow `5f6070` |
| F3 Skeleton Mage | skmage_pois3 / pois4, cold4, fire3 / fire4, ltng3 / ltng4 (Burning Dead Mage, Horror Mage) 14 / 17; 5 / 5 | Sewers 3; Stony Tomb 1-2; Harem 2; Palace Cellar 1-3 | SkeletonMage `5f96c0` |
| F4 Sand Raider | sandraider1 Sand Raider 13, sandraider3 Invader 18; 5 / 5, 6 / 6 | Sewers 1-2; Harem 2, Palace Cellar 1-3 | SandRaider `5f0700` |
| F5 Dune Beast | baboon1 18; 7 / 12 | Harem 2, Palace Cellar 1-3 | Baboon `5f0cd0` |
| F6 Huntress | pantherwoman1 14; 5 / 10 | Sewers 3 | PantherWoman `5f22b0` |
| F7 Spear Cat | slinger2 15; 5 / 10 | Halls of the Dead 1-3 | PantherJavelin `5e1080` |
| F8 Maggots | sandmaggot1 Sand Maggot 16, sandmaggot2 Rock Worm 17; 4 / 4; spawned: maggotegg1 / 2, maggotbaby1 / 2; Coldworm's row maggotqueen1 | Maggot Lair 1-3 | SandMaggot `5f1800`, MaggotEgg `5f6530`, MaggotLarva `5f6220`, SandMaggotQueen `5f9cf0` |
| F9 Black Locusts | swarm2 17; 6 / 6 | Maggot Lair 1-3 | Swarm `5f2460` |
| F10 Scarabs | scarab1 Dung Soldier 14, scarab2 Sand Warrior 16, scarab3 Scarab 17; 4 / 4 to 5 / 5; DamageRegen 2 / 3 / 4 | Stony Tomb 1-2; Maggot Lair 1-3 | Scarab `5f2540` |
| F11 Mummies | mummy1 Dried Corpse 13, mummy2 Decayed 15, mummy3 Embalmed 18; 3 / 3 | Sewers 1-3; Halls of the Dead; Claw Viper Temple | Mummy `5f2850` |
| F12 Greater Mummy | unraveler1 Hollow One 15, unraveler2 Guardian 18; 2 / 2; Radament (class 229, Level 16, life 498) | Halls of the Dead; Claw Viper Temple; Radament in Sewers 3 | GreaterMummy `5f2b10` |
| F13 Claw Viper | clawviper2 Claw Viper 15, clawviper3 Salamander 18; 4 / 10, 5 / 12 | Claw Viper Temple 1-2 | ClawViper `5f1b60` |
| F14 Desert Wing | batdemon1 15; 7 / 7 | Halls of the Dead 1-3 | BatDemon `5f5040` |
| F15 Blunderbore | blunderbore1 18; 3 / 3; DamageRegen 4 | Harem 2, Palace Cellar 1-3 | PinHead `5f6340` |
| F16 Superuniques and champions | Radament (10), Bloodwitch the Wild (11, class pantherwoman1), Fangskin (12, clawviper3), Coldworm the Burrower (15, maggotqueen1), Fire Eye (16, sandraider3), Leatherarm (14, mummy2); plus champion and unique packs of the rows above | their level by preset (U which level each, the table has no area; the ones whose class appears only in one dungeon list are Radament Sewers 3, Fangskin Claw Viper Temple 2, Coldworm Maggot Lair 3: S docs/act2.md, V live for Radament) | class thinks |

Resistances (Normal, D): Burning Dead fire 50 and poison 50; Horror magic 20, lightning 60, poison 50; Burning Dead Archer fire 30, poison 50; Horror Archer magic 20, lightning 40, poison 50; mages poison 70 (pois), poison 50 plus cold 30 / fire 70 or 30 / lightning 30 to 50; Black Locusts physical 70; mummies poison 70; Hollow One and Guardian poison 50; Claw Viper cold 20, Salamander cold 40; Radament cold 40, poison 50. Resists are V run equal for the 123 rows the Act 1 / 2 populations hold (S monster-stats-trace).

## 3. Method and weights

1. **Class list (D):** above. Superuniques from `superuniques.txt` (hcIdx 10 to 17 are the Act 2 ones; the table has no area column, so a superunique's level is U except where docs/act2.md V live names it).
2. **Kill mix: no usable Act 2 dungeon log exists.** `tools/emu/mf2b_killmix.py` over the 1,093 bot logs of the lab (1,212,522 combat kill lines, Paladin and Sorceress, Act 1 almost entirely) finds 1,666 kills of these families, 0.14 percent. The Act 2 drill logs add 1,617 kills of Duriel's tomb route, not these levels. So the weight below is a spawn weight, not a kill mix.
3. **Spawn weight (I):** `python3 -I tools/emu/mf2b_weights.py levels.txt monstats.txt internal/levelplan/areaxp.csv`. A level counts with its `units_mean` (V run, 12 seeds, game.exe's room population; palact2data) and splits equally over the slots of its `mon` list (a repeated id counts twice, so Greater Mummy at 2 slots of 5 gets 40 percent of a Halls level). Harem 2 and Palace Cellar 1-3 have no areaxp row, so 100 units each stand in (I, the real numbers are likely between 40 and 130 like the tombs). Result: Greater Mummy 11.2, Mummies 10.9, Claw Viper 9.5, Scarabs 9.0, Skeleton Mage 8.4, Sand Raider 7.2, Skeleton Archer 7.2, Maggots 6.9, Skeleton 6.2, Dune Beast 4.7, Blunderbore 4.7, Desert Wing 4.4, Spear Cat 4.4, Black Locusts 3.5, Huntress 1.6 percent. Shooters (F2, F3, F7, F8, F12) together 38 percent.
4. **Live notes (S, docs/probes/quest-drill-matrix-2026-11-23.md, act2.md):** the hero of the quest drills dies in these levels to Horror, Blunderbore, Salamander, Bone Warrior (Burning Dead) and Black Locusts (Maggot Lair 3 at clvl 22), and Radament stands inside a pack of dozens of Burning Dead, Burning Dead Mage and Dried Corpse in Sewers 3. Those are bot and gear outcomes with stand-in heroes (CHEATED stats in the rows that say so), not fidelity evidence.
5. Per family I used: stats (monster-stats-trace R1 / R3), think (covmonai2-trace, monster-ai-trace section 12, mon_ais corpora), record (monster-missile-trace), mods (monster-mods-trace, uniqmods-trace), d2d side by reading the head and a text diff of the thinks. Nothing below was disassembled again.

## 4. Per-family rows

Columns as in the Act 1 pass. "think V run" counts are covmonai2 (seed 20261105, d2d `f8aab0e8`); "CI" is the case count of the head's own recorded corpus (`tests/mon_ais*_cases.inc`, S, replayed by the head's CI; I did not run CI). Regeneration: stat 0x4a = life in 256ths x DamageRegen >> 12 at spawn, applied every frame to a hurt monster at the head (`rules/monsters/monsters.cpp:303`, `game/fight/strike.cpp:1031`, V read, formula V run for pets); DamageRegen 2 for all rows here except scarab2 3, scarab3 4, unraveler 3, blunderbore 4 (D): 2 is 1.2 percent of max life per second, 4 is 2.4 percent (I, 25 frames per second). Velocity: base 75 percent at the head (V read; V run S). Resists: section 2.

| # | family | stats | think | skills / missiles | special mechanics | verdict |
|---|---|---|---|---|---|---|
| F1 | Skeleton (6.2 %) | V run | Skeleton 3,000 / 0 differ at the head (V run, Act 1 night), CI 36 | SkeletonRaise slot is a spawn skill the think never casts (V read `act1.hpp`) | El1 fire 50 percent 22-55 percent of MonLvl damage on A1 (skeleton4), lightning 60 percent on A2 (skeleton5): L15 | **MATCH** |
| F2 | Skeleton Archer (7.2 %) | V run | SkeletonBow 3,000 / 0 differ after labels (V run at the head, Act 1 night, pace corpus) | MissA1 skbowarrow4 (fire 7-17 NM) and skbowarrow5 (lightning), ToHit set, blockable (V run record, closed at head C7) | keeps distance, shoots aip1 percent, no line test (monsterskill Q5) | **MATCH** rule and record; flight U (L6) |
| F3 | Skeleton Mage (8.4 %) | V run | **never run** (covmonai2 dead end 8); CI 48 recorded cases (S) | MissA1 skmage1 poison cloud (no physical part, 23.4 / 78.1 / 195.3 per 25 frames, unblockable), skmage2 cold, skmage3 fire, skmage4 lightning (V run records, monster-missile-trace rows 62-71; head closed by C7) | close in to aip2 (pace 10), back off 5 (pace 25), shoot aip1 percent; SkeletonRaise never cast | **UNTESTED** (no own think run; 7 ids) |
| F4 | Sand Raider, Invader (7.2 %) | V run | SandRaider 1,500 / 0, CI 133 (the largest corpus) | Skill1 Fire Hit (seq_firehit, level 1 to 3, srvstfunc 42) | counts thinks (state), shows an overlay, then the Fire Hit swing: the hit is its S1 damage and S1 element (fire 100 percent 100-130 percent of MonLvl damage) (head `ai.cpp:2940-2955`, `FUN_005cae40`) | **UNTESTED**: Fire Hit outcome ported from game.exe, never run |
| F5 | Dune Beast (4.7 %) | V run | Baboon 1,500 / 0, CI 114 | none | flee under aip1 percent life with a regeneration swap (stat 0x4a effect), pace Run / Velocity (7 / 12) | **MATCH** |
| F6 | Huntress (1.6 %) | V run | PantherWoman 1,500 / 0, CI 30 | none | aip1 percent runs in at pace 75, walks to kin past aip3 (kin search is the feed) | **MATCH** |
| F7 | Spear Cat (4.4 %) | V run | PantherJavelin 1,500 / 0, CI 30 | MissA1 pantherjav2: 5-12 / 15-26 / 38-64 physical, ToHit set, blockable (V run record); the row's cold El has no chance or damage in the row | back off 16 under 8, keeps aip6 range | **MATCH** rule and record; javelin flight U (vel 20, range 80) |
| F8 | Sand Maggot, Rock Worm with egg, larva and Coldworm's queen (6.9 %) | V run | SandMaggot, MaggotEgg, MaggotLarva, SandMaggotQueen 1,500 / 0 each; CI 12 / 18 / 18 / 24 | MissA2 goospit1 / 2 poison cloud; Skill1 MagottUp, Skill2 MagottDown, Skill3 MagottLay (seq) | burrow when under 25 percent life, lay an egg two subtiles toward the target (FUN_005cb3c0), the egg hatches calc1 larvae (FUN_005cafa0, no experience), emerge at the free spot nearest (FUN_005cb170, mask 0x1c09) | **UNTESTED**: lay, hatch and emerge outcomes ported with addresses, never run; goospit HitShift and poison row closed at the head (C7, V read) |
| F9 | Black Locusts (3.5 %) | V run | Swarm 1,500 / 0, CI 18 | Swarm Move (seq_swarmmove): walk then swing; the think casts no skill | **El1 stam (stamina drain) 60 percent x 72-90 percent of MonLvl damage on A1: d2d skips it** (D1) | **DEVIATES** (easier; game side I) |
| F10 | Scarabs (9.0 %) | V run | Scarab 1,500 / 0, CI 54 (the rally effect is added by the feed) | Skill1 Jab (srvdofunc 7: the S1 hit) | group charge command from the leader (feed U, L12); El1 lightning 20-25 percent; DamageRegen 3 and 4 on the larger two | **UNTESTED**: Jab outcome and charge group never run |
| F11 | Mummies (10.9 %) | V run | Mummy 1,500 / 0, CI 36 | none | plain melee; El1 poison 10 percent x 33 percent over 200 ticks (Hell 25 percent, 400); poison resist 70 | **MATCH** (poison El row: L15) |
| F12 | Greater Mummy, Radament (11.2 %) | V run | GreaterMummy 1,500 / 0, CI 42 | Skill1 Resurrect2, Skill2 Bestow, Skill3 UnHolyBolt, MissA2 mummy1 / 2 (poison cloud, no physical), unholybolt1-3 magic (V run records) | raise a low-undead corpse within aip5 (Radament aip5 + 10, any undead on Normal), heal a hurt kin, bolt at the second target; raised unit full life, flags 0x4020000 (`ai.cpp:2473-2487`, V read); the place test of the raise read two ways (section 7 D4) | **UNTESTED** |
| F13 | Claw Viper, Salamander and Fangskin (9.5 %) | V run | ClawViper 1,500 / 0, CI 66 | Skill1 SerpentCharge at 4 / 10 and 5 / 12; El1 lightning 5-120 percent (clawviper2), fire 50-91 percent (clawviper3) on A1 | charge needs a clear path (FUN_005fd470 mask 0xc01, `charge_line` prep), runs at Run speed, swings at the end (FUN_005cf6b0 / FUN_005cf900) | **UNTESTED**: charge outcome never run |
| F14 | Desert Wing (4.4 %) | V run | BatDemon 1,500 / 0, CI 18 | none | rise, drop and flee modes S2 / S3 / S4, regeneration raised by aip5 / 8 while aloft (effect compared); El1 lightning 65 percent on A2 | **UNTESTED**: whether it can be hit aloft and the flight modes (unit flags) not read |
| F15 | Blunderbore (4.7 %) | V run | PinHead 1,500 / 0, CI 24 | Skill1 Smite (seq_pinheadsmite: A2 damage, knockback, calc2 frames of stun; head `ai.cpp:2953-2998`) | after the first swing it goes on aip1 percent; DamageRegen 4 | **UNTESTED**: the stun of the hero from a monster Smite never run |
| F16 | superuniques and champions | V run (row base) | class thinks (V run, 0 differ; queen 1,500) | mods: inits 157,618 cases 0 differ (S MA06); Coldworm's presets and runtime mod effects (death explosion, spark, teleport, volley) never run | Radament 498 fixed life, wide raise reach; the Act 2 bosses are quest kills | **UNTESTED** at runtime |

Count (16 rows): **6 MATCH** (F1, F2, F5, F6, F7, F11), **1 DEVIATES** (F9), **9 UNTESTED** (F3, F4, F8, F10, F12, F13, F14, F15, F16). Think layer V run for 15 of 16 rows (F3 and F16's own marks aside) at the old d2d and 0 differ; the replay on the head (section 13) turns the "text identical" argument into a count.

## 5. Layers that apply to every family (status)

| id | layer | game.exe | d2d head | status |
|---|---|---|---|---|
| L1 | stats rows, level, life roll, exp | `FUN_00573cb0`, `FUN_006538a0` | `monster_stats` | V run 0 differ (S) |
| L2 | wake, `aidel` 15 / 14 / 13 | `FUN_005dd7f0`, `FUN_005a73e0` | same | V run 0 differ (S) |
| L3 | think act and pace | MonAI think per AI | `rules/ai/thinks/act2.hpp` | V run at the old d2d 0 differ for 15 AIs; head text identical (V read); head replay pending |
| L4 | melee physical roll, to-hit, get-hit | `0057ec10`, `0057d9b0`, `0057cb00` | `combat.hpp` | V run 0 differ (S) |
| **L15** | **melee side parts El1..3 on the hero** (element, poison per tick, chill length, stamina drain) | `FUN_005a4f50` writes each row to stats, the record builder rolls | `rules::monster_blow` (`combat.cpp:1225-1233`): whole points, types 0-4 only | **U**; D1 deviates for `stam`; monsterhit D5 (unit) open |
| L5 | monster missile record | `0064af20`, `005ad730` | `monster_shot_phys` / `monster_shot_stats` | V run before, V read now (C7) |
| L6 | **missile flight, aim, collision** | `FUN_0064a930` family | `ai.hpp`, `fight/` | **U** (38 percent of the spawn weight shoots) |
| L7 | attack and cast cadence | `FUN_005a7c20`, `0062a710` | `npc_timing`, `anim_rate_pct` | rate and recovery V run 0 differ; action frame D; loop U |
| L8 | movement speed | stat 0x43 base 75 | `kMonsterVelocityPct = 75` | V run |
| L9 | path, doors, crowd | `FUN_005dec80` | `ai.cpp` path | U; the Act 2 dungeons are door mazes (S probes: Halls 1 and Claw Viper Temple 1 door chains, Maggot Lair 1 arrival nook) |
| L10 | monster hit recovery | `FUN_0057cb00` + GH length | `rules::get_hit` | length V run, gate V run for players, monster gate S |
| L11 | regeneration | stat 0x4a, `FUN_005a6920` | monsters.cpp:303, strike.cpp:1031 | V read (formula V run for pets) |
| L12 | pack integration: room scan reach, rally, kin search, corpse search, active rooms | `FUN_00619790`, near rooms | cell radius, `near_order` | U (kin search of Huntress, Spear Cat, Sand Raider; corpse search of Greater Mummy; Scarab rally) |
| L13 | spawn population | room fill | generator | V run per room, 12 seeds for these levels (S palact2data) |
| L14 | status effects on monsters | freeze, chill, Static Field | merged | V run equal (S MA11); poison and stun not re-run; the put rule of curses differs |

## 6. What changed in d2d since the traces (reconciliation, V read of the head)

| id | trace | head | tag |
|---|---|---|---|
| C1 | monsterai2 D7: stat 0x43 starts at 75, d2d 100 | `kMonsterVelocityPct = 75` | closed (Act 1 doc C1) |
| C2 | monster-missile D1..D4 (brackets, HitShift, row element, always blockable) | `monster_shot_phys` / `monster_shot_stats` (`ai.cpp:3773-3810`): HitShift, row poison, unblockable when no physical part | closed, V read (goospit and mummy clouds included) |
| C3 | monster-stats D2: no regeneration | `monster_regen` at spawn, applied each frame | closed, V read |
| C4 | covmonai2 D1 to D3 (Fetish, Arach) | not Act 2 dungeon | n/a |
| C5 | monsterskill D1: Resurrect / Resurrect2 need a clear line to the corpse | head reads `FUN_0064d910` mask 0x3c01 as a place test at the corpse's spot (`game/ai/internal.hpp:118-124`, `corpse_place`) | two readings disagree, U (section 7 D4) |
| C6 | monsterhit D1 / D2 / D5: physical reduction, magic element, El roll | the record builder now follows `FUN_0057bf80` per field (`combat.cpp:1214-1240`) | partly closed (reduction, element order); the El roll unit stays U |
| C7 | the Act 2 think text of `f8aab0e8` | 18 of 21 bodies identical, 3 differ by `walk0` to `walk_in` (V read, `mf2b_thinkdiff.py`) | the covmonai2 V run applies to the head's text |

## 7. Deviations (d2d vs game.exe), differentials

| id | game.exe | d2d head | tag | differential |
|---|---|---|---|---|
| **D1** | El1 type `stam` (Stamina Drain, ElemTypes.txt D) on a Black Locust swing: the row is written to a stat by `FUN_005a4f50` and the hero's stamina falls on a hit (I: the effect is the game's well known locust drain; the stat writer is not read) | `el_type` takes only fire, ltng, cold, pois, mag (`gamedata_load.cpp:205`), any other type is -2 (`:210`), and the roll skips type < 0 (`combat.cpp:1226`): no stamina is taken | d2d side V read; game side **I**; direction easier | **buildable**: run `FUN_005a4f50` on a spawned swarm2 in mode A1 and read the stat table (stamina drain rows), then run the record builder against a player unit and read stamina before and after (the `mh_rows.py` / `skab_phys.py` runner of monsterhit D1 with a player defender); oracle = stamina in 256ths; d2d side = `rules::monster_blow` extended to read type `stam`, plus a test that takes the stamina |
| D2 | El side parts: min / max written by `FUN_005a4f50`, points or 256ths U (monsterhit D5; the MonUMod rows are `<< 8`, S) | `rolled.range(element.min, element.max)` whole points inclusive (`combat.cpp:1228`) | V read d2d, game side U | buildable (monsterhit D5): `FUN_005a4f50` for a row with an El part, then the record builder, 100,000 cases; oracle = the rolled element in 256ths |
| D3 | L6 missile flight, speed, collision, aim | engine in `ai.hpp` / `fight/` | U | to build (Act 1 item 3; add the Act 2 rows: skbowarrow4 / 5, skmage1-4, pantherjav2, goospit1 / 2, mummy1 / 2, unholybolt1-3) |
| D4 | Resurrect2 usability: `FUN_005fd470` branch `0x5fd4b9..0x5fd4f5`, mask 0x3c01 through `FUN_0064d910`: monsterskill read it as a clear line to the corpse | the head reads it as the corpse's spot open to its pattern (`corpse_place`); the target is the corpse found by `near_order` | two V reads disagree, effect U | buildable: run `FUN_005fd470` with a real collision scene (a wall between caster and corpse, an occupied corpse spot), compare `input.usable` |
| D5 | Greater Mummy corpse search `FUN_005f2a00` over the room list within aip5 | `near_order` over the pack (cell radius, rooms newest first) | V read both; reach U | buildable with Act 1 item 4 (replace the hook that returns "none" in the `mon-wake` harness) |
| D6 | maggot lay, burrow, hatch (FUN_005cb3c0, FUN_005cb270, FUN_005cafa0) positions and counts | ported with the same functions named (`ai.cpp:2395-2457`) | V read both; never run | buildable: run the three do-functions on a spawned maggot and an egg in a real room (the `mm_launch` Blood Moor bring-up); oracle = unit list, positions, flags |
| D7 | Sand Raider Fire Hit, scarab Jab, Claw Viper charge hit, Blunderbore Smite: the S1 or A2 hit with its skill record, stun and knockback | `ai.cpp:2936-3000` (`s1_strike`, `charge_swing`, `foe.stun_ticks`) | V read both; never run | buildable: the monsterskill harness (`msk_*`) already calls the skill functions; add a record dump of the hit and the stun length |
| D8 | Desert Wing flight modes: whether the unit is hittable in S2 / S3 / S4 | think V run; the flags of the modes not read | U | read the mode flags (`mon_bind` family) of `batdemon1` for modes 8 to 10; none yet |

## 8. Ranked: deviations and untested items by effect (top 10)

Effect is weighted by the spawn weight of section 3 (I) and by how much of the family's damage the layer carries. Each has a closing step.

| rank | item | why | closing step |
|---|---|---|---|
| 1 | **L15 + D2 melee side parts** (El rows of F1, F2, F4, F10, F11, F12, F13, F14: about 70 percent of the weight) | Sand Raider Fire Hit (100-130 percent of MonLvl damage), Claw Viper lightning (up to 120 percent), mummy and Hollow One poison are as large as the physical swing; the unit and rounding are U | emulator differential (D2), 100,000 cases; a fork fix only if before > 0 and after 0 on the existing rules |
| 2 | **L6 / D3 missile flight** for Skeleton Archer, Skeleton Mage, Spear Cat, maggots, Greater Mummy (38 percent of the weight) | all untested; the aim comment in d2d (`ai.cpp:2202`) suggests it misses more (EASIER) | emulator: launch from fixed positions in a real room, compare position per frame and hit frame |
| 3 | **D1 Black Locust stamina drain** | easier on d2d for the Maggot Lair (the staff chest level); hero loses no stamina | run `FUN_005a4f50` + the record on swarm2, read the stat and the stamina; then a fork fix under the rule if before > 0 and after 0 |
| 4 | **F12 / D4 / D5 Greater Mummy raise** (11.2 percent, the largest family) and Radament | a Hollow One re-raises mummies and skeletons and heals; direction ambiguous; the corpse search reach and the place test decide how long a pack lasts | emulator: `FUN_005cc960` on a populated corpse; `FUN_005fd470` with a real scene; `FUN_005f2a00` on a room list |
| 5 | **F3 SkeletonMage think** (8.4 percent, never run) | 7 ids; the head's CI holds 48 recorded cases only | add SkeletonMage to the replay (`mon_ais.py` has the address `5f96c0`; `mf2b_gen.py` includes it), 3,000 cases |
| 6 | **F13 Claw Viper charge / D7** (9.5 percent) | charge hit (FUN_005cf900) is the family's main attack; path gate mask 0xc01 | run the skill functions through `msk_*`; oracle = hit record, path result |
| 7 | **L12 pack integration** (kin searches, corpse search, Scarab rally) | the packs of mummies, scarabs and raiders arrive together; reach differs by design | Act 1 item 4 extended to the Act 2 searches |
| 8 | **F8 maggot lay, burrow, hatch / D6** (6.9 percent) | lays eggs that hatch larvae: the count of attackers per clear; buried maggots cannot be hit | D6 differential |
| 9 | **L9 path and door mazes** (the Act 2 dungeons) | S probes show Halls 1, Claw Viper Temple 1 and Maggot Lair 1 stalls (door chains, arrival nook): path or layout | Act 1 item 6 extended; layout oracle for ids 47 to 64 (matrix MA04 has none) |
| 10 | **Think replay on the head for the Act 2 AIs** | turns "text identical, old run 0 differ" into a V run count at the head; cheap | section 13, step 1 (3,000 cases per AI, seed 20261205) |

## 9. Plainly: could these monsters make Act 2 dungeons easier or harder than the original?

No family is known to be off at the think or stats level (V run, section 1 line 2 and 3). What can still differ is how those rules play out (I):

- **Easier on d2d, if anything:** Black Locusts without stamina drain (D1, size I: removes the run loss in Maggot Lair); shooters if the arrows and bolts miss more (L6, up to 10 percent less damage from 38 percent of the weight); a Greater Mummy that raises fewer or later (D4, D5).
- **Harder on d2d, if anything:** element rolls in whole points inclusive against 256ths top exclusive (D2, a small rounding gain for the monster, about half a point per hit, I); packs that arrive together by cell radius.
- **Either way:** the El side parts as a whole (L15), the cadence loop (L7) and the door mazes (L9).
- **Overall (I):** a factor between 0.85 and 1.2 on hero damage taken in these levels, wider than Act 1 because L15 carries more of the damage here and shooters are a larger share; labelled a guess.

## 10. Bot findings (described, NOT changed)

| id | where | finding | tag |
|---|---|---|---|
| B1 | `internal/data/monsters.go:98`, `internal/combat/threat.go:149`, `internal/combat/fight.go:960` | the Act 1 pass's B1 is stale: `Shooter()` is `Ranged || Shoots`, with `Shoots` set from the MissA and skill columns (`linkMonsterShooters`, `monsters.go:100-112`), so the maggots, Greater Mummy and Radament count as shooters now; 20 of 53 rows still have `rangedtype` blank | V read (our code) + D |
| B2 | `internal/combat/target.go:76` `killFirstNames` | "unraveler" matches the Greater Mummy ids (raise and heal), so they are killed first; Radament (raises, class 229) is not in the list and Skeleton Mage is not a raiser (its SkeletonRaise slot is never cast, V read) | V read |
| B3 | grep of `internal/combat`, `internal/nav` for maggot, burrow, buried, submerge (2026-12-05) | no code models a buried Sand Maggot (cannot be hit while buried; lays eggs every aip5 frames); a hero that targets one wastes swings; effect U | V read (absence), I |
| B4 | no code reads stamina drain from a monster hit; combat survival reads life percent and poison | after D1 is fixed d2d's locusts will drain stamina and the bot's run and kite rules (`internal/env/tuning_combat.go` `KiteDistance 10`, `KiteRetreat 12`) will meet it for the first time | I |
| B5 | `internal/bot/recoveryxp.go:54-56` `areaXPPerKill`, `internal/levelplan/areaxp.csv` | the traced table has rows for ids 47-49 and 55-64 (V run, about 100 to 330 XP per kill at clvl 12 to 16 by `xp_kill_c12` / `xp_kill_c16`), but none for Harem 2 and Palace Cellar 1-3 (51-54), which fall back to 10 x monster level x the level-gap share (a fit, not data) | S + D |
| B6 | drills and quest rows that die in Sewers, Palace Cellar, Maggot Lair 3 (quest-drill-matrix notes 8, 32, 70 to 72) | the deaths are with stand-in heroes of 610 to 1,200 life; they are not evidence of an off monster until the El layer (L15) and flight (L6) are compared | S |

## 11. PR candidates

**No PR candidate.** A candidate needs mismatches before > 0 and after the fix 0 with the existing differential; no emulator job was run (daytime) and D1 has no game-side run yet (the existing harness `mh_rows.py` is a table helper, the runner for the record is monsterhit's D1 design, not built). D1 is the first one to build: a one-field mapping change in `gamedata_load.cpp` and a stamina take in `combat.cpp`, small enough for a private fork branch after the differential proves it.

## 12. Drill recipe for the fork verbs (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md); NOT run

Lab binary only; it shows d2d's side. Each line says what to read and what d2d should show.

- **S1 locust drain (D1):** `debug goto 62` (Maggot Lair 1), `debug spawn swarm2` next to a hero with a known stamina; `step` until it swings; read the hero's stamina: d2d must show no change from the hit (game.exe: falls). Record the stamina per swing.
- **S2 El side parts (D2, L15):** `debug spawn clawviper2` (lightning 5-120 percent) and `sandraider1` (Fire Hit) against a fixed hero with known resists; `step 250`; log the element damage per hit: min, max, mean against MonLvl damage x percent.
- **S3 raise (F12, D4):** `debug goto 56`, `debug spawn unraveler1` with a dead `mummy1` (`debug kill`) in the open and then behind a wall; `step` 100 at a time; the mummy must stand at full life in the open, and not behind the wall if the place test is a line.
- **S4 maggot (F8, D6):** `debug goto 62`, `debug spawn sandmaggot1` and watch `monsters` for the egg, the larvae count and the burrow at under 25 percent life.
- **S5 charge (F13, D7):** `debug goto 58`, `debug spawn clawviper3` at 10 cells in the open, then with a pillar between; count charges started and the swing at the end.
- **S6 Smite (F15):** `debug goto 52`, `debug spawn blunderbore1`; read the stun length on the hero (calc2 of Smite at level 1).
- **S7 flight (D3):** a Skeleton Archer (`sk_archer4`) and a Spear Cat at 8 cells, a fixed hero, 200 steps: launches against hits, with and without a pillar.
- **S8 desert wing (D8):** `debug goto 56`, `debug spawn batdemon1`; read its mode per tick and whether hits land while it is aloft.

## 13. The night run: exact commands, NOT run (HANDOFF)

Write this to the card's handoff and run it only in the 23:00 to 07:00 EST window on the worker host, one job at a time, at `nice -n 19`, after `tools/capacity.sh` admission; agents A and B only. The scratch dir below stands for a directory under the agent's scratch path.

1. **Think replay on the head for the Act 2 AIs** (rank 10; the queen's row `SandMaggotQueen` is replayed from the head's own `mon_ais_coldworm_cases.inc` shape by `mai3_run.sh`, not by `mf2b_gen.py`), the pattern of `tools/emu/mf1_replay.sh`:
   - fresh cases: `PYTHONPATH=FORK/tools/emu:EMU nice -n 19 $PY tools/emu/mf2b_gen.py all 3000 20261205 SCRATCH/act2` (draft, unrun; it wraps the head's `mon_ais.py` harness and keeps every case). Skeleton Mage is in the same list (`mon_ais.py` carries its address `5f96c0`); Skeleton and Skeleton Archer were run at the head in the Act 1 night.
   - the replay program: the head's `tests/monsters/test_monster_ai.cpp` edited exactly as the header of `mf1_replay.sh` says (assert as a counter, an "extra ask" guard, the effect loops bounded, rally pushed, the other mon_ais*_cases.inc empty, names from the generated file); compile with the component include dirs and link `librules.a` as `build2.sh` of the Act 1 run did.
   - count: `python3 -I tools/emu/mf1_count.py` in the work dir (it reads `t/mon_ais_names.inc` and `t/replay.err`); record per AI cases and mismatches. Expect 0 for all (the text is identical); any count above 0 is a new finding, classify with `mai3_mm.py` before calling it one.
   - estimated time: 3 minutes compile, under 1 minute run, generation about 10 minutes.
2. **Mode rate and get-hit length for the 31 ids** (cheap, V run for these rows specifically): `mode_rates.py` and `hit_len.py` with the case file restricted to the 31 ids from `classes.txt` (their harness takes a case list); 0 expected.
3. **D1 differential** (build first): extend the monsterhit D1 runner with a player defender, run `FUN_005a4f50` on swarm2 mode A1, then the record on the player, read stamina; compare with d2d's `rules::monster_blow` as is (it will show the missing take: before > 0). Then the fork branch `didle/monfid2b-locust` with the one-field fix, after = 0, pushed to the private fork remote the same day, never posted.
4. **D2 differential** (El roll units), using the same runner with rows clawviper2 and sandraider1 plus mummy1.

Not to run tonight (needs building): D3, D4, D5, D6, D7, D8.

## 14. Proposed matrix cell texts (fidelity-matrix.md is not edited here)

- **MA01:** "R3 populations include the 31 Act 2 dungeon ids (D, mf2b_classes.py)".
- **MA05:** add "spawn weights of Act 2 dungeons (areaxp rows 47-49, 55-64 V run; Harem 2 and Palace Cellar 1-3 no row)".
- **MA06:** unchanged; add "Act 2 dungeon superuniques (Radament, Bloodwitch, Fangskin, Coldworm, Fire Eye, Leatherarm): inits MATCH, runtime and placement UNTESTED".
- **MA08:** "Act 2 dungeon AIs: 15 run in game.exe at 1,500 cases (covmonai2) 0 differ; head text identical to the run (V read, 18 of 21 bodies, 3 renames); Skeleton Mage never run; head replay planned (monfid2b section 13)".
- **MA09:** "melee element side parts (El1..3) of Act 2 rows UNTESTED (L15, D2); stamina drain of Black Locusts missing in d2d (D1, V read d2d, game I)".
- **MA10:** "Act 2 dungeon missile records V run (skbowarrow4 / 5, skmage1-4, pantherjav2, goospit1 / 2, mummy1 / 2, unholybolt1-3); flight U".
- **MA12:** unchanged; add "Act 2 dungeon door mazes stall (S probes), layout oracle for ids 47-64 missing".
- **MA13:** add "Radament, Fangskin, Coldworm kill steps are quest drills with stand-in heroes (S); skills and death mods untested".
- `docs/coverage/ledger.tsv`: no line added here (nothing was run); the Act 2 AIs of F4 to F15 keep their covmonai2 lines.

## 15. Reproduce

```
bash tools/emu/am_env.sh table levels   > levels.txt
bash tools/emu/am_env.sh table monstats > monstats.txt
python3 -I tools/emu/mf2b_classes.py levels.txt monstats.txt              # section 2
python3 -I tools/emu/mf2b_weights.py levels.txt monstats.txt internal/levelplan/areaxp.csv   # section 3
python3 -I tools/emu/mf2b_killmix.py LOG...                              # run from the lab logs directory; 0.14 percent of kills
git -C FORK show f8aab0e8:components/rules/monsters.hpp > old_monsters.hpp
python3 -I tools/emu/mf2b_thinkdiff.py old_monsters.hpp FORK/components/rules/ai/thinks/act2.hpp FORK/components/rules/ai/thinks/act1.hpp
python3 -I tools/emu/mf2b_chart.py > docs/research/data/act2-b-fidelity-chart.json
```

Counts used: CI corpus cases per AI from `tests/mon_ais_names.inc` and the first field of each case line in `mon_ais_cases.inc`, `mon_ais_act1_cases.inc`, `mon_ais_coldworm_cases.inc` (S).

## 16. Dead ends and limits

- The kill mix is empty for these levels (section 3); the weights are spawn weights with an assumed 100 units for four levels (I).
- `superuniques.txt` has no area column; the level of each superunique is U except Radament (V live, docs/act2.md) and Fangskin and Coldworm by the quest docs (S).
- The Name column of the patched Levels table is shifted against `LevelName`; mapping by `Id` and `LevelName` is what section 2 uses.
- I did not re-disassemble anything; the head's comments cite game.exe addresses I could not re-check here (V read of source, not of the binary).
- The think replay claim for the head rests on a text comparison (V read), not on a run; section 13 step 1 closes it.

## Shared-file lines for the merger

None: BACKLOG, CHANGELOG, INDEX and the status block are generated from the card (title, result, boxes, owns). No `backlog/merge-lines` file.
