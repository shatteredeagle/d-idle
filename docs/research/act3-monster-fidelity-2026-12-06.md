# Act 3 monster fidelity: every class that spawns in Act 3 Normal, game.exe 1.14d vs d2d (card act3fid, 2026-12-06)

> status: research, current. Owner request 2026-12-06: does d2d behave like game.exe 1.14d for each Act 3 Normal monster family, so that no off-behaviour monster throws kill rates, danger and gate numbers out of whack? Same method and layers as `act1-monster-fidelity-2026-12-04.md` (Act 1, with its night run) and the four Act 2 parts. Docs and `tools/emu` scripts only: no game, no Wine instance, no d2d slot, no Go change, nothing pushed or posted. Unlike the four Act 2 parts this one RAN the emulator: fresh game.exe think cases for 37 AIs against the fork head, a monster mode-rate differential on the Act 3 classes, and game.exe's own Act 3 room population against d2d's stat rows. Acts 4 and 5 are other cards.

Tags: **V run** game.exe's own code run under the emulator against d2d's code (this run, counts given); **V read** read in the game.exe disassembly (address) or in the d2d source (file:line, fork head below); **D** derived from the MPQ tables (`tools/emu/mf3_classes.py`, `am_env.sh table`); **S** an existing trace or upstream proof of ours (named, not re-run); **I** inferred; **U** unverified. A claim a PR or a gate could rest on needs V run; everything else is a pointer.

d2d side: the fork worktree on branch `didle/navtruth-20261204`, head `c8e3eeeab` (on the private fork remote; no new fork work in this card, nothing to push). The think replay and the mode-rate run use that head's own library and test source. The population compare uses the monsterstats build (an older upstream tree; the stat rows are the same code, S act1 C6), so for stats it is V run against that build, equal at the head by I.

## 1. Answer in ten lines

1. **Class list (D):** 72 monster classes appear in game.exe's own Act 3 room population (Levels.txt ids 75 to 102; 57 are named in the Normal `mon` columns, the rest are minions, traps, the Water Watcher, the Council, Mephisto and his dummy spirit; 12 town and quest rows are excluded), in **34 behaviour families** (section 4).
2. **Stats match at unit level (V run, new):** game.exe's own population of the 28 Act 3 levels, 12 seeds, 31,466 units: 29,429 plain units show 0 differences in level, life range, experience, defence and the six resists against d2d's rows (`ms_spawn.py` vs `ms_d2d_test`; the 242,220 row cases of monster-stats-trace R1 already covered every row, S).
3. **Think matches for 33 of 37 AIs (V run, new):** 3,000 fresh game.exe cases per AI (seeds 20261206 and 20261207, 129,000 cases with the Wraith pace run) replayed through the head's `rules::mon_think`. 28 of the 37 are the first own run at the head of AIs that Act 3 uses and earlier traces covered at an older d2d (Mosquito, Thorn Hulk, Zakarum Zealot and Priest, Frog Demon, Fetish Shaman, Fetish Blowgun, Mephisto, High Priest, Hydra, Tentacle, Tentacle Head, the arrow traps, Vampire, Corrupt Archer, Baboon, Sand Raider, Claw Viper, Sand Leaper, Swarm, Scarab, Mummy, Greater Mummy, Pin Head, Vulture, Bat Demon, Sand Maggot) at the fork head: **0 of 3,000 differ for every one**; Zombie, Blood Hawk, Brute, Corrupt Rogue and Skeleton (re-run on fresh seeds) are 0 as well.
4. **Three think deviations remain, all known from Act 1 (V run):** Arach 832 of 3,000 (charge is a run in game.exe, Spider Lay at no unit), Fetish 13 of 3,000 (one extra back-off ask), and one new input class: Will-o-Wisp 52 of 3,000, all at dance state 5 with word 3 equal to 0, which the dance never sets (I); with word 3 at 1 or more, 325 of 325 are equal.
5. **Cadence (V run, new):** the monster mode rate (`FUN_00623f50`) of the 68 Act 3 classes: 100,000 cases, **0 differ**. The get-hit length is class-free (S, 110,836 cases, 0 differ). Action frame (tables, D) and the fight loop stay U.
6. **Verdicts, 34 families: 8 MATCH, 5 DEVIATES, 21 UNTESTED** (section 4). Weighted by game.exe's own unit mix: MATCH 30.7 percent of units, DEVIATES 29.6, UNTESTED 39.8.
7. **One new proven-by-read deviation on a busy pack (V read of game.exe and of the head; effect I), and one claimed deviation withdrawn:** D1 (the **Fetish Shaman's FetishAura**, do 111, `FUN_005ce670`) is NOT a deviation: game.exe never applies the state (`FUN_005ce670` skips a unit when the hostility test `FUN_00554200` is non-zero and `FUN_005c3420` then passes only when that same test is non-zero; 1,008 shaman and fetish pairs run natively, none got the state; V read, V run), so d2d matches by omission. D2 the **Mosquito's skill** (do 107, `FUN_005cda00`) is a strike that heals the mosquito; d2d has no do-function 107, so the 40 percent of melee thinks that cast it do nothing.
8. **The El side parts of types mana, stamina and stun are dropped by d2d (V read, D3):** Dark Shape and Gloam (mana), Hell Swarm and Mosquito (stamina), the Thorn Hulk's 100 percent stun: 11.0 percent of units. 33.9 percent of units carry a numeric El side part whose roll was never differenced (MA19).
9. **No PR candidate** (section 9): D1 and D2 are read on both sides, but the existing harnesses have no case that exercises them (mismatches before > 0 must be shown by a differential; none exists yet). Arach is the one with a replay count; it was a candidate on a private branch in the Act 1 card and does not reach 0.
10. **Bot findings B1..B4** (described, not changed, section 10). **Glossary:** no missing term.

## 2. What was run (V run) and how to repeat it

All on the worker host, nice 19, started through `tools/agentrun.sh`, no game. Seeds 20261206 (Act 3 AIs, population, mode rates) and 20261207 (Tentacle family, traps, Skeleton, Corrupt Rogue).

| step | command | result |
|---|---|---|
| class list (D) | `bash tools/emu/am_env.sh table levels / monstats / superuniques`, then `python3 -I tools/emu/mf3_classes.py levels.txt monstats.txt` | section 3 |
| think cases from game.exe | `tools/emu/mf3_gen.sh a\|b\|c OUT SEED` (runs the fork head's `mon_ais_act1.py` with a list of AIs: upstream's `mon_ais.py` scenes, game.exe's thinks hooked at the helpers, 3,000 cases per AI) | 37 AIs generated, all `ok` |
| think replay at the head | the head's `tests/monsters/test_monster_ai.cpp` with the five Act 1 night-run edits (count instead of abort; list in `mf1_replay.sh`), compiled by `tools/emu/mf3_build.sh` against the head's `librules.a` (no `components/rules` commit after the library build, V read of `git log`), then `python3 -I tools/emu/mf3_count.py WORK` | section 5, counts per AI |
| mode rate (L7 part) | `tools/emu/mf3_modes.sh OUT 100000 20261206`: `mode_rates.py gen` with the class drawn from the 68 Act 3 rows (`mf3_modegen.py`), `mode_rates.py game` (game.exe `FUN_00623f50`), the head's `test_mode_rates --mode-rates`, `compare` | **100,000 cases, 0 differ** |
| population and stats | `tools/emu/mf3_pop.sh OUT 1-12` (= `ms_pop.sh` on Levels 75 to 102: game.exe's room population with the stat setters hooked, against `ms_d2d_test` rows), then `mf3_popsum.py` | 31,466 units, 29,429 plain, 0 differ; table `data/act3-population.tsv` |
| monster missile gates | `mon_missile.py --tables` on the 1.14d tables (old d2d, S) | section 6 |
| disassembly | `tools/emu/mai2_dis.sh ADDR N`; do-function table 0x7322b0 (entries 4 bytes) | D1, D2 |

Check that the replay can fail: Arach differed in 832 cases, Fetish in 13, Wraith in 516 (its `keep` y label, see 5.2), Will-o-Wisp in 52: the replay is not a no-op. 1,426 mismatch lines were printed, equal to the sum of the counted cases.

## 3. Class list (D, `mf3_classes.py`)

Normal `mon` columns of Levels 75 to 102 (Kurast Docktown has none; NumMon 3 per level except Durance 3):

| lid | area | Normal ids | game.exe units per clear (V run, 12 seeds) |
|---|---|---|---|
| 75 | Kurast Docktown | town (towners, 23.0 units, out of scope) | 23.0 |
| 76 | Spider Forest | baboon3, mosquito1, thornhulk1, fetish2, fetishblow2, foulcrow4 | 323.1 |
| 77 | Great Marsh | frogdemon1, frogdemon2, thornhulk2, zombie4, fetishshaman2, willowisp1 | 326.2 |
| 78 | Flayer Jungle | fetish3, fetishshaman3, fetish4, fetishshaman4, vulture4, frogdemon3, fetishblow3 | 431.8 |
| 79 | Lower Kurast | baboon4, sandleaper4, vulture3, zealot1 | 96.3 |
| 80 | Kurast Bazaar | thornhulk3, swarm4, zealot2, cantor1 | 150.5 |
| 81 | Upper Kurast | vulture4, zealot3, cantor2, thornhulk3 | 114.2 |
| 82 | Kurast Causeway | sandraider4, baboon5, cantor3 | 5.9 (Normal: almost empty) |
| 83 | Travincal | cantor3 x2, vampire2; the six Council members, three of which spawn (U) | 108.6 |
| 84, 85 | Spider Cave, Spider Cavern | arach3, arach4, batdemon2, sandmaggot4 | 56.0, 58.9 |
| 86, 87, 90 | Swampy Pit 1 to 3 | mummy4, bonefetish4, bonefetish5, batdemon2, willowisp1, zombie4 | 61.0, 61.8, 79.1 |
| 88, 89, 91 | Flayer Dungeon 1 to 3 | fetish3, fetishshaman3, fetish4, fetishshaman4, batdemon3, wraith5, fetishblow3, bonefetish3 | 85.6, 95.8, 70.8 |
| 92, 93 | Sewers 1, 2 | mummy4, mosquito2, mosquito4, batdemon3, unraveler4, bonefetish4, frogdemon3 | 165.6, 13.9 |
| 94, 95, 96 | Ruined Temple, Disused Fane, Forgotten Reliquary | brute5, corruptrogue5, arach5, vampire2 | 28.0, 22.1, 21.9 |
| 97, 98, 99 | Forgotten Temple, Ruined Fane, Disused Reliquary | clawviper5, scarab5, batdemon4, cr_archer5 | 31.5, 17.8, 30.5 |
| 100, 101 | Durance of Hate 1, 2 | mummy5, vampire3, blunderbore3, bonefetish5 | 50.7, 64.8 |
| 102 | Durance of Hate 3 | vampire4 x2; Mephisto | 26.8 |

Row data (D; the script prints AI, level, Velocity / Run, skills and Normal resists per id; the facts used here): zombie4 Drowned Carcass (Zombie 22), foulcrow4 Cloud Stalker (Blood Hawk 22, Vel 6), brute5 Wailing Beast (23), sandraider4 Infidel (Fire Hit), wraith5 Dark Shape (8/8), corruptrogue5 Flesh Hunter (8/12), baboon3 to 5 (Run 13 / 13 / 14), sandmaggot4 Giant Lamprey (goospit4, MagottUp / Down / Lay), clawviper5 Serpent Magus (Serpent Charge), sandleaper4 Tree Lurker (Leap), swarm4 Hell Swarm (Swarm Move), scarab5 Albino Roach (Jab, DamageRegen 6), mummy4 / 5, unraveler4 Horadrim Ancient (Resurrect2, Bestow, UnHolyBolt), vulture3 / 4, mosquito1 / 2 / 4 (Mosquito), willowisp1 Gloam (Chain Lightning, Vel 15), arach3 to 5, thornhulk1 to 3 (MonFrenzy), vampire2 to 4 (four skills), batdemon2 to 4, fetish2 to 4 / bonefetish3 to 5 (SkeletonRaise or none), fetishblow2 to 4, fetishshaman2 to 4 (FetishInferno, FetishAura, Resurrect2), cr_archer5 Flesh Archer (cr_arrow5), blunderbore3 Mauler (Smite), zealot1 to 3 (Run 8 / 9 / 11), cantor1 to 3 (ZakarumHeal, ZakarumLightning, MonTeleport, MonBlizzard), frogdemon1 to 3 (frogfire / frogpois, Submerge, Emerge). Not in any `mon` column but in the population: tentacle1 to 3 and tentaclehead1 to 3 (Water Watcher limb and head, 3.8 percent of units, levels 83 and 86 to 91), skeleton5 Horror (minions of the Ancient, levels 92 and 93), the two arrow traps (2.9 percent), Mephisto's dummy spirit (level 102), council members 1 to 3 (level 83: 4 units of each class per clear in game.exe's population, 12 in all, with the six uniques among them; which spawn U), the Act 3 hireling and towners.

Superuniques of Act 3 (D, `superuniques.txt` class column; area I from public knowledge, the DS1 preset is U): Web Mage the Burning (arach4), Witch Doctor Endugu (fetishshaman4), Stormtree (thornhulk3), Sarina the Battlemaid (corruptrogue5), Icehawk Riftwing (batdemon3), the six Council members Ismail Vilehand, Geleb Flamefinger, Bremm Sparkfist, Toorc Icefist, Wyand Voidfinger, Maffer Dragonhand (councilmember1 to 3, three spawn per game, U which). Mephisto (class 242) is the act boss.

## 4. Per-family verdict rows (34 families; weights = share of game.exe's units, V run)

Full cells (11 layers each, tags, counts) are in `docs/research/data/act3-fidelity-chart.json` (generated by `tools/research/act3_chart_gen.py`, checked by `check_act3_chart.py`). Columns here: share of units, think (this run), what is open, verdict.

| # | family | ids | share % | think (this run) | open or deviating | verdict |
|---|---|---|---:|---|---|---|
| F1 | Flayer line (Fetish AI) | fetish2 to 4, bonefetish3 to 5 | 22.1 | 13 of 3,000 differ (extra ask) | SkeletonRaise spawn U; FetishAura is not a deviation (D1, game.exe never applies it) | **DEVIATES** (small) |
| F2 | Flayer dart (Blowgun AI) | fetishblow2 to 4 | 12.3 | 0 of 3,000 | flight U (blowgun record V run, S) | **MATCH** |
| F3 | Flayer Shaman | fetishshaman2 to 4 | 3.1 | 0 of 6,000 | FetishAura is not a deviation (D1: game.exe never applies it; V read, V run); Inferno record, Resurrect2 outcome U | **UNTESTED** |
| F4 | Zakarumite, Faithful, Zealot | zealot1 to 3 | 6.8 | 0 of 3,000 | none | **MATCH** |
| F5 | Sexton, Cantor, Heirophant | cantor1 to 3 | 1.5 | 0 of 3,000 | lightning, blizzard records; heal, teleport effects U | UNTESTED |
| F6 | Thorn Hulk line | thornhulk1 to 3 | 4.3 | 0 of 3,000 | stun side part dropped (D3, game I); MonFrenzy by value U | UNTESTED |
| F7 | Preserved Dead, Cadaver | mummy4, 5 | 4.0 | 0 of 3,000 | poison conversion (MA20), corpse cloud mod (MA21) | UNTESTED |
| F8 | Horadrim Ancient and Horrors | unraveler4, skeleton5 | 1.1 | 0 of 6,000 | raise outcome, UnHolyBolt row, poison conversion | UNTESTED |
| F9 | Hell Buzzard, Winged Nightmare | vulture3, 4 | 3.9 | 0 of 3,000 | flyer path U | **MATCH** |
| F10 | Cloud Stalker | foulcrow4 | 3.9 | 0 of 3,000 | none | **MATCH** |
| F11 | Drowned Carcass | zombie4 | 3.8 | 0 of 3,000 | cold side part roll (MA19) | UNTESTED |
| F12 | Poison Spinner, Flame Spider, Spider Magus | arach3 to 5 | 3.6 | **832 of 3,000** | charge run, Spider Lay unit, side part roll | **DEVIATES** |
| F13 | Fiend, Gloombat, Blood Diver | batdemon2 to 4 | 3.2 | 0 of 6,000 | lightning side part roll | UNTESTED |
| F14 | Hell Swarm | swarm4 | 2.8 | 0 of 3,000 | stamina side part dropped (D3, game I); Swarm Move | UNTESTED |
| F15 | Water Watcher limb and head | tentacle1 to 3, tentaclehead1 to 3 | 3.8 | 0 of 6,000 | tentaclegoo record, flight | UNTESTED |
| F16 | Night Lord, Dark Lord, Blood Lord | vampire2 to 4 | 2.2 | 0 of 3,000 | fireball and missile records, cold side part roll | UNTESTED |
| F17 | Sucker, Feeder, Blood Wing | mosquito1, 2, 4 | 1.7 | 0 of 3,000 | **skill do 107 missing (D2)**; stamina side part (D3) | **DEVIATES** |
| F18 | Swamp Dweller, Bog Creature, Slime Prince | frogdemon1 to 3 | 1.7 | 0 of 6,000 | frogfire, frogpois records; Submerge, Emerge | UNTESTED |
| F19 | Gloam | willowisp1 | 1.6 | 52 of 3,000 at an unreachable input (I) | **mana side part dropped (D3)**; dance, chain lightning records | **DEVIATES** |
| F20 | Arrow traps | trap-vertmissile, horzmissile | 2.9 | 0 of 6,000 | trap missile record, flight | UNTESTED |
| F21 | Jungle Hunter, Doom Ape, Temple Guard | baboon3 to 5 | 1.4 | 0 of 3,000 | fast runner path U | **MATCH** |
| F22 | Flesh Hunter | corruptrogue5 | 1.2 | 0 of 6,000 | none | **MATCH** |
| F23 | Flesh Archer | cr_archer5 | 0.6 | 0 of 3,000 | row-5 record and flight U | **MATCH** |
| F24 | Albino Roach | scarab5 | 1.2 | 0 of 3,000 | Jab, buglightning mod, lightning side part | UNTESTED |
| F25 | Tree Lurker | sandleaper4 | 1.1 | 0 of 3,000 | Leap landing U | UNTESTED |
| F26 | Mauler | blunderbore3 | 0.8 | 0 of 3,000 | Smite effect U | UNTESTED |
| F27 | Giant Lamprey | sandmaggot4 | 0.8 | 0 of 6,000 | goospit4 record, lay and burrow loop | UNTESTED |
| F28 | Serpent Magus | clawviper5 | 0.6 | 0 of 3,000 | Serpent Charge, cold side part | UNTESTED |
| F29 | Wailing Beast | brute5 | 0.6 | 0 of 3,000 | none | **MATCH** |
| F30 | Dark Shape | wraith5 | 0.6 | 0 of 3,000 (pace corpus) | **mana side part dropped (D3)** | **DEVIATES** |
| F31 | Infidel | sandraider4 | 0.04 | 0 of 3,000 | Fire Hit | UNTESTED |
| F32 | High Council (6 uniques, 3 spawn) | councilmember1 to 3, hydra1 to 3 | 0.5 | 0 of 6,000 | skills, Hydra record, mods | UNTESTED |
| F33 | Mephisto | mephisto, mephistospirit | 0.3 | 0 of 3,000 | six skill records, block gate (S) | UNTESTED |
| F34 | Act 3 superuniques and champions | arach4, fetishshaman4, thornhulk3, corruptrogue5, batdemon3 rows | n/a | class thinks | runtime mods, placement (DS1) | UNTESTED |

Count: **8 MATCH** (F2, F4, F9, F10, F21, F22, F23, F29), **5 DEVIATES** (F1, F12, F17, F19, F30), **21 UNTESTED**. Per-family notes on stats: every row V run (population). Resist numbers in the rows are the Normal `ResXx` columns (D): Hell Swarm physical 90 and lightning 40, Wraith physical 60 and poison 50, Gloam physical 40 and lightning 50, Preserved Dead poison 70, Horror fire 20 / lightning 60 / poison 50, Mephisto fire 33, lightning 33, cold 25, poison 50.

## 5. Think replay detail (V run, fork head, 3,000 cases per AI)

### 5.1 Counts

All other AIs: **0 differ** (the harness AI names; an AI with an "other" think was run twice and is counted once): Baboon, Bat Demon (own and other think, 6,000), Blood Hawk, Brute, Claw Viper, Corrupt Archer, Corrupt Rogue (6,000, two seeds), Fetish Blowgun, Fetish Shaman (own and other, 6,000), Frog Demon (own and other, 6,000), Greater Mummy, High Priest, Hydra, Mephisto, Mosquito, Mummy, Pin Head, Sand Leaper, Sand Maggot (own and other, 6,000), Sand Raider, Scarab, Skeleton, Swarm, Tentacle, Tentacle Head, Thorn Hulk, Trap-LeftArrow, Trap-RightArrow, Vampire, Vulture, Zakarum Priest, Zakarum Zealot, Zombie. Wraith is run in the pace corpus (0 of 3,000).

| AI | differ | verdict |
|---|---:|---|
| Arach | 832 | DEVIATES (known, Act 1 D2) |
| Fetish | 13 | DEVIATES (known, Act 1 14) |
| Will-o-Wisp | 52 | unreachable input (5.3) |
| Wraith (act-file corpus) | 516 | label (5.2); pace corpus 0 of 3,000 |

### 5.2 Wraith label
The 516 are the `keep` y label of the Act 1 audit (a `keep` act carries the mode the game sets; d2d's Think does not). `mon_ais_pace.py Wraith 3000 20261206` normalises it and gives 0 of 3,000.

### 5.3 Will-o-Wisp: 52 differ, all at dance state 5 with word 3 equal to 0
In every one of the 52 the case is the five-wisp dance (state 5), word 3 = 0, and game.exe wanders where d2d stands or ends the dance (`act3.hpp` will_owisp, `kFiveSteps[0]`, `kFiveCasts[0]` = {0, 0}). The dance's own effects set word 3 to the wisp's place plus 1 (1 to 5; d2d comment at `act3.hpp:443`, the case lines carry the same effects), so word 3 = 0 in state 5 is a generator input, not a reachable state (I). Of the 383 state-5 cases, 325 have word 3 at 1 or more and **all 325 are equal**; 58 have word 3 = 0 and 52 of those differ. Chart: think MATCH on reachable inputs, tag V run, note carries the 52.

## 6. Layers (the Act 1 layers L1 to L14, Act 3 status)

| id | layer | status for Act 3 |
|---|---|---|
| L1 | stats rows, level, life, exp | **V run, 0 differ** (population 29,429 plain units; rows S 242,220). Boss rows (flag byte non-zero) are outside the plain compare: mephisto and the Council use the same function, S |
| L2 | wake radius, aidel | S (141,088 and 55,268 cases, 0 differ); Mephisto 15 / 10 / 6 frames and the Council 15 are D |
| L3 | think act and pace | **V run, 37 AIs, 0 differ except Arach, Fetish, Gloam (5.3); Wraith label (5.2)** |
| L4 | melee roll, to-hit, get-hit | S (100,000 / 100,000 / 100,672, 0 differ) |
| L5 | monster missile record | S for the rows in the 49-row table (blowgun, leapknockback, vampire firewall and meteor, unholybolt 1 to 3, goospit 1 to 3); **U for the Act 3 rows: cr_arrow5, fetishinferno1, frogfire, frogpois, tentaclegoo, goospit4, chainlightning and willowisplightningbolt, monsterlight, monblizcenter, chargedstrikebolt, primepoisoncloud, the Mephisto missile, mephfrostnova, the Hydra missile, the trap spikes, VampireFireball and VampireMissile** |
| L6 | missile flight, aim, collision | U (upstream "1 of 59 flights verified", S) |
| L7 | cadence | **mode rate V run, 100,000 Act 3 cases, 0 differ**; get-hit length S; action frame D; fight loop U |
| L8 | movement speed | S (122,646 x 2 seeds); runners Run 8 to 14, flyers and leapers path U |
| L9 | path, doors, crowds | U (Kurast is an outdoor town grid; Travincal door and crowd) |
| L10 | monster hit recovery gate | U |
| L11 | regeneration | V read (head applies it per frame, `fight/strike.cpp:1031`); DamageRegen 2 for most rows, 3 Arach / Ancient / Vampire, 4 Thorn Hulk / Mauler, 6 Albino Roach, 0 Mephisto and the Council (D) |
| L12 | pack integration (room scan, rally) | U; Act 3 has the largest rallying group in the game: the Flayer packs (shaman plus fetishes plus darts) |
| L13 | spawn population | **game.exe's own population V run (12 seeds)**; d2d's population for Levels 75 to 102 not compared (the outdoor generator is "0 verified of 102", MA04) |
| L14 | status effects on monsters | S; poison and stun not re-run |

## 7. Questions answered (Q1..)

| Q | Answer | Address / source | Tag |
|---|---|---|---|
| Q1 | Which monster ids does game.exe place in Act 3 Normal, and in what numbers? | `ms_spawn.py` over lids 75 to 102 (room population of `objgroups.quest_stubbed`, stat setter hooked), table `data/act3-population.tsv`: Fetish AI 21.9 percent, Blowgun 12.2, Zealot 6.7, Thorn Hulk 4.3, Mummy 4.0, Vulture 3.9, Blood Hawk 3.8, Zombie 3.7, Arach 3.5, Bat Demon 3.2, Shaman 3.1 | V run |
| Q2 | Do d2d's stat rows equal game.exe's for them? | 31,466 units, 29,429 plain: 0 differ in level, stat 0x1f defence, experience, life range, six resists; 69 row ids seen | V run |
| Q3 | Do d2d's thinks equal game.exe's? | section 5: 37 AIs, 129,000 cases, 33 AIs 0 differ | V run |
| Q4 | Does the monster mode rate equal? | `FUN_00623f50` vs `rules::monster_mode_rate`: 100,000 cases on the 68 Act 3 classes, 0 differ | V run |
| Q5 | What does a Fetish Shaman's FetishAura do? | skill row id 25 `fetishaura` state: stat `attackrate`, overlay `fetish_aura` (States.txt, D); do-function table 0x7322b0 entry 111 = `FUN_005ce670` (V read): scans the units in the skill's area through `FUN_0056c210`, filters through `FUN_005c3420` (a monster type 1 that is alive and not flagged, class range 0x73 to 0x77), and calls `FUN_0056ebe0` with state 0x19 on each | V read; amount of the attackrate stat I |
| Q6 | Does d2d cast it? | no do-function 111 in `skills.hpp`; `ai.cpp:801-813` lists it among the skills no think casts ("FetishAura and Duriel's Holy Freeze (auras)"); grep for `FetishAura` in the head: that comment only | V read |
| Q7 | What does the Mosquito's skill do? | do 107 = `FUN_005cda00` (table entry): looks up the skill and target, builds a strike record (`FUN_0056e170`, `FUN_0056e0c0`), applies it with `FUN_0057c6c0` and `FUN_0057cee0`, then adds a share of the damage to the mosquito's life (stat 6, `FUN_00625480` / `FUN_00627260`, capped at max life `FUN_00625d10`) | V read (0x5cda00..0x5cdc02); the share and the animation I |
| Q8 | Does d2d? | `skills.hpp` has 105, 106, 108, 109, 110, 112 but no 107; `ai.cpp:1748` stands a skill with neither a sequence path nor a plain function, and `seq_mosquitoskill` is a sequence, so the animation plays and the effect is none | V read |
| Q9 | Which El side-part types does d2d keep? | `gamedata_load.cpp:205-210` `kEl = fire, ltng, cold, pois, mag`; any other type (mana, stam, stun, life, rand) is -2 / -3; `monsters.cpp:320-321` keeps mode and chance, no effect | V read |
| Q10 | Which Act 3 rows carry such a type? | Dark Shape A1 mana 70 percent 50 to 107; Gloam A1 mana 40 percent 14 to 64; Hell Swarm A1 stam 90 percent 78 to 92; Mosquito A1 stam 60 / 70 / 90 percent 357 to 562; Thorn Hulk A2 stun 100 percent, duration 7 | D |
| Q11 | Is Mephisto's think equal? | 3,000 of 3,000 (this run), 3,000 (S covmonai2); aidel 15 / 10 / 6; hurt = (100 - life percent) / 5, case kept in state 3 (S covmonai2) | V run |
| Q12 | Does a player's melee blow block on Mephisto? | MonStats `NoShldBlock` 1, `ToBlock` 20: gate A opens, 20 percent block in game.exe (S decomp43 B2); state of that rule at the head not read here | S, U |

## 8. Deviation list (d2d head vs game.exe)

| id | game.exe rule | d2d head rule | tag | differential |
|---|---|---|---|---|
| D1 | FetishAura (do 111, `FUN_005ce670`): state `fetishaura` (stat attackrate) on the fetishes about the caster | no do-function; never cast | **not a deviation**: game.exe also applies nothing (hostility test `FUN_00554200` non-zero skips the unit; `FUN_005c3420` then passes only when that same test is non-zero); V read, V run, 1,008 pairs, none got the state | no (withdrawn; see `act3-fetish-aura-2026-12-07.md`) |
| D2 | Mosquito skill (do 107, `FUN_005cda00`): a strike plus life gain for the mosquito | no do-function 107: the 40 percent of melee thinks that choose Skill1 (aip4) do nothing | V read both; size I (d2d EASIER) | yes, to build (~3 h): call the function on a spawned mosquito and a player unit, record damage, hit mode and life gain; oracle = d2d: none |
| D3 | El side parts of type mana, stam, stun applied on a hit (stats written by `FUN_005a4f50`, applied by `FUN_0057aa60`; act2 c D1 read for mana) | typed as -2: mode and chance kept, no effect | V read d2d; V read game for mana (S), I for stam and stun | yes (existing method): `FUN_005a4f50` then `FUN_0057aa60` on a hit, rows Dark Shape, Gloam, Hell Swarm, Mosquito, Thorn Hulk; oracle = the hero's mana, stamina, stun stats. Also closes MA18, MA19, MA20 |
| D4 | Arach: charge is a run (`FUN_005ded40`), Spider Lay at no unit | walk plus state 2; Spider Lay at a unit | V run 832 of 3,000 | yes: this replay (`mf3_gen.sh`, `mf3_build.sh`), fork branch `didle/monfid1-arach` (101 residual on the Act 1 corpus, so not a PR) |
| D5 | Fetish: one fewer back-off ask in 13 cases | one more ask | V run 13 of 3,000 | yes: same replay; effect 0.4 percent of Fetish thinks |
| D6 | Will-o-Wisp state 5 word 3 = 0: wander | stand or end of dance | V run 52 of 3,000 at an unreachable input | yes; **none** for reachable inputs (325 of 325 equal) |
| D7 | Council and Mephisto skills (Hydra, ZakarumHeal, Prime Lightning, Prime Bolt, Prime Poison Nova, Mephisto missile, Frost Nova, Blizzard): records, levels, rates | read on the d2d side (`ai.cpp` 2814, 144 path, 22 nova, 99 poison nova) | U | yes, to build: `mm_launch.py` bring-up with these rows (the launch table is the 49-row Q4 table); needs the Durance or Travincal scene |
| D8 | L6 flight, aim, collision of every shooter (Blowgun 12.2 percent, wisps, frogs, vampires, cantors, tentacle heads, traps) | engine in `fight/` | U | to build (Act 1 item 3) |
| D9 | L7 action frame and fight loop; L10 hit recovery gate | `npc_timing` | U (rate V run) | to build (Act 1 item 2) |
| D10 | L12 room list reach for rally, dying scan, corpse search (Flayer packs, Fetish raise) | cell radius | U | to build (Act 1 item 4) |
| D11 | Act 3 family mods and unique runtime effects (mummy corpse cloud, scarab buglightning) | read, same shape | U (S act2 d) | to build |
| D12 | Mephisto block gate | head state not read | S, U | the decomp43 differential exists (`mb_block.py`) |

## 9. PR candidate

**No PR candidate.** D1 and D2 are proven by reading both sides but nothing in the existing differentials exercises them: the think replays compare the choice (the act), and both sides choose the same skill; the effect of a skill (a state, a strike) is in the do-function, which no harness here runs. A PR needs mismatches before > 0 and 0 after on a differential; the two harnesses described under D1 and D2 do not exist yet (about 3 h each; they follow the `d9_revive.py` and `msk_*` patterns). D4 (Arach) has a count but its fork branch leaves 101 unexplained of 3,000 on the Act 1 corpus, so it was not proposed; the Act 3 corpus has 832 before. Nothing was added in the fork checkout; nothing to push.

## 10. Bot findings (described, not changed)

| id | finding | where | tag |
|---|---|---|---|
| B1 | The "stygian doll" rule only matches `fetish5`, `fetish7`, `fetishblow5`, `fetishblow7`, `fetishshaman5`, `fetishshaman7`; Act 3 Normal's Undead Stygian Doll (`bonefetish5`, 1.6 percent of units in Swampy Pit and Durance) is not matched; whether it explodes on death is U | `internal/combat/rules.go:66-72` | V read, U |
| B2 | `Ranged` is `rangedtype`, blank for the Fetish Shaman, Horadrim Ancient, Giant Lamprey, tentacle head, Mephisto and the Council, all of which shoot; the decision uses `Shooter()` (Ranged or Shoots), so the question is only whether `Shoots` is set for those rows (not read here) | `internal/data/monsters.go:46, 98, 154` | V read, U |
| B3 | Gates and kill rates measured on d2d for Flayer Jungle (431.8 units a clear, the busiest level) and the Flayer Dungeons are optimistic by D3: no mana, stamina or stun drain, and Mosquito strikes missing (I); D1 (pack buff) is not a deviation | `internal/task/act3.go:182-183` gate text (clvl 24 for the Council), `docs/contracts` numbers for Act 3 | I |
| B4 | Mephisto and the Council are "melee" to the bot's step-back (rangedtype blank, S covmonai2 B1); the Council kill budget is 15 minutes with no number behind it | `internal/data/monsters.go:122`, `internal/task/act3.go:183` | S |

## 11. Ranking of the open layers by expected effect on Act 3 kills

Shares are of game.exe's own unit mix (V run); effect size is I.

| rank | item | why | closing step |
|---|---|---|---|
| 1 | L7 fight loop (D1 FetishAura withdrawn: not a deviation) | the Flayer line, dart and shaman are 37.6 percent of units; the attack cadence in frames is untested | the fight-loop cadence run (Act 1 item 2) |
| 2 | L6 missile flight and the Act 3 records (blowgun 12.2 percent, 31.3 percent of units shoot) | the dart is the most common ranged attacker of Normal Act 3; flight and records beyond the 49 rows are U | extend `mm_launch.py` rows (`monsterlight`, `fetishinferno1`, `frogfire`, `frogpois`, `tentaclegoo`, the trap spikes) and the Act 1 flight item |
| 3 | D3 and MA19: El side parts | 33.9 percent of units carry a numeric side part; 11.0 percent carry a type d2d drops (mana, stamina, stun) | one differential on `FUN_005a4f50` and `FUN_0057aa60` (D3) |
| 4 | D2 Mosquito, Mauler Smite, Albino Roach Jab, Tree Lurker Leap, Sand Raider Fire Hit | skill effects with no value comparison (4 to 5 percent of units) | per-skill do-function runs (MA23) |
| 5 | L12 pack scan reach and L9 path in Kurast | Flayer rally; Kurast streets and Travincal crowds | Act 1 items 4 and 7 |
| 6 | Mephisto and Council skill records (D7) | one boss row and six uniques decide the act gate; the think is equal, the spells are U | `mm_launch.py` bring-up in Durance 3 |
| 7 | d2d's Act 3 population and layout against the 31,466 units (L13) | the outdoor generator is "0 verified of 102" (MA04) | per-room d2d spawn compare |

## 12. Drill recipe for the fork verbs (U to confirm later; nothing run here)

Lab binary and verbs: `docs/forkdbg.md`, `docs/d2d-fork.md`, `docs/forkcheats.md`. Throwaway character, `--no-save`, `debug spawn <monster> [n]`, `monsters` to list ids, `debug mon set <id> life N maxlife N` to hold a monster, `debug stat 6` and `8` to read life and mana, `dump stats`, `debug missiles`, `step 1` per tick.

1. **D1 / F1 / F3 (FetishAura; withdrawn, game.exe applies nothing, so the expected result is no state on either side):** `debug spawn fetishshaman2 1`, `debug spawn fetish2 3`; `dump` the fetishes' states each 25 frames while the shaman idles near them; expect none (d2d). On the lab Wine game (not run): the `fetishaura` state (id 25) on the fetishes after the shaman's first A1 cast. Then count A1 swings per 100 frames on a held hero (`debug mon set` life high), with and without the shaman.
2. **D2 / F17:** `debug spawn mosquito1 1`; hold the hero in melee for 2,000 frames; count Skill1 casts (the sequence `seq_mosquitoskill`) and damage events: game.exe strikes on 40 percent of thinks and the mosquito's life rises; d2d casts and nothing happens.
3. **D3:** `debug spawn wraith5 1` and `thornhulk1 1`; read `debug stat 8` (mana) and the stun state after a hit; `debug stat 11` stamina against `swarm4` and `mosquito1`.
4. **L6:** `debug spawn fetishblow2 4` at 8 and 20 cells; `debug missiles` per tick (speed, position, hit frame) against a Wine run.
5. **F33 / F32:** `debug spawn mephisto 1` in Normal: actions per 100 frames (aidel 15), which skill rows fire (`debug missiles` names), Frost Nova ring, Blizzard; the Council: `debug spawn councilmember1 1`.
6. **F19 dance:** `debug spawn willowisp1 5`, watch the AI words through `dump` (word 3 never 0 in state 5).

## 13. Matrix-cell updates (applied to `fidelity-matrix.md` by this card; the same text is the proposal)

Rows MA06, MA08, MA09, MA10, MA12, MA13, MA18, MA19, MA23 and MA24 carry an "UPDATE 2026-12-06 (act3fid)" tail; two rows are new. Text:

- **MA06:** Act 3 superuniques (Web Mage the Burning, Witch Doctor Endugu, Stormtree, Sarina, Icehawk Riftwing, the six Council members): class thinks V run 0 differ; inits S; runtime hooks and DS1 placement U.
- **MA08:** Act 3: 37 AIs, 3,000 fresh game.exe cases each against the fork head (seeds 20261206 and 20261207): 0 differ for 33, deviations Arach 832, Fetish 13, Will-o-Wisp 52 at an unreachable input, Wraith 516 label (0 in the pace corpus); the first own runs at the head of the 20 AIs the earlier traces ran at upstream f8aab0e8.
- **MA09:** monster mode rate of the Act 3 classes 100,000 cases 0 differ (V run); El side parts: Act 3 has five numeric rows of types dropped by d2d (D3).
- **MA10:** Act 3 monster records beyond the 49-row table (cr_arrow5, fetishinferno1, frogfire, frogpois, tentaclegoo, goospit4, chainlightning and willowisplightningbolt, monsterlight, monblizcenter, chargedstrikebolt, primepoisoncloud, the Mephisto and Hydra missiles, trap spikes, VampireFireball, VampireMissile) U.
- **MA12:** Act 3 unit mix V run: game.exe 31,466 units over 28 levels; Kurast streets, Travincal crowd and the swamp levels U.
- **MA13:** Mephisto: think 3,000 of 3,000 V run; six skills and the block gate U; the Council: think V run, skills U.
- **MA18:** Act 3 users: Dark Shape and Gloam (mana), Hell Swarm and Mosquito (stamina), Thorn Hulk (stun): 11.0 percent of Act 3 units.
- **MA19:** Act 3 numeric side parts: Preserved Dead, Cadaver, Horadrim Ancient, Drowned Carcass, Spinners, Fiends, Vampires, Slime Prince, Albino Roach, Serpent Magus, Infidel, Heirophant line: 33.9 percent of units.
- **MA23:** Act 3 skills: Mosquito (D2), FetishAura (D1), Smite, Jab, Leap, Serpent Charge, Fire Hit, MonFrenzy, Submerge and Emerge, Swarm Move, Hydra, ZakarumHeal.
- **MA24:** Flayer packs (shaman, fetishes, darts) are the largest group.
- **New rows MA-A3-1** (FetishAura, D1) and **MA-A3-2** (Mosquito skill, D2), both RO, P1.

Ledger proposal (not edited; `docs/coverage/ledger.tsv`): monster.ai rows for Mosquito, ThornHulk, ZakarumZealot, ZakarumPriest, FrogDemon, FetishShaman, FetishBlowgun, Mephisto, HighPriest, Hydra, Tentacle, TentacleHead, Vampire, CorruptArcher, Baboon, SandRaider, ClawViper, SandLeaper, Swarm, Scarab, Mummy, GreaterMummy, PinHead, Vulture, BatDemon, SandMaggot: TESTED-0-DIFF at the head, 3,000 each (seed 20261206 / 20261207); Arach 832, Fetish 13, WillOWisp 52 (unreachable input): TESTED-DEVIATION.

Chart builder: `tools/research/build_fidelity_chart.py` combines Act 1 and Act 2 only. The Act 3 chart is a separate file in the Act 1 schema (`act3-fidelity-chart.json`, `check_act3_chart.py`). The builder was rerun unchanged (85 families, 35 MATCH, 6 DEVIATES, 44 UNTESTED) and its checker passes; adding Act 3 to it is one more source and weight group, left to the merger because the Act 4 and Act 5 cards touch the same builder.

## 14. Dead ends and caveats

- The first mode-rate run died because `mode_rates.py` finds `mpq-cat` under the tree's `build/`; the lab's emulator copy of the tree has it. Fixed in `mf3_modes.sh`.
- The population compare's d2d side is the monsterstats build (an older upstream tree), not the fork head; the head changed the Nightmare / Hell level rule only (S act1 C6), Normal is unaffected (I).
- The think replay compares the choice (act, pace, asks, effects, seed after), not the outcome of a skill; D1 and D2 are therefore invisible to it by construction.
- 74 population units were boosted without a flag and 252 had no row lookup (the town people); they are outside the plain compare (S ms_pop output).
- The `mon_missile.py --tables` classification (S) was run on the Act 3 rows: 142 MissA rows, 199 skill-missile rows, the same gates as Act 1 (old d2d), no new difference for the Act 3 rows beyond the already fixed ones (head C7).
- No kill-share weights: there are no Act 3 logs; the weights are game.exe's per-clear unit mix.

## 15. Tag audit

V run: Q1 to Q4, Q11, section 5. V read: Q5 to Q10, D1 to D3 (both sides), regeneration. D: class list, resists, do-function table entries. S: wake, melee, velocity, missile rows of the 49-row table, mods, decomp43, covmonai2. I: effect sizes, the unreachable word 3, area of the superuniques. U: everything marked U in section 8.
