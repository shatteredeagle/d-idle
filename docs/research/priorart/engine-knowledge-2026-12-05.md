# Decompilation, data and engine knowledge projects: what they answer for d2d fidelity

> status: research, 2026-12-05, card `priorartengine` (docs only, no game, no Go change). Target is classic 1.14d. Companion cards (bots, guides) are covered by other agents and not repeated here.
> Tags: **V** I fetched or cloned the source and read the lines cited (and where our data exists, it agrees), **S** snippet, description or secondary, **I** my inference from what I read, **U** unverified or from memory. D2R only facts are flagged. Licences are quoted from the GitHub API or the LICENSE file. Nothing from these projects is copied into this repo: only names, addresses, structure and short paraphrase. Local read-only clones live outside the repo under `~/d2d-lab/priorart/` (D2MOO, redivivus, libd2, diablo-2-recompilation). Line numbers refer to those clones at the commits in section 1.

## 0. Result in six lines

1. Two projects publish **1.14d function names for the FUN_ addresses we cite**: Redivivus (a 93.8 percent byte matching rebuild of Game.exe, MIT) and d2-recon (a specification with `re/symbols.csv`, 4,609 rows, CC BY 4.0). D2MOO (MIT) annotates 5,802 functions with `1.14d: 0x...` comments, but its bodies come from 1.10f. Of the 68 distinct FUN_ addresses in our Act 1 and Act 2 audits, Redivivus names 68, d2-recon 66, D2MOO 64, all three 62 (V, script over the three maps).
2. Redivivus and d2-recon contain **readable bodies for nearly every function our open questions point at**. Questions b, c, f, h and i are answered (V). Questions a, d, e, g are partly answered: the external text gives the reference sequence, the remaining step is a line by line compare against the d2d head, which I could not do (the fork checkout is not on this box).
3. One **conflict with our audit**: all three sources say FUN_005ded40 is a WALK with path type 13, our audit text says the charge is a run (question a). Either the emulator's act label 6 means something else or the audit text is loose. A five line disassembly settles it.
4. Question f is closed from three sides, and the 400 and 200 case we called not understood is explained: attacker is a prime evil, defender carries the revive flag.
5. A **symbol map import is worth one tooling card** (2081), as a derived address to name table with a licence line, not a copy of the sources.
6. Ten resources are ranked in section 5, each with a proposed To Do card, plus five fidelity closing cards (ids 2081 to 2095, files in `backlog/tasks/`).

## 1. Projects found

Metadata from `gh api repos/O/R` on 2026-12-05 (V). "Read" means I opened files; "listed" means only the description and tree.

| project | what it is | last push | stars | licence | monster AI | skills, missiles | items, drops | read |
|---|---|---|---|---|---|---|---|---|
| jaenster/redivivus (89f39c1) | 1.14d Game.exe recovered as C++ that builds, 93.8 percent of functions byte identical, `.cpp.map` per source file (14,675 functions with name and address) | 2026-12-03 | 93 | MIT | full (AI.cpp, AiThink*.cpp, AiTactics.cpp, 22,565 lines) | full (Skills, Missiles dirs) | full | V |
| IgorKonovalov/diablo-2-recompilation, "d2-recon" (a2912c1) | evidence tagged specification of 1.14d: combat, stats, skills, anim, path, monsters/ai (6,534 lines), items, drlg; `re/symbols.csv` | 2026-11-19 | 12 | docs and symbols CC BY 4.0, code MIT (LICENSE, LICENSE-CODE) | all 150 AI rows, aip meanings, draws in order | catalogue and missile spec | full chain | V |
| ThePhrozenKeep/D2MOO (4c74633) | matching style reimplementation of the 1.10f game logic, with 3,261 functions annotated `1.14d: 0x...` | 2026-12-03 | 214 | MIT | AiThink.cpp 17,826 lines, 111 AI parameter enums | Skill*.cpp, MissMode.cpp | partial | V |
| jaenster/libd2 (00004e6) | clean room Zig 1.14d core: map generation, items, pathfinding, net, saves, DCC formats; C, Rust, Go, npm bindings | 2026-11-02 | 28 | NOASSERTION (file says MIT, jaenster) | none found (grep only) | none | item gen | S (readme, package list) |
| jaenster/d2-dedicated-server | Zig realm and game server, seven engines on the game's own DLLs, 1.14d via wine | 2026-12-02 | 38 | MIT | uses the game's code, no rewrite | same | same | S |
| seperaGG/d2hausos | byte matching decompilation of 1.00 | 2026-12-03 | 8 | MIT | 1.00 only | | | S |
| Virtastic/d2-web | 1.13c engine reimplemented in C++ for wasm | 2026-12-04 | 94 | AGPL-3.0 | unknown | unknown | unknown | S (description); AGPL, do not read for code |
| Lectem/D2.Detours | patch and launcher base of D2MOO | 2026-02-08 | 18 | MIT | no | no | no | S |
| OpenDiablo2/OpenDiablo2 | Go port, archived | 2021-10-21 | 11,115 | GPL-3.0 | none (not a faithful sim) | partial | partial | S |
| AbyssEngine/AbyssEngine | C clean room engine | 2024-04-21 | 337 | MIT | none | none | none | S |
| mofr/Diablerie (Unity), collinsmith/riiablo (Java) | engine remakes, formats and rendering | 2022 and 2025 | 1,249 and 1,114 | MIT, Apache-2.0 | simplified | simplified | simplified | S |
| ladislav-zezula/StormLib | MPQ reader and writer | 2026-11-18 | 670 | MIT | n/a | n/a | n/a | S, standard MPQ tool |
| nokka/d2s (Go), dschu012/d2s (TS), dschu012/D2SLib (C#), krisives/d2s-format, gucio321/d2d2s | .d2s save parsers and format notes | 2022 to 2026 | 163, 108, 67, 138, 6 | MIT, none, MIT, none, GPL-3.0 | n/a | n/a | item bits | S |
| daidodo/diablo_edit, WalterCouto/D2CE | save editors | 2024, 2023 | 295, 86 | MIT, GPL-3.0 | n/a | n/a | n/a | S |
| pvpgn/d2gs109, tesseract2048/d2gs, espenmjos/d2gs, rookmoot/tristramd | D2GS wrappers around the game's own `d2server.dll` / D2GE library (tree listed: wrapper, bnet hash, charlist) | 2015 to 2026 | 25 to 96 | NOASSERTION, none, ?, MIT | none: the real monster code runs inside Blizzard's DLL | none | none | V for d2gs109 tree (59 files, `include/d2gelib/d2server.dll`) |
| pvpgn/pvpgn-server | Battle.net realm emulator | 2026-12-04 | 657 | GPL-2.0 | n/a | n/a | n/a | S |
| blacha/diablo2 | TS clientless map and packet tools | 2023-03-06 | 230 | MIT | n/a | n/a | n/a | S |
| blizzhackers/d2bs | bot core (bot agent covers it) | 2026-11-29 | 1 | none | n/a | n/a | n/a | S |
| d2mods.info MonStats.txt guide (Nefarius, a=360) | column guide, the Phrozen Keep family | web | n/a | n/a | aip described as percent parameters, see section 4 | | | V (fetched 2026-12-05) |
| Project Diablo 2, Median XL | mods, not engine knowledge | n/a | n/a | n/a | out of scope | | | U |

Not found or not searchable: a published Ghidra project for 1.14d other than the two symbol sets above (U; the Redivivus README says its names come from "Ghidra databases", v2139, which are not in the repo). Searches by topic worked (`gh search repos --topic diablo-2`), plain text searches mostly returned nothing.

Caveats on trust (V): Redivivus function bodies are "a faithful reading" only where the byte match status is MATCH (BYTE-MATCHING.md); 6.2 percent of functions do not match yet. Its comments are written by a tool and can be wrong: the function at 0x0057C060 is commented "experience multiplier" but its body is the damage percent table (section 4, f). Treat bodies as primary, names and comments as hints. d2-recon tags every claim [C] (checked by running the game code) or [I] (read only).

## 2. Symbol map: what we get for the FUN_ addresses (question i)

V: I extracted all `FUN_00xxxxxx` addresses from `docs/research/act1-monster-fidelity-2026-12-04.md` and the four `act2-monster-fidelity-*` parts (68 distinct) and looked each up in the three maps (script kept in the scratchpad, not in the repo).

| source | map form | covers our 68 | note |
|---|---|---:|---|
| Redivivus | `Source/**/*.cpp.map`, JSON per function with `name`, `address`, `namespace`, `calledFunctions` | 68 | names like MONSTER_RecalculateCombatStats, mostly meaningful (13,908 of 14,675 look named) |
| d2-recon | `re/symbols.csv` columns address, kind, name, signature, confidence (C or I), subsystem, evidence | 66 | evidence path per row; 4,609 rows |
| D2MOO | `1.14d: 0x...` comment above each function, 5,802 distinct | 64 | names are the 1.10f ones, so best for structure and ordinals |

The names agree in meaning for nearly all rows. Sample, V (same address, three names):

| addr | our docs | Redivivus | d2-recon | D2MOO |
|---|---|---|---|---|
| 5a4f50 | record builder | MONSTER_RecalculateCombatStats | MonAttackStats | MONSTERMODE_UpdateModeAttackStats |
| 57b7d0 | damage build | DAMAGE_CalculateOffensiveDamage | COMBAT_BuildDamage | SUNITDMG_FillDamageValues |
| 57c060 | damage percent | DAMAGE_CalculateExperienceMultiplier (comment wrong) | COMBAT_DamagePercent | rule inside SUNITDMG_CalculateTotalDamage, no own address |
| 57c1e0 | reductions | DAMAGE_ApplyDefensiveReduction | COMBAT_ApplyReductions | SUNITDMG_CalculateTotalDamage |
| 57cb00 | hit recovery gate | DAMAGE_ShouldSkipHitRecovery | GetHitRoll | SUNITDMG_ShouldSkipHitRecovery |
| 5a7c20 | mode set | MONSTERAI_ExecuteLifecycleTransition | MonSetMode | D2GAME_ModeChange |
| 5ded40 | charge move | MONSTERAI_CommandWalkToUnitPathType13 | MonAiWalkToUnitType13 | AITACTICS_WalkToTargetWithPathType13 |
| 5f4510 | Arach think | AITHINK_Fn1_Arach | AiArach | AITHINK_Fn026_Arach |
| 5f53e0 | Fetish think | AITHINK_Fn1_Fetish | AiFetish | AITHINK_Fn030_Fetish |
| 5fd470 | corpse line test | AI_Monster_ValidateSkillAtPosition | MonSkillTargetOk | MONSTERSPAWN_CheckSkillPlacement |
| 5a6920 | monster regen tick | RegenAndPsnDecreaser | MonRegenEvent | D2GAME_MONSTER_ApplyStatRegen |

Disagreements to keep in mind (V): 57d4f0 is DrainItemDurability in D2MOO, ProcessCombatQueueEntry in Redivivus, DeliverQueued in d2-recon (the d2-recon one matches our use); 57cee0 is ExecuteMissileDamage / GetHitCalculation / GetHit; 5b1cf0 is SetupBossMods in D2MOO and OnCreateAttachQuests in Redivivus. The names are therefore a lookup aid, not proof: the body decides.

Is an import worth a tooling card? Yes, small: card 2081 builds `docs/research/data/d2-symbols-1.14d.tsv` (address, three names, source lines) from local clones through a script, with the attribution lines the licences ask for (Redivivus asks to credit it for `.cpp.map` use, d2-recon is CC BY). It turns every `FUN_` in our docs into a searchable name and shows where two sources disagree. The data is addresses and names, no code.

## 3. Question table

| q | question | answered? | one line |
|---|---|---|---|
| a | Arach charge run or walk, Spider Lay target | Spider Lay V; charge CONFLICT | all three sources: walk with path type 13, cast with no unit |
| b | El types `stam`, `mana`, stat ids, units | V | stats 0x3e/0x3f mana, 0x40/0x41 stamina, points shifted left 8 at the roll, taken off the hero, 0 below 256 |
| c | melee poison for long rows | V formula; the Q14 arithmetic was corrected by decomp56 (a percent of the level's damage first) | stat is 10 times min and max, length 2 times El duration, per frame 256ths |
| d | Fetish extra back-off | S: reference sequence given | one escape ask per think at the state change |
| e | spray sequence length SQ against SC | lead (I) | SQ ends on a different predicate and a different length source |
| f | merc damage on boss rows 50, 35, 25 | V | FUN_0057c060, `HireableBossDamagePercent` of DifficultyLevels, run checked by d2-recon |
| g | Vampire think mismatch | S: reference text | full body in two sources, slot 0 or 3 is a 50 percent roll |
| h | monster regen while the hero is away | V | no regen while away: life kept if under 7,500 frames, else full |
| i | symbol map | V | section 2 |

## 4. Per question answers

### a. Arach: charge, Spider Lay

- Spider Lay target. V. Arach step 8 calls the skill use with no unit and no point: D2MOO `AI/AiThink.cpp:2799-2805` (`UseSkill(..., nSkill[0], 0, 0, 0)`), d2-recon `docs/specs/monsters/ai/catalogue.md:889` ("SpiderLay, no target", row R26). Matches our game.exe finding (41 of 1,500). Redivivus has the same function at `Source/D2Game/Monster/Ai/AI.cpp:2442`.
- Charge. All three say the approach is `WalkToTargetWithPathType13`: it sets a path override of 13 (D2MOO `PATHTYPE_TOWARD_FINISH`, `D2Common/include/Path/Path.h:32`) and then moves with mode WALK (D2MOO `AI/AiTactics.cpp:408-417`, Redivivus `Monster/Ai/AiTactics.cpp:845-849`, d2-recon symbol `MonAiWalkToUnitType13`, catalogue `Walk13`). Nothing in the three makes it a run. Our audit says "charge is a run (FUN_005ded40)" with 723 of 3,000 differing at act 6. Reading: the emulator oracle may print act 6 for a mode change that starts as walk and is promoted by the velocity override, or the audit wording is loose. I cannot decide from sources. Proposed check (card 2091): disassemble 0x005DED40 and its callee for the mode argument; run the existing Arach cases and print the mode requested. Until then the fork branch `didle/monfid1-arach` that sets `MonAct::run` should be re read: external text says the head's "walk + state 2" is closer than "run" (I, U on the bytes).
- Also from the sources (I): retreat after a lay uses `StepAway(t, 8, 0)` and stops above 75 percent life (d2-recon R26 steps 2 and 9). That may be the 101 residual "back-off that cannot set off": check step 2's `v14` state against the head.

### b. El drain types, stat ids, units

V, three sources agree.
- The record builder is FUN_005a4f50: D2MOO `D2Game/src/MONSTER/MonsterMode.cpp:162-352`, Redivivus `Source/D2Game/Monster/Monsters.cpp:3874` onward, d2-recon `docs/specs/combat/damage.md:352-355`. For El slot i with ElMode equal to the mode and chance roll passing, type 7 (mana) writes stat 62 and 63 (0x3e, 0x3f) with the plain min and max after level scaling, type 8 (stamina) writes 64 and 65 (0x40, 0x41), type 6 life 60 and 61 (0x3c, 0x3d), type 9 stun only stat 66. Stat ids counted from D2MOO `D2Common/include/D2StatList.h:68-80` (enum order, STAT_INVALID excluded) and d2-recon text. Matches the ids in our audit.
- The hit: stats are in points. The roll shifts them left 8 (`<< 8`, 256ths) and scales by srcdam over 128: Redivivus `Source/D2Game/Unit/SUnitDmg.cpp:94-107` and `:721-727` (monster attacker that is not a merc, hit flag bits 4, 8, 0x10 not set), D2MOO `D2Game/src/UNIT/SUnitDmg.cpp:477-535`. A max below 8 (that is under 1/32 point) rolls nothing.
- Applied to the defender: mana minus mana leech, stamina minus stamina leech, each set to 0 when the result is below 256 (one point): D2MOO `SUnitDmg.cpp:1310-1337`, d2-recon `docs/specs/combat/delivery.md:330-331`. So the loss is capped at what the hero holds and a remainder under one point is forfeited.
- Caution (d2-recon, V): the unique mod Mana Burn writes the same stats times 256 (`delivery.md` B4, 226 of 226 logged hits), an El row writes the plain value. Do not reuse the mod's unit for El rows. d2-recon tags the El drain types [I] for "never applied in the logs", so the live evidence is only the code reading, which three sources share.
- Consequence for d2d (I): the d2d mapping of `mana` and `stam` to nothing is a real gap and the fix is a one field mapping plus a subtraction at delivery, as the audit planned.

### c. Poison for long rows

V. Poison El rows: stat 57 = 10 times min, stat 58 = 10 times max, stat 59 = 2 times the El duration (D2MOO `MonsterMode.cpp:320-324`, Redivivus `Monsters.cpp` poison case near line 3990, d2-recon `damage.md:353`, 298 applications logged [C]). In the hit the poison roll takes no `<< 8`: it is the per frame figure in 256ths (Redivivus `SUnitDmg.cpp:747-760`, D2MOO `SUnitDmg.cpp:598-633`), length is `poisonlength`, divided by `poison_count` when above 1. Application sets `hpregen` of the new state to minus that figure for the length (D2MOO `SUnitDmg.cpp:1471-1516`, d2-recon `delivery.md` D4). Total HP lost over a poison is figure times length divided by 256, so min 10 times ElMin times 2 times ElDur over 256, in 256ths of a point. This is what the Q14 arithmetic must reproduce; I could not check the "thousands of life points" claim without our row values (U). Two further facts that matter for long rows (V): the figure is also added to the hit's total damage once (D2MOO `SUnitDmg.cpp:939`), and poison length is cut by `item_poisonlengthresist` and the damage by poison resist (`SUnitDmg.cpp:780-781`). A longer poison with a higher figure does not stack: a state with a larger per frame damage is kept, a smaller new one is dropped (D2MOO `:1488-1496`, d2-recon D4).

### d. Fetish one extra back-off

Reference sequence, V (two sources): state 1 turns to state 2 on `loop > aip(3)` and life above `aip(4)`; in that same think it makes ONE escape call with distance 14 and path override 2, velocity 50, then returns (D2MOO `AiThink.cpp:3380-3390`, Redivivus `AI.cpp:2944` onward). In state 2 with the target within 12 it asks again each think and resets to state 0 when the ask fails. d2-recon R30 and machinery T30 agree. d2d asks one more than game.exe in 14 of 3,000 cases; the likely extra ask is a second call at the state change or one on the first state 2 think (I). Card 2094 compares the d2d think line by line with this text.

### e. Spray sequence length, SQ against SC

Lead, I. d2-recon `anim/timing.md` section G (lines 450-510) documents the monster sequence mode (14): its length comes from the MonSeq rows (`frames` equal row count, length shifted 8), the position advances one step per frame from the sequence record not from animdata, and the end test is `+0x48 < 1`; a non sequence mode ends on `+0x48 <= +0x44 + (i16)+0x4C` (F2, `timing.md:420-422`, [C] over 1,453 advances). D2MOO shows two different start and update functions (`MonsterMode.cpp:1617-1660` for SQ, `1262-1380` for SC) and the sequence update ends at the frame cycle before it runs the action. A one frame difference between SQ and SC therefore has two plausible causes: the end predicate, or the row count off by one (G1 note: loading adds 1 per row to length and frames). It does not decide 19 against 18 by itself. Card 2095: compute the SQ end tick from the AndrialSpray MonSeq rows with the d2-recon formulas and compare with the 215 of 226 windows.

### f. Boss row damage percent (FUN_0057c060)

V, closed. The function is the damage percent applied to the five damage rows: 100 for same unit, 17 when the defender is a player and the attacker is a player, a hireling or carries unit flag bit 31 (revive), 25 for hireling against hireling, DifficultyLevels `HireableBossDamagePercent` when a hireling hits a boss row (value 100 if the difficulty record is missing), 200 or 400 when the attacker is a prime evil and the defender carries bit 31 (200 for a hireling defender). Sources: Redivivus `SUnitDmg.cpp:956-1012` (comment wrongly calls it XP), D2MOO `SUnitDmg.cpp:828-846` (`dwHireableBossDmgPercent` at offset 0x38 of the difficulty record, `D2DataTbls.h:93`), d2-recon `combat/reductions.md:111-149` with logged runs: 50 Normal (2 events), 35 Nightmare (78), 25 Hell (33) for the mercenary against Andariel, and the 200 case 154 of 154 (Andariel hitting the merc). This matches the 50, 35, 25 in our audit and explains the 400 and 200 case we filed as not understood (card skdefenders-trace Q10): attacker class flag is the prime evil test (D2MOO calls it IsPrimeEvil), defender flag is the revived unit. The 400 and 25 branches were not reached live, d2-recon emulated them over 2,500 cases.

### g. Vampire think

Reference text, S for the mismatch. Full body in D2MOO `AiThink.cpp:2901-3050` and Redivivus `AI.cpp:2617-2750`. Facts that bear on "7 casts where game.exe's slot is 0, 1 or 2 and d2d's 3": skill flags come from `aip(5)` (bit 1 = slot 0 or 3, bit 2 = slot 1, bit 4 = slot 2); the slot 0 against slot 3 choice is a 50 percent seed roll in four places; the cast target is the nearest hostile found by `FindTargetAndDistance` (not always the think target) and only within 20; slots 1 and 2 are gated by a cooldown counter set to 11 after a cast and by `aip(4)`; below 33 percent life it enters state 2 and flees with a run bonus capped 0 to 120. The draw order matters for seeds: a mismatch of the first 30 percent roll against the `aip(1)` roll order would show as slot differences. Card 2094 lists the compare points. d2-recon catalogue R28 only points to machinery T28 (not read here).

### h. Regeneration while the hero is away

V, closed. Rooms leave play and their monsters are stored with life and max life and the game frame. On the next entry (restore) the life is kept only when fewer than 7,500 frames (5 minutes at 25 per second) passed; otherwise life is set to max (Redivivus `Source/D2Game/Unit/SUnitInactive.cpp:797`, D2MOO `UNIT/SUnitInactive.cpp:196-205`, d2-recon `docs/specs/drlg/lifecycle.md:100`, [C] run:2026-10-17-lifecycle). No regeneration tick runs while stored. The regen stat itself: maximum life shifted 8 times `DamageRegen` right 12 (D2MOO `MONSTER/Monster.cpp:236`, d2-recon `monsters/stats.md:245`), zero when hp times DamageRegen is under 16 (B8), and the regen event is armed on the first damage (D2MOO `SUnitDmg.cpp:1396-1402`) and re arms itself each frame until life is full (`MonsterMode.cpp:589-690`). The d2mods guide agrees: DamageRegen is per frame, `(REGEN x HP) / 4096` (V, fetched, https://www.d2mods.info/forum/kb/viewarticle?a=360). Action for d2d: the head must restore full life after 7,500 frames away and keep stored life below that (compare `rules` room restore); card 2092.

### i. Symbol map

See section 2. The import card is 2081.

### Other columns the audits flagged unknown

- `aip1` to `aip5`: the d2mods guide only says "parameters in percent to the AI code" (V). The real meanings are per AI: D2MOO has 111 named enums (`AiThink.cpp`, grep `enum D2C_.*AIParams`, e.g. Arach at 2688, Fetish 3312, Vampire 2890) and d2-recon's catalogue gives a table for each row ("aip(1) in melee range chance of A1", R26). Card 2083 imports them as a table.
- `El` types: names are in `D2Common/include/D2Combat.h:13-26` (none, fire, ltng, magic, cold, pois, life, mana, stamina, stun, rand, burn, freeze).
- `DamageRegen`: see h. `srvmissile`: D2MOO reads `wSrvMissileA`, `B` of the skill row (e.g. `SKILLS/SkillAma.cpp:519-523`), the d2mods guide does not mention the column (V). Side parts "side part units": points in the stat, 256ths in the roll, as in b.

## 5. Ten most valuable resources, ranked

Score is the number of questions a to i the resource helps with (answered or leads), then depth.

| rank | resource | questions | why | card |
|---:|---|---:|---|---|
| 1 | d2-recon `diablo-2-recompilation` (CC BY / MIT) | a to i (9) | every function body as tagged pseudocode with logged runs, symbols.csv, aip tables; the only one with [C] run evidence | 2082 |
| 2 | Redivivus (MIT) | a to i (9) | the real 1.14d bodies in C++, names for all 68 addresses | 2081 |
| 3 | D2MOO (MIT) | a to d, f to i (8) | readable bodies, 1.14d address on 5,802 functions, 111 aip enums, struct layouts | 2083 |
| 4 | d2mods MonStats guide (Nefarius) | b, c partial, h (3) | column meanings, DamageRegen formula; secondary for 1.14d | 2084 |
| 5 | libd2 (Zig) | none directly; population and drlg oracle | independent clean room drlg, items, pathfinding; no monster AI | 2085 |
| 6 | d2-recon `docs/findings` run records | a, e, g leads | the checking runs (command lines, logs) we can repeat | 2086 |
| 7 | Redivivus `.cpp.map` call graphs (`calledFunctions`) | i, callers | a call graph, replaces our `skdef_callers.py` style runs | 2087 |
| 8 | D2MOO `D2Common` structs and `D2DataTbls.h` | f, column names | field names and order of MonStats, Skills, Missiles, DifficultyLevels | 2088 |
| 9 | pvpgn/d2gs109 and jaenster/d2-dedicated-server | none for AI | confirms the server runs Blizzard's own DLL, so no re implemented AI exists there; the dedicated server could be a headless oracle host | 2089 |
| 10 | .d2s parsers (nokka/d2s, D2SLib) and StormLib | tooling | saves and MPQ for our snapshot tools; not fidelity | 2090 |

### Proposed cards (To Do, reserved range 2080 to 2099)

Files are in `backlog/tasks/` in this branch: `owns:` lists new files only, `exclusive: []`, no ADR or glossary touched. Card 2080 is this research.

| id | card | owns | work | done when |
|---|---|---|---|---|
| 2081 | symbolmap | `tools/research/build_symbol_map.py`, `docs/research/data/d2-symbols-1.14d.tsv` | join Redivivus maps, d2-recon csv and D2MOO comments by address, attribution header, no code | covers the 68 FUN_ addresses, disagreements listed |
| 2082 | reconintake | `docs/research/priorart/recon-intake.md` | read d2-recon missiles, anim, monsters/ai machinery for L6, L7, L12 | each rank 5 to 8 item of the open items doc has a source line or "none" |
| 2083 | d2mooaip | `docs/research/data/aip-meanings-1.14d.tsv` | the 111 AI enums as table, cross checked with d2-recon rows | 10 sampled rows verified |
| 2084 | monguide | `docs/research/data/monstats-columns-d2mods.md` | column meanings from the d2mods guide for the columns our audits flagged | each flagged column has text or "absent" |
| 2085 | libd2probe | `docs/research/priorart/libd2-probe.md` | read libd2 drlg and monpop packages as an oracle for population (MA04, MA05) | one verdict per Act 2 level id 41 to 74 question |
| 2086 | reconruns | `docs/research/priorart/recon-runs.md` | list d2-recon run records for Arach, Fetish, Vampire, sequences that we can repeat | table with command, log, our counterpart |
| 2087 | calledgraph | `tools/research/callers_from_map.py` | query tool over `.cpp.map` `calledFunctions` | answers "who calls FUN_x" for the 68 addresses |
| 2088 | structnames | `docs/research/data/d2moo-struct-names.md` | MonStats, Skills, Missiles, DifficultyLevels field names and offsets from D2MOO | table, offsets checked against two d2-recon rows |
| 2089 | serverhost | `docs/research/priorart/dedicated-server-oracle.md` | assess jaenster/d2-dedicated-server as a headless game host (no run) | go or no go with limits |
| 2090 | savetools | `docs/research/priorart/save-and-mpq-tools.md` | choose one d2s parser and StormLib use | recommendation with licence |
| 2091 | arachwalk | `docs/research/priorart/arach-walk-check.md` | disassemble 0x005DED40, replay Arach with the mode logged | result says run or walk |
| 2092 | inactiverestore | `docs/research/priorart/room-restore-reference.md` | restore rule (7,500 frames) against the d2d room restore | deviation yes or no with test input |
| 2093 | elreference | `docs/research/priorart/el-rows-reference.md` | formulas of section 4 b, c as an oracle spec for `mf2a_el.py` | reviewed by the emulator owner |
| 2094 | thinkcompare | `docs/research/priorart/fetish-vampire-compare.md` | line compare of d2d Fetish and Vampire with the reference text | mismatch cases classified |
| 2095 | seqend | `docs/research/priorart/sq-end-tick.md` | SQ end tick from MonSeq rows with d2-recon G formulas | explains or refutes 19 against 18 |

Order: 2091, 2093, 2094, 2095, 2092, 2081 first (they close open fidelity items); 2082 and 2086 next; the rest are convenience.

## 6. Dead ends and limits

- GitHub text search for "diablo2 ..." returned nothing, topic search worked. The search rate limit (30 per minute) hit once. There may be projects without topics that I did not find (U).
- The private d2d fork checkout was not on this box, so questions a, d, e, g could not be compared against the d2d head; the sources give the reference text only.
- Phrozen Keep forum pages were not fetched (not reachable by search); the d2mods guide (same community) was.
- I did not read libd2 sources, d2-web or OpenDiablo2 bodies, only metadata (S).
- D2MOO is 1.10f: where 1.14d changed behaviour (e.g. the unified Game.exe), D2MOO bodies can be stale. Where D2MOO and Redivivus agree and d2-recon logged runs, the confidence is high; D2MOO alone is S.
- Our emulator runs remain the authority on conflict with these texts (rule in the open items doc): section 4 a is such a conflict and is parked in card 2091.
