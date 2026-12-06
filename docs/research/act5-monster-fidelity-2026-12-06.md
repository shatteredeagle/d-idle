# Act 5 monster fidelity: every class that spawns in Act 5 Normal, game.exe 1.14d vs d2d (card act5fid, 2026-12-06)

> status: research, current. Owner request 2026-12-06 ("do the fidelity matrix for the rest of the acts", Act 5 Normal, Lord of Destruction): does d2d behave like game.exe 1.14d for each Act 5 monster class, Baal, the Ancients, Nihlathak and the Act 5 superuniques, so that none throws our kill rates, danger and gate numbers out of whack? Same method and layers as [act1-monster-fidelity-2026-12-04.md](act1-monster-fidelity-2026-12-04.md). Unlike the Act 1 and Act 2 first passes this one RAN the emulator oracles (worker host, no game, no Wine instance, no d2d slot, no Go change, nothing pushed or posted). Chart data: [data/act5-fidelity-chart.json](data/act5-fidelity-chart.json) (made by `tools/research/act5_chart_gen.py`), population table [data/act5-population.tsv](data/act5-population.tsv).

Tags: **V run** game.exe's own code run under the emulator against d2d's code (counts in this doc, this run unless a trace is named); **V read** read in game.exe's disassembly (address, from the upstream `docs/research/re/` notes) or in the d2d source (file:line, head below); **D** derived from the MPQ tables (`tools/emu/mf5_classes.py`, `am_env.sh table`); **S** an existing trace, upstream proof or earlier audit of ours, not re-run here; **I** inferred; **U** unverified. A claim a PR or a gate could rest on needs V run; everything else is a pointer.

d2d head for this card: branch `didle/rebase-20261205` at `4a766efab` (on the private fork remote, built into a scratch cmake tree, tests on). The Act 1 audit read `c8e3eeeab`, Act 2 `cbd04ef7b`; between `c8e3eeeab` and this head the AI, fight and monster directories changed by 34 files (+3,624 / -791, D git diff), so the Act 1 verdicts are re-checked below where Act 5 reuses an Act 1 AI.

## 1. Answer in ten lines

1. **Class list (D, section 3):** 174 monster ids are named in the `mon` / `nmon` / `umon` columns of the 28 Act 5 levels (Levels.txt Act 4, ids 109 to 136). In Normal only **48 ids in 17 AIs** spawn in the 22 reachable levels (110 to 131); 13 more appear only in the Pandemonium levels 133 to 135, which 1.14d never opens (the cube portals return 0, S monster-ai.md "AncientStatue and the ubers' MonAIs"); 113 are Nightmare / Hell columns only. Plus 24 superunique rows (hcIdx 42 to 65), Nihlathak, the Ancients, Baal and his throne units. They fall into **21 behaviour families** (section 4).
2. **The think matches (V run, section 5):** 34 AIs x 3,000 fresh game.exe cases (seed 20261206) replayed through the head's `rules::mon_think`: 29 AIs 0 differ, including Baal (BaalCrab, his Vile Effigy, tentacles, minions), Nihlathak, Imp, Overseer, Succubus, Blood Lord, Frozen Horror, Death Mauler, Reanimated Horde, Siege Beast, the Minion lines and the Baal wave Subjects. The five with differences are harness artifacts as far as I can tell (D1, D3): the Ancient (468 of 3,000 with the generator's independent distance and spots, 0 act differences once they agree), Putrid Defiler 8, Generic Spawner 7, Catapult Spotter 4, Imp Ride 1.
3. **Stats and cadence rates match (V run):** `boss_level.py` 136,624 cases, 45,348 on Act 5 rows (plain, champion, unique, superunique, minion), 0 differ except one Act 1 Normal champion sub-point case already known; `monstats.py` 2,202 row x difficulty cases equal; `mode_rates.py` 100,000 cases drawn from the Act 5 rows only, 0 differ; `hit_len.py` 110,836 cases 0 differ.
4. **Monster missile records match (V run):** 29,471 cases over 30 Act 5 shooter rows (Imp 1, 2, 4, 5, Burning Dead Archer, Afflicted, Quill Rat among them), physical 0 differ, 8,530 element and poison comparisons 0 differ. Not compared: Madawc's thrown axe (D4) and flight (L6).
5. **Baal's action choice matches (V run):** four of the five upstream oracles (melee 2,048, blocked line 1,536, clear line 1,536, dispatch 1,536 cases) FAIL as shipped at this head and all five (hand predicate 3,840 cases too) pass with one input added (D2: Baal's teleport asks `room_spot` since commit 598158cbd, the oracles predate it). That is a diagnosed harness drift, not a d2d deviation. Clone count 24, portal range 11, target score 10, Korlic 1,024, Madawc 1,152, imp teleport 1,088, imp ride 1,024, catapult 5, spawner 9 and three minion-list oracles: 0 differ.
6. **Verdicts (21 families): 5 MATCH, 0 DEVIATES, 16 UNTESTED.** MATCH needs stats, think and cadence rates V run and no skill effect left uncompared (the Snow Yeti, the Minion lines and the three reused Act 1 shooters). Every other family has a skill, a summon or a quest rule whose EFFECT was never run against game.exe (section 6).
7. **No new d2d deviation is proven.** The Act 1 deviations Arach (883 of 3,000), Fetish (16 of 3,000) and the Foul Crow Nest label persist at the new head (V run, section 5), unchanged in kind. **No PR candidate** (section 9).
8. **The risk is in the layers nobody compared** (section 6): Baal's skill effects and the throne's wave logic (`BaalThrone`, no generator), monster skill effects (Blood Lord Frenzy, Imp bolt / fireball, Death Maul, Impregnate, Arctic Blast, Overseer Whip, the Succubus curses), the attack cadence loop and hit recovery, missile flight, pack integration.
9. **Act 2:** it HAS chart data (four part files and the combined `fidelity-chart-act1-2.json`, 85 families) and matrix rows (MA01, MA04 to MA06, MA08 to MA10, MA12, MA13, ME05, MA18 to MA24, ME07); nothing was missing, nothing built here (section 12).
10. **Bot findings B1 to B4** (section 8, not changed). **Glossary:** no missing term.

## 2. Method

1. **Class list (D):** `bash tools/emu/am_env.sh table levels|monstats|superuniques|monpreset` then `python3 -I tools/emu/mf5_classes.py levels.txt monstats.txt` (adapted from `mf1_classes.py`): every id in `mon`1..10, `nmon`1..10, `umon`1..10 of the rows with Act 4.
2. **Think replay (V run):** `tools/emu/mf5_gen.sh` runs the head's own `tools/emu/mon_ais.py` for the 34 AIs (a copy that keeps EVERY case; the upstream `--dump` keeps at most 6 per outcome shape), 3,000 cases each, seed 20261206, then `tools/emu/mf5_replay.sh` compiles the head's `tests/monsters/test_monster_ai.cpp` with the five edits of `mf1_replay.sh` (count instead of assert) against the head's `librules.a`; `mf5_count.py` counts. **Control:** the head's own committed corpora (12 files, the Oct 2026 generator) replay with 0 mismatches through the same patched test (V run), so the harness itself is sound. The Act 1 AIs Act 5 reuses (Brute, Skeleton Bow, Quill Rat) were replayed with the head's `mon_ais_act1.py` and `mon_ais_pace.py` generators the same way.
3. **Stats, rates, records (V run):** `tools/emu/mf5_oracles.sh` (mode_rates, boss_level, hit_len, with the d2d side `test_mode_rates`, `test_boss_level`, `test_combat` built from the head) and `tools/emu/mf5_mm.sh` (the `mm_diff.py` missile-record oracle with the Act filter moved to Act 5 and the head's poison group translated). `monstats.py` run as shipped.
4. **Upstream Act 5 oracles (V run):** `tools/emu/mf5_up.sh` runs the upstream `ai_*` oracles (compile the case generator against the head's rules library, run, compare with game.exe).
5. **Population (V run):** `tools/emu/mf5_pop.sh` runs game.exe's own room population (`ms_spawn.py`) on Levels 110 to 131 Normal, 12 seeds; `mf5_popsum.py` writes `data/act5-population.tsv`. Result: 50,572 units over 12 seeds (49,213 plain, 56 classes); against d2d's own unit-stat rows (the monsterstats build `ms_d2d_test`, built 2026-11-01, so an older d2d than the head) level, level stat, life range, experience, defence and resists 0 differ, 716 units without a table lookup (spawners and town units), 26 boosted but unflagged. The mean per clear gives the spawn shares used as weights (V run, I that a clear is a kill mix).
6. Per-class game.exe addresses are the upstream notes' (`docs/research/re/monster-ai.md`, `quests-act5.md` in the fork tree); nothing was disassembled again here, so a claim that rests on an address alone is V read of someone else's notes (S).

## 3. The Act 5 class list (D)

Normal levels (Levels.txt Act 4, the LevelName column as the table spells it; area level from `MonLvl1Ex`): 110 Bloody Foothills (24), 111 Rigid Highlands (25), 112 Arreat Plateau (26), 113 Crystalized Cavern 1, 114 Cellar of Pity, 115 Crystalized Cavern 2, 116 Echo Chamber, 118 and 119 Glacial Caves 1 and 2 (all 29), 117 Tundra Wastelands (27), 120 Rocky Summit (37), 121 Nihlathaks Temple, 122 to 124 its Halls of Anguish, Death's Calling and Vaught (33, 34, 36), 125 to 127 Hell1 to Hell3 (39), 128 to 130 Worldstone Keep 1 to 3 (39, 40, 42), 131 Throne of Destruction (43). The brief's "Frozen River" and "Worldstone" units are in these rows under other names (I); no level of that name exists in Levels.txt. MonDen is 0 for Bloody Foothills (its monsters come from `place_group*` presets), Rocky Summit and the Temple Entrance.

| group | ids (D) | AI | Normal areas (D) |
|---|---|---|---|
| Reanimated Horde | reanimatedhorde1 to 5 | ReanimatedHorde | Ice caves 1A, 2, 3A; Temple 1, 2; Baal Temple 1 |
| Siege Beast | siegebeast2 (3 is a superunique host, NM/H id) | SiegeBeast | Barricade 1, Tundra |
| Snow Yeti | snowyeti1, 2, 4 | Brute (Act 1 AI) | Ice Cave 1A, 2A, 3A |
| Minions | minion1, 2, 6, 7; suicideminion6 | Minion, SuicideMinion | Siege 1, Barricade 2, Temple Boss, Baal Temple 2 |
| Succubus, Witch | succubus2 to 5; succubuswitch2, 3 | Succubus, SuccubusWitch | Ice caves, Temple Boss, Baal Temple 1, Throne |
| Overseer | overseer1 to 4 | Overseer | Siege 1, Barricade 2, Hell 2, 3 |
| Imp | imp1, 2, 4, 5 | Imp | Barricade 1, Siege 1, Hell 1, 3, Tundra, Baal Temple 3 |
| Frozen Horror | frozenhorror1 to 3 | FrozenHorror | Ice Cave 1, 2, 3 |
| Blood Lord | bloodlord1, 2, 3, 5 | BloodLord | Ice caves, Hell 1, 2, Temple 1, Baal Temple 3, Throne |
| Death Mauler | deathmauler1 to 3 | DeathMauler | Siege 1, Temple 2, Ice caves 2, 3 |
| Putrid Defiler | putriddefiler1 to 4 | PutridDefiler | Temple 2, Temple Boss, Baal Temple 1, 3 |
| Act 1 AIs reused | sk_archer6, bighead6, quillrat6 | SkeletonBow, Bighead, QuillRat | Siege 1 only |
| Ancients | ancientbarb1, 2, 3 (also superuniques 43 to 45) | Ancient | Rocky Summit (quest) |
| Nihlathak | nihlathakboss (superunique 60, level 65 in the table) | Nihlathak | Halls of Vaught (quest) |
| Baal | baalthrone 543, baalcrab 544, baalclone 570, baaltentacle1 to 5, baalminion1 to 3 (571 to 573), Subjects fallenshaman5 (62), unraveler5 (105), baalhighpriest (557), venomlord (558) | BaalThrone, BaalCrab, BaalCrabClone, BaalTentacle, BaalMinion and the Subjects' own AIs | Throne of Destruction (quest) |
| Engines, spawners | catapult1 to 4, catapultspotter1 to 4, barricadetower, minionspawner1 to 8, evilhut, demonspawner, act5barb1, 2 (not hostile) | Catapult, CatapultSpotter, SiegeTower, MinionSpawner, GenericSpawner, NpcBarb | presets of Siege 1, Barricade 1, 2; quest 5.1 |

Pandemonium-only (13 ids, unreachable in 1.14d, S): megademon6, dkmag3, imp8, swarm5, sandmaggot7, arach7, scarab8, succubus8, succubuswitch9, corruptrogue6, cr_archer8, cr_lancer8, overseer6. Not audited. The 113 NM/H-only ids are out of scope (Normal audit).

Superuniques (D, SuperUniques.txt "Expansion" block): hcIdx 42 Siege Boss (overseer1, Shenk), 43 to 45 the Ancients, 46 Axe Dweller (bloodlord3), 47 Bonesaw Breaker (reanimatedhorde2), 48 Dac Farren (imp3), 49 Megaflow Rectifier (minion1), 50 Eyeback Unleashed (deathmauler1), 51 Threash Socket (siegebeast3), 52 Pindleskin (reanimatedhorde5), 53 Snapchip Shatter (frozenhorror1), 54 Anodized Elite (succubus4), 55 Vinvear Molech (succubuswitch2), 56 Sharp Tooth Sayer (overseer3), 57 Magma Torquer (imp5), 58 Blaze Ripper (deathmauler5), 59 Frozenstein (snowyeti4), 60 Nihlathak, 61 to 65 the Baal Subjects. Mods (D): mostly one or two of 5 Extra Strong, 6 Extra Fast, 7 Cursed, 8 Magic Resistant, 9 Fire Enchanted, 17 Lightning Enchanted, 18 Cold Enchanted; the Baal Subjects (61 to 65) carry one mod each (9, 23, 17, 6, 27) and, with the rows 63 to 65, are boss-flagged hosts.

## 4. Per-family verdict rows

Columns: id (ids); think; skills and missiles; special mechanics; verdict. "Share" is the share of the units game.exe places in a Normal clear of levels 110 to 131 (V run, 12 seeds, section 5 R12): Imp 22.7 percent, Minion line 19.5, Reanimated Horde 14.9, Death Mauler 11.7, Succubus 5.0, Blood Lord 4.8, Frozen Horror 3.4, Brute 2.4, Siege Beast 2.2, Witch 1.9, Overseer 1.8, Defiler 1.4, engines and barbarians 5.8 (F21), Frenzied Ice Spawn 0.4, the Baal units 0.1; the rest (doors, town units) 2.2. F14 to F16 did not appear (Bloody Foothills has MonDen 0; its monsters come from presets), the Ancients, Nihlathak and the superuniques are quest placed. Cell tags are in the chart file. Counts: think 3,000 fresh cases each at the head.

| # | family | think (V run, 3,000) | skills / missiles | special | verdict |
|---|---|---|---|---|---|
| F1 | Reanimated Horde (5 rows) | 0 differ | Self-resurrect@1, Charge@1: effects never compared | rises again after death (how often, life): U | **UNTESTED** |
| F2 | Siege Beast (Crush Biest) and its imp riders | 0 differ | Stomp (do 134, FUN_005d2320), Charge: effects never compared | imp ride init 1,024 cases 0 differ | **UNTESTED** |
| F3 | Snow Yeti (Brute AI) | 0 differ (Act 1 corpus, head) | none | Cold res 75 (D) | **MATCH** |
| F4 | Minion line (Hell Spawn, Slayer, Ice Spawn) | 0 differ | none | Bloodlust / Cry Help reach it as think inputs | **MATCH** |
| F5 | Frenzied Ice Spawn (Suicide Minion) | 0 differ | none | its death effect on the hero never compared | **UNTESTED** |
| F6 | Succubus (4 rows) | 0 differ | Defense Curse, Blood Mana: never compared | curse put on the hero U (matrix MA11 put rule) | **UNTESTED** |
| F7 | Succubus Witch (2 rows) | 0 differ | Amplify Damage, Weaken, Defense Curse, Blood Mana | as F6 | **UNTESTED** |
| F8 | Overseer (4 rows; Shenk's class) | 0 differ | Cry Help (do 128), Overseer Whip (do 131), Healing Vortex, Smite | effects read upstream, not compared | **UNTESTED** |
| F9 | Imp (4 rows) | 0 differ; teleport point 1,088, ride 1,024 | impmiss21/22/24/25 record 0 differ; Imp Bolt, Fireball, Fire Missile skills not compared | | **UNTESTED** |
| F10 | Frozen Horror (3 rows) | 0 differ | Horror Arctic Blast@4/5: record and flight never compared | | **UNTESTED** |
| F11 | Blood Lord (4 rows) | 0 differ | BloodLordFrenzy@1: never compared | | **UNTESTED** |
| F12 | Death Mauler (3 rows) | 0 differ | Death Maul@1 to 3: sequence timing run game-side (S); damage record never compared | | **UNTESTED** |
| F13 | Putrid Defiler (4 rows) | 8 of 3,000 differ (unset skill slot in the scene, I) | Impregnate (do 133): find order checked upstream (S act5_search); state 0x6e and painworm on death never compared | | **UNTESTED** |
| F14 | Burning Dead Archer (SkeletonBow) | 0 differ (pace corpus, head) | skbowarrow6 record 0 differ; flight U | | **MATCH** |
| F15 | Afflicted (Bighead6) | 0 differ | bighead6 record 0 differ; flight U | | **MATCH** |
| F16 | Quill Rat (QuillRat6) | 0 differ (Act 1 corpus, head) | spike6 record 0 differ; flight U | | **MATCH** |
| F17 | Ancient Barbarians (Rocky Summit quest) | 0 act differences when spots and distance agree; 468 with the generator's independent scene (D1); Korlic 1,024, Madawc 1,152 0 differ | Whirlwind@15, Shout@5, Leap Attack@5, throwing axe never compared | altar, wake, statue and death chain of a5q5: read only | **UNTESTED** |
| F18 | Nihlathak | 0 differ | teleport, Corpse Explosion, minion call: never compared | quest marker tries: S upstream oracle | **UNTESTED** |
| F19 | Baal, Vile Effigy, tentacles, minions, throne, wave Subjects | BaalCrab 0, BaalCrabClone 0, BaalTentacle 0, BaalMinion 0, HighPriest 0, Megademon 0, GreaterMummy 0; choice oracles 0 with `room_spot` (D2) | Nova, Inferno, Tentacle, Cold Missiles, Teleport, Clone effects never compared | `BaalThrone` waves and the leave rule: no generator; BaalToStairs: portal range 11 cases 0 differ | **UNTESTED** |
| F20 | Act 5 superuniques and champions | host-row thinks 0 differ | mod runtime effects never compared | boss_level inits 0 differ | **UNTESTED** |
| F21 | Siege engines and spawners | Catapult 0, SiegeTower 0, MinionSpawner 0, NpcBarb 0; Catapult Spotter 4, Generic Spawner 7, Imp Ride 1 differ (I) | | catapult 5, spawner 9, minion list 3 oracles 0 differ | **UNTESTED** |

Count (21 rows): **5 MATCH** (F3, F4, F14, F15, F16), **0 DEVIATES**, **16 UNTESTED**. The three MATCH shooters and the Yeti reuse Act 1 thinks: their think counts are this head's, the Act 1 audit's earlier counts (c8e3eeeab) agree.

## 5. The V run results (this run)

| id | what | game.exe side | d2d side | cases | differ |
|---|---|---|---|---|---|
| R1 | think replay, 34 Act 5 AIs, 3,000 each, seed 20261206 | `mon_ais.py` (head), FUN_005e1540 .. FUN_005fd210 family | `rules::mon_think` at 4a766efab | 102,000 | 0 for 29 AIs; Ancient 468 (D1), Putrid Defiler 8, Generic Spawner 7, Catapult Spotter 4, Imp Ride 1 (D3) |
| R2 | Ancient think with the target spot put `dist` away (`mf5_replay.sh ... tie`) | same | same | 3,000 | 0 act differences; 38 differ only in Talic's Skill1 cast point, which moves with the spot I moved (artifact) |
| R3 | control: the head's committed corpora, all 12 files | their recorded game.exe cases (Oct 2026 generator) | same patched test | the files' own cases | 0 |
| R4 | Act 1 AIs reused, Act 1 and pace corpora, seed 20261206 | `mon_ais_act1.py`, `mon_ais_pace.py` (head) | same | 3,000 each | Brute 0, Quill Rat 0, Skeleton Bow pace 0 (act1 corpus 1,455 are the known label artifact, 0 in the pace corpus); refresh of Act 1: Arach 883, Fetish 16 of 3,000 (kinds as before) |
| R5 | mode rate FUN_00623f50 for 100,000 cases drawn from 194 Act 5 rows (174 level-column ids plus Baal, Nihlathak, Ancient statue and Subject rows) | `mode_rates.py game` | `test_mode_rates --mode-rates` | 100,000 | 0 |
| R6 | boss level, life, defence, exp, to-hit, damage (FUN_00573cb0, 005a2120, 005a4f50) | `boss_level.py game` | `test_boss_level` (real make_boss) | 136,624 (45,348 Act 5 rows: c 11,202, u 16,452, s 8,825, m 8,869) | 1 (fallen1 champion sub-point life, Act 1, known) |
| R7 | monster stat init FUN_006538a0 every row x difficulty | `monstats.py` | python statement of the rule | 2,202 | 0 |
| R8 | get-hit length | `hit_len.py game` | `test_combat --get-hit-length` | 110,836 | 0 (class free inputs) |
| R9 | monster missile record on Act 5 shooter rows (30 rows, 3 difficulties, levels 1..40) | `mm_diff.py` game side | `test_monster_missile` | 29,471 (8,530 element comparisons) | 0 |
| R10 | Baal: clone count 24, portal range 11, target score 10, melee choice 2,048, blocked 1,536, clear 1,536, dispatch 1,536, hand predicate 3,840 | `ai_baal_*.py` | `rules::` Baal think | 10,541 | 0 after `room_spot` supplied (D2); as shipped 4 oracles fail at case 10 / 51 / 49 |
| R11 | Ancients Korlic, Madawc no-skill; imp teleport, imp ride; catapult, spawner, minion detach / remove / retreat | `ai_*.py` | head rules | 1,024 / 1,152 / 1,088 / 1,024 / 5 / 9 / 3 | 0 |
| R12 | population of Levels 110 to 131 Normal, 12 seeds | `ms_spawn.py` | n/a | 50,572 units (49,213 plain) | level, life, exp, defence, resists 0 differ vs the Nov 1 monsterstats build |

## 6. Layers (L1..L14), status at the head

| id | layer | status for Act 5 |
|---|---|---|
| L1 stats rows | V run (R6, R7); population units R12 |
| L2 wake, aidel | S (class-wide, 0 differ) |
| L3 think | V run (R1, R4, R10, R11): act, pace, effects, seed |
| L4 melee roll, to-hit, get-hit | S (the roll oracle draws the range, not the row; I that it is class free) |
| L5 monster missile record | V run for the 30 shooter rows (R9); the skill-launched missiles (Imp Fireball, Arctic Blast, Baal's) go through `andariel_missile` and are not on it (U) |
| L6 missile flight, aim, collision | **U** (as Act 1) |
| L7 attack and cast cadence | rate V run (R5), recovery V run (R8), action frame D, loop **U** |
| L8 movement speed | V run through the moving-mode rate (R5); base 75 percent S |
| L9 path, doors, crowds | **U** |
| L10 hit recovery as defender | length V run (R8), gate S |
| L11 regeneration | V read (stat 0x4a, head fight/strike.cpp:1031); Baal, Nihlathak, Ancients DamageRegen 0 (D) |
| L12 pack integration | **U** (minion lists V run R11; room scan reach, rally, Cry Help radius not) |
| L13 spawn population | V run (R12, game side); d2d generator S MA05 for Acts 1 and 2 only, Act 5 DRLG presets not compared here |
| L14 status effects on monsters | S (freeze, chill, Static Field); curses and poison not re-run |

Skill effects (the Act 5 skills of monster-ai.md "Act 5's monster skills", do 128 to 134 and the Baal / Ancient / Nihlathak ones) form a new open layer **L15**: the think chooses and casts them (V run), what they DO is only read upstream (S) plus the few timing and search oracles above.

## 7. Deviation list for d2d vs game.exe (Act 5)

| id | game.exe | d2d head | tag | differential |
|---|---|---|---|---|
| D1 | Ancient think (dispatch `0x5ef1a0`: Talic, Madawc FUN_005eeda0, Korlic FUN_005ef010) reads the AI-distance parameter (FUN_006416d0, hooked to the case's `dist`) | `ancient()` (`thinks/act5.hpp:367-405`) recomputes it from the unit spots and sizes (`point_apart`); the real feed (`game/ai/act5.cpp:90-98`) passes the same two quantities | V run 468 of 3,000 differ with independent scene draws, 0 act differences with `tie`; equal in play is I (both are the unit-to-target distance less sizes) | yes: `mf5_replay.sh ... tie`; a clean fix is in the generator (tie spots to dist for Ancient), not in d2d. **Not a d2d deviation** |
| D2 | Baal chooses Teleport in the melee, blocked and clear cases the oracles cover | `baal_crab()` (`thinks/act4.hpp:307-390`) teleports only when `input.room_spot` finds a room spot (commit 598158cbd, 2026-11-20); the oracles (`tools/emu/ai_baal_*.py`) predate it and give none, so d2d idled | V run: 4 of 5 oracles fail as shipped (case 10, 51, 49), all five pass (2,048 / 1,536 / 1,536 / 1,536 / 3,840) with `room_spot` set | yes: `mf5_up.sh` (applies the one-line input). Upstream oracle fix, not a d2d fix |
| D3 | Putrid Defiler, Generic Spawner, Catapult Spotter, Imp Ride: the cast skill number / spot in cases where the generated scene leaves a skill slot unset | the row's own skill id | V run 20 of 12,000 (0.17 percent); I that the cause is the scene (the MonStats rows always set the slots) | yes: same replay; to close, give the scene real slots |
| D4 | Madawc's MissA1 `ancient throwing axe` | the oracle's case line breaks on the spaces in the name | V run: 529 of 30,000 cases dropped | yes: quote the name in `mm_diff.py` |
| D5 | monster skill effects (L15) | `fight/`, `ai.cpp` | U | to build: per skill run the do-function (`FUN_005d1800` Cry Help, `FUN_005d1f70` Whip, `FUN_005d2250` Impregnate, `FUN_005d2320` Stomp, the curses, Frenzy, Arctic Blast, Death Maul damage, Baal's skills, Nihlathak's) on a fixture unit and compare the stats / states / missiles it leaves, as `mf2c` plans for Act 2 |
| D6 | `BaalThrone` (MonAI 134, FUN_005ef320: waves, flags, next frame, superunique 61..65 via FUN_005ef210, the leave after five `baalcrabstairs`), `BaalToStairs` (138, FUN_005ef620) | `game/ai/act5.cpp:239-336` (not a `rules::mon_think` row: `thinks.cpp:56` lists both as game side) | V read both; no generator | to build: add `BaalThrone` to `mon_ais.py`'s AIS with a scene of players and monsters within 64, or run `FUN_005ef320` for the wave counter and timing |
| D7 | L6 flight, L7 loop, L9 path, L12 pack integration | as Act 1 | U | the Act 1 plans (act1 doc section 6) apply unchanged |
| D8 | the upstream oracle scripts include `rules/thinks/*.hpp` and `rules/monsters.hpp`, paths that moved in the 2026-11-23 reorganisation | | tooling drift (V run: compile failed) | `mf5_up.sh` adds an include shim; upstream scripts need the new paths |
| D9 | Act 1 deviations at the new head (refresh, not Act 5): Arach 883 and Fetish 16 of 3,000, Foul Crow Nest label | as the Act 1 audit D1, D2 | V run | unchanged; the Act 1 candidate branch `didle/monfid1-arach` is not part of this head |

## 8. Bot findings (described, NOT changed)

| id | where | finding | tag |
|---|---|---|---|
| B1 | `internal/boss/waves.go:10-11,19-21` | the wave classes of waves 1, 2 and 4 are "U (never dumped)". The tables give the Baal Subjects as superuniques 61 to 65 with host classes fallenshaman5 (class 62), unraveler5 (105), baalhighpriest (557), venomlord (558), baalminion1 (571); d2d's `baal_wave = 61 + ai_state` (`game/ai/act5.cpp:281`) and game.exe's FUN_005ef210 (superunique 61..65, S) agree. The bot's waves 3 (557) and 5 (571 to 573) match the table; waves 1, 2, 4 would be 62, 105, 558 if the waves follow the Subject order (the order is I) | D + I |
| B2 | `internal/combat/rules.go:60-91` `monsterRules` | no entry for any Act 5 Normal family: nothing for the Succubus curses, the Imp (teleports, fireball), Death Mauler, Frozen Horror (Cold 75), Blood Lord, Overseer's Whip / Cry Help, Putrid Defiler; only the `unraveler` rule (an NM/H Act 5 id) and the Stygian Doll line touch Act 5 | V read (our code) |
| B3 | `internal/boss/waves.go:13-17,73-74` throne rectangle, clear nodes and `BaalGoneWait` 3 minutes | geometry is Kolbot-derived (S); the throne fight is the most expensive uncompared area (D6) and its leave rule (BaalGoneWait 3 minutes) rests on prior art, not on `FUN_005ef320` | S |
| B4 | `internal/quest/act5.go:43` | class numbers quoted (Shenk overseer1 479, Nihlathak 526, Ancients 540 to 542) equal the tables (D: nihlathakboss 526, ancientbarb1 to 3 540 to 542) | D |

## 9. PR candidates

**No PR candidate.** A candidate needs mismatches before > 0 and after the fix 0 with the existing differential, and a proven d2d deviation. D1 and D3 are scene artifacts, D2 is an oracle input, D4 and D8 are tooling; D5 to D7 have no differential. No fork branch was made.

## 10. Ranked open layers (by expected effect on Act 5 Normal kills and gates; I for the size)

| rank | item | why | closing step |
|---|---|---|---|
| 1 | **D6 Baal's throne**: `BaalThrone` waves, the five wave kinds, Baal's skill effects (Nova, Inferno, Tentacle, Cold Missiles, Teleport, Clone) | Baal is the act boss, the gate of the "solid build" definition and the longest fight; only his choice is compared | add `BaalThrone` and the Baal skills to `mon_ais.py` / a skill-effect oracle (D5) |
| 2 | **L15 skill effects of the common families** (Imp 22.7 percent of the placed units, Minion line 19.5, Reanimated Horde 14.9, Death Mauler 11.7, Succubus and Witch 6.9, Blood Lord 4.8) | they are most of the random damage and the curses change the hero | D5 plan: do-function runs on a fixture, compare states and missiles |
| 3 | **L7 loop and L10 gate** (all families) | one frame of a short swing is 4 to 8 percent | the Act 1 item 2 plan |
| 4 | **Succubus / Witch curses** (Defense Curse, Blood Mana, Amplify Damage, Weaken) | d2d's curse put rule differs for monsters (S MA11); how a monster's curse lands on the hero is untested | an oracle for the curse put on a player (state, length, stat) |
| 5 | **L6 flight** (Imp bolts, Arctic Blast, archers) | shooters and casters are about a fifth of the random spawns | the Act 1 item 3 plan |
| 6 | **Ancients arena rules** (a5q5: altar, wake, statues, portal count) and Nihlathak | one-off fights, quest gates, read upstream only | quest oracles (`quest_rite_object.py` exists, ten cases) |
| 7 | **L12** Cry Help radius, minion lists, rally | Overseer packs, Hell Spawn groups | the Act 1 item 4 plan |

## 11. Drill recipe for the fork verbs (lab binary only; NOT run)

Verbs from docs/forkdbg.md and docs/forkcheats.md; one hidden slot, `--lockstep`, fresh throwaway Sorceress, every call ledgered. Each line says what to read and what d2d should show:

- **S1 areas:** `debug act 5`, then `debug goto` an Act 5 level; `monsters` lists the spawn of the level: compare with `act5-population.tsv` (mean per clear) for the same level id (U for d2d's generator on Act 5).
- **S2 Baal choice (D2):** `debug spawn baalcrab` in the Throne (`debug goto 131`), `step` 25 at a time with `monsters`: one act per think; count teleports against the weights in `thinks/act4.hpp:341-372`.
- **S3 waves (D6):** stand in the Throne, `step` and list `monsters` per 100 frames: which classes arrive per wave (expect hosts 62, 105, 557, 558, 571 to 573, I).
- **S4 skills (D5):** `debug spawn bloodlord1` / `imp1` / `succubus2` 8 cells off, `debug states` before and after each cast, `debug missiles` for the bolts: stat deltas on the hero are the closing evidence (Frenzy rate, Defense Curse length).
- **S5 Ancients:** `debug spawn ancientbarb1` and `monsters`: Whirlwind speed and length against Skills.txt; the arena trigger needs the quest state (`debug` quest verbs U).
- **S6 minions:** `debug spawn overseer1`, hit it, watch `monsters` for the Cry Help command on the minions (radius, duration 100 + 20 per level frames, S).
- **S7 regeneration:** `debug mon set <id> life 3`, `step 250`: Baal, Nihlathak and the Ancients DamageRegen 0 must not regenerate (D).

## 12. Act 2 status and matrix updates

**Act 2 is not missing.** Chart data: `data/act2-a-fidelity-chart.json` (desert), `act2-b-` (dungeons), `act2-c-` (late levels), `act2-d-` (bosses, uniques, merc), combined with Act 1 by `tools/research/build_fidelity_chart.py` into `data/fidelity-chart-act1-2.json`; matrix rows: MA01, MA04 to MA06, MA08 to MA10, MA12, MA13, ME05 carry an Act 2 update and MA18 to MA24, ME07 are Act 2 originated. Rerun in this branch: `python3 -I tools/research/build_fidelity_chart.py` and `check_fidelity_chart.py` (output below). Act 3 has its own standalone chart (`act3-fidelity-chart.json`); Act 5 follows that pattern: `act5-fidelity-chart.json` is standalone (the combiner and its checker are unchanged), validated by `tools/research/check_act5_chart.py`.

Matrix rows: the proposed text is in `fidelity-matrix.md`, new section "Act 5 monster rows (act5fid)" (rows MAF01 to MAF08, so they cannot collide with the row numbers other acts add); the existing MA rows keep their Act 1 / 2 / 3 text.

## 13. Reproduce

```
export D2_SCRATCH=$HOME/.cache/act5fid; for t in levels monstats superuniques monpreset; do bash tools/emu/am_env.sh table $t > $D2_SCRATCH/t/$t.txt; done
python3 -I tools/emu/mf5_classes.py $D2_SCRATCH/t/levels.txt $D2_SCRATCH/t/monstats.txt
cmake -S TREE -B BUILD -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_TESTS=ON -DD2D_BUILD_APPS=ON && ninja -C BUILD rules test_mode_rates test_boss_level test_combat test_monster_missile
tools/emu/mf5_gen.sh TREE GEN 3000 20261206 && tools/emu/mf5_replay.sh TREE BUILD GEN WORK && python3 -I tools/emu/mf5_count.py WORK
tools/emu/mf5_replay.sh TREE BUILD GEN WORK2 tie        # Ancient with spots and dist agreeing
tools/emu/mf5_oracles.sh TREE BUILD OUT TABLES          # R5 R6 R8
tools/emu/mf5_mm.sh TREE BUILD OUT TABLES 30000         # R9
tools/emu/mf5_up.sh TREE BUILD OUT                      # R10 R11
tools/emu/mf5_pop.sh OUT 1-12 && python3 -I tools/emu/mf5_popsum.py monstats.txt OUT/spawn0.tsv > docs/research/data/act5-population.tsv
python3 -I tools/research/act5_chart_gen.py && python3 -I tools/research/check_act5_chart.py
```
TREE = the fork worktree at `4a766efab`; everything runs on the worker host at nice 19 through `tools/agentrun.sh`; results under `~/.cache/act5fid`.
