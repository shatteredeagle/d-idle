# SoloLeveling builds against ours: extraction, arena kill rate at clvl 18, leveling speed (2026-12-05)

> status: current (card slotest, TASK-2100, branch agent/slotest). Owner request 2026-12-05: "test the builds from SoloLeveling and compare". Tags: V = read or run this session, S = derived, U = not shown. Arena cells are CHEATED/IMPOSSIBLE setup (level, tier kit, merc, potions are SETUP writes): direction only, never a game-balance claim; every cell is judged by the runner with `writes after start: 0`. No default table, gate or knob is changed. Companion to [sololeveling-deep-read-2026-12-05](../research/sololeveling-deep-read-2026-12-05.md) (branch agent/sololeveling).

## 1. Provenance and licence
The build facts (which skill gets points in which order with which target level, the stat targets, the respec level) come from the public SoloLeveling prior-art repository (GPL-3.0), files `libs/SoloLeveling/BuildFiles/{paladin,sorceress,necromancer}.*Build.js`, studied read-only at commit `e938a70`. The facts are re-written here as data in our own row schema by a script (kept outside the repo); no file, code, structure or comment of that repository is in ours. Each new table repeats this in its `note`. GPL-3.0 applies to their expression; skill numbers and orders are game facts and a player's choices, which is why only those are used (S, not legal advice: the owner decides if that is enough).

## 2. The seven opt-in tables (internal/plandata/build-sololeveling_*.json, selector = the name)
| table | their source build | class profile it runs with | note |
|---|---|---|---|
| sololeveling_paladin_start | paladin Start (their clvl 1 to 18, respec at 19) | paladin (default) | the build their Paladin plays to clvl 18 |
| sololeveling_paladin_hammerdin | paladin Leveling (Hammerdin, normally after the respec) | hammerdin | what-if from clvl 2, their repo never runs it below 19 |
| sololeveling_sorceress_start | sorceress Start (clvl 1 to 27, respec at 28) | lightning | Charged Bolt, Static, Nova, Energy start; our profiles have no Nova band |
| sololeveling_sorceress_leveling | sorceress Leveling (Fire Ball, after the respec) | fire | what-if from clvl 2, closest to our own table |
| sololeveling_necromancer_start | necromancer Start (clvl 1 to 25, respec at 26) | bonespear | Teeth then Bone Spear, Energy 85 |
| sololeveling_necromancer_bone | necromancer Leveling | bonespear | curses and one-point skills, Bone Spear 1 at clvl 18 |
| sololeveling_necromancer_summon | necromancer Summon (final, optional flags treated as wanted) | summoner | Raise Skeleton line |

How the rows were made (S): their lists are targets spent in order by Kolbot's auto-spender, which is not in their repo, so the rows are a simulation: 5 stat points per level from clvl 2 into the first unmet target (class base stats as the game's), one skill point per level plus the quest points at the same clvl rows our default table of the class uses (Den 5, Radament 15 to 20, Izual), each point to the first entry in their list whose required level, prerequisite and per-level cap (`min(20, clvl - reqLevel + 1)`, data/capabilities) allow it, a blocked entry is skipped, not banked. The respec of the Start tables is documented in the `respec` key with `enabled: false` (the respec driver ships dark); the rows to clvl 30 do not depend on it. All seven pass `TestBuildTablesConsistent` (no new ratchet line), the catalogue test (listed as uncovered with the reason) and the legit tests.

## 3. Where their order differs from ours (diff, V from the tables, clvl 12 and 18)

### paladin-normal30-v2 vs sololeveling_paladin_start
| clvl | ours skills (points) | theirs skills (points) | str/dex/vit/ene ours | theirs |
|---|---|---|---|---|
| 6 | Might 4, Sacrifice 1, Prayer 1 | Might 1, Resist Fire 4, Holy Fire 1 | 34/21/40/15 | 25/20/50/15 |
| 12 | Might 7, Sacrifice 1, Prayer 1, Holy Fire 1, Holy Bolt 1, Zeal 1 | Might 1, Resist Fire 4, Holy Fire 4, Sacrifice 1, Smite 1, Zeal 1 | 46/21/58/15 | 25/20/80/15 |
| 18 | Might 7, Sacrifice 1, Prayer 1, Holy Fire 4, Holy Bolt 1, Zeal 4, Blessed Hammer 1 | Might 1, Resist Fire 5, Holy Fire 6, Sacrifice 1, Smite 1, Zeal 4, Charge 1 | 53/21/81/15 | 47/27/81/15 |

### paladin-normal30-v2 vs sololeveling_paladin_hammerdin
| clvl | ours skills (points) | theirs skills (points) | str/dex/vit/ene ours | theirs |
|---|---|---|---|---|
| 6 | Might 4, Sacrifice 1, Prayer 1 | Might 1, Smite 1, Prayer 1, Holy Bolt 1 | 34/21/40/15 | 25/20/50/15 |
| 12 | Might 7, Sacrifice 1, Prayer 1, Holy Fire 1, Holy Bolt 1, Zeal 1 | Might 1, Smite 1, Prayer 1, Holy Bolt 1, Defiance 1, Charge 1 | 46/21/58/15 | 27/30/68/15 |
| 18 | Might 7, Sacrifice 1, Prayer 1, Holy Fire 4, Holy Bolt 1, Zeal 4, Blessed Hammer 1 | Might 1, Smite 1, Prayer 1, Holy Bolt 1, Defiance 1, Charge 1, Blessed Aim 6, Cleansing 1 | 53/21/81/15 | 27/37/91/15 |

### sorceress_normal30_atk vs sololeveling_sorceress_start
| clvl | ours skills (points) | theirs skills (points) | str/dex/vit/ene ours | theirs |
|---|---|---|---|---|
| 6 | Fire Bolt 5, Static Field 1 | Charged Bolt 4, Frozen Armor 1, Telekinesis 1 | 10/25/35/35 | 10/25/20/50 |
| 12 | Fire Bolt 10, Static Field 1, Fire Ball 1 | Charged Bolt 4, Frozen Armor 1, Telekinesis 1, Frost Nova 1, Static Field 4, Nova 1 | 10/25/65/35 | 15/25/35/60 |
| 18 | Fire Bolt 10, Static Field 1, Fire Ball 7 | Charged Bolt 4, Frozen Armor 1, Telekinesis 1, Frost Nova 1, Static Field 4, Nova 7 | 10/25/95/35 | 35/25/45/60 |

### sorceress_normal30_atk vs sololeveling_sorceress_leveling
| clvl | ours skills (points) | theirs skills (points) | str/dex/vit/ene ours | theirs |
|---|---|---|---|---|
| 6 | Fire Bolt 5, Static Field 1 | Fire Bolt 2, Warmth 1, Frozen Armor 1, Ice Bolt 1, Ice Blast 1 | 10/25/35/35 | 20/25/10/50 |
| 12 | Fire Bolt 10, Static Field 1, Fire Ball 1 | Fire Bolt 3, Warmth 1, Frozen Armor 1, Ice Bolt 1, Ice Blast 1, Static Field 1, Telekinesis 1, Inferno 1, Frost Nova 1, Blaze 1 | 10/25/65/35 | 48/25/12/50 |
| 18 | Fire Bolt 10, Static Field 1, Fire Ball 7 | Fire Bolt 3, Warmth 1, Frozen Armor 1, Ice Bolt 1, Ice Blast 1, Static Field 1, Telekinesis 1, Inferno 1, Frost Nova 1, Blaze 1, Fire Ball 6 | 10/25/95/35 | 48/25/42/50 |

### necromancer_leveling_normal30 vs sololeveling_necromancer_start
| clvl | ours skills (points) | theirs skills (points) | str/dex/vit/ene ours | theirs |
|---|---|---|---|---|
| 6 | Teeth 5, Clay Golem 1 | Teeth 5, Bone Armor 1 | 15/25/30/35 | 15/25/40/25 |
| 12 | Teeth 9, Clay Golem 1, Amplify Damage 1, Iron Maiden 1 | Teeth 9, Bone Armor 1, Dim Vision 1, Clay Golem 1 | 20/25/55/35 | 15/25/70/25 |
| 18 | Teeth 13, Clay Golem 1, Amplify Damage 1, Iron Maiden 1, Bone Armor 1, Corpse Explosion 1, Bone Spear 1 | Teeth 12, Bone Armor 1, Dim Vision 1, Clay Golem 1, Golem Mastery 1, Amplify Damage 1, Iron Maiden 1, Corpse Explosion 1 | 35/25/70/35 | 35/25/70/35 |

### necromancer_leveling_normal30 vs sololeveling_necromancer_bone
| clvl | ours skills (points) | theirs skills (points) | str/dex/vit/ene ours | theirs |
|---|---|---|---|---|
| 6 | Teeth 5, Clay Golem 1 | Amplify Damage 1, Teeth 3, Bone Armor 1, Dim Vision 1 | 15/25/30/35 | 40/25/15/25 |
| 12 | Teeth 9, Clay Golem 1, Amplify Damage 1, Iron Maiden 1 | Amplify Damage 1, Teeth 3, Bone Armor 1, Dim Vision 1, Weaken 1, Corpse Explosion 2, Clay Golem 1, Poison Dagger 1, Terror 1 | 20/25/55/35 | 48/25/37/25 |
| 18 | Teeth 13, Clay Golem 1, Amplify Damage 1, Iron Maiden 1, Bone Armor 1, Corpse Explosion 1, Bone Spear 1 | Amplify Damage 1, Teeth 3, Bone Armor 1, Dim Vision 1, Weaken 1, Corpse Explosion 5, Clay Golem 1, Poison Dagger 1, Terror 1, Golem Mastery 1, Iron Maiden 1, Bone Wall 1, Bone Spear 1 | 35/25/70/35 | 48/25/67/25 |

### necromancer_leveling_normal30 vs sololeveling_necromancer_summon
| clvl | ours skills (points) | theirs skills (points) | str/dex/vit/ene ours | theirs |
|---|---|---|---|---|
| 6 | Teeth 5, Clay Golem 1 | Amplify Damage 1, Raise Skeleton 1, Skeleton Mastery 1, Teeth 1, Bone Armor 1, Clay Golem 1 | 15/25/30/35 | 40/25/15/25 |
| 12 | Teeth 9, Clay Golem 1, Amplify Damage 1, Iron Maiden 1 | Amplify Damage 1, Raise Skeleton 4, Skeleton Mastery 1, Teeth 1, Bone Armor 1, Clay Golem 1, Weaken 1, Corpse Explosion 1, Golem Mastery 1 | 20/25/55/35 | 48/25/37/25 |
| 18 | Teeth 13, Clay Golem 1, Amplify Damage 1, Iron Maiden 1, Bone Armor 1, Corpse Explosion 1, Bone Spear 1 | Amplify Damage 1, Raise Skeleton 10, Skeleton Mastery 1, Teeth 1, Bone Armor 1, Clay Golem 1, Weaken 1, Corpse Explosion 1, Golem Mastery 1, Terror 1 | 35/25/70/35 | 48/25/67/25 |

### necromancer_summoner_normal30 vs sololeveling_necromancer_start
| clvl | ours skills (points) | theirs skills (points) | str/dex/vit/ene ours | theirs |
|---|---|---|---|---|
| 6 | Raise Skeleton 2, Skeleton Mastery 2, Teeth 1, Clay Golem 1 | Teeth 5, Bone Armor 1 | 15/25/37/28 | 15/25/40/25 |
| 12 | Raise Skeleton 4, Skeleton Mastery 4, Teeth 1, Clay Golem 1, Amplify Damage 1, Raise Skeletal Mage 1 | Teeth 9, Bone Armor 1, Dim Vision 1, Clay Golem 1 | 20/25/62/28 | 15/25/70/25 |
| 18 | Raise Skeleton 5, Skeleton Mastery 4, Teeth 1, Clay Golem 1, Amplify Damage 1, Raise Skeletal Mage 5, Bone Armor 1, Corpse Explosion 1 | Teeth 12, Bone Armor 1, Dim Vision 1, Clay Golem 1, Golem Mastery 1, Amplify Damage 1, Iron Maiden 1, Corpse Explosion 1 | 35/25/77/28 | 35/25/70/35 |

### necromancer_summoner_normal30 vs sololeveling_necromancer_summon
| clvl | ours skills (points) | theirs skills (points) | str/dex/vit/ene ours | theirs |
|---|---|---|---|---|
| 6 | Raise Skeleton 2, Skeleton Mastery 2, Teeth 1, Clay Golem 1 | Amplify Damage 1, Raise Skeleton 1, Skeleton Mastery 1, Teeth 1, Bone Armor 1, Clay Golem 1 | 15/25/37/28 | 40/25/15/25 |
| 12 | Raise Skeleton 4, Skeleton Mastery 4, Teeth 1, Clay Golem 1, Amplify Damage 1, Raise Skeletal Mage 1 | Amplify Damage 1, Raise Skeleton 4, Skeleton Mastery 1, Teeth 1, Bone Armor 1, Clay Golem 1, Weaken 1, Corpse Explosion 1, Golem Mastery 1 | 20/25/62/28 | 48/25/37/25 |
| 18 | Raise Skeleton 5, Skeleton Mastery 4, Teeth 1, Clay Golem 1, Amplify Damage 1, Raise Skeletal Mage 5, Bone Armor 1, Corpse Explosion 1 | Amplify Damage 1, Raise Skeleton 10, Skeleton Mastery 1, Teeth 1, Bone Armor 1, Clay Golem 1, Weaken 1, Corpse Explosion 1, Golem Mastery 1, Terror 1 | 35/25/77/28 | 48/25/67/25 |

Reading (S/I): the Paladin Start table buys Holy Fire from clvl 6 and Resist Fire as filler (5 points by 18, 16 by 30) and keeps Might at 1; ours puts 7 points into Might and 1 into Holy Fire until clvl 10. Their strength target 47 and dexterity 27 against our 53 and 21. The Sorceress Start table is a lightning/cold line (Charged Bolt 4, Static 4, Nova 7 at clvl 18, Energy 60, vitality 45) against our Fire Bolt to Fire Ball with all vitality (95). Both Necromancer lists reach Bone Spear after clvl 18 (their Start has Teeth 12 and no Bone Spear at 18, ours Bone Spear 1).

## 4. Experiment A: Andariel arena at clvl 18 (V, runner judged)
Registered first in data/seeds/heldout.json (`sololeveling_arena`, seeds 2100 to 2211, one fresh game per seed, each used once; one amendment before any run of the affected seeds). Cell: `tools/labmac.sh run --env ARENA_PARALLEL=2 bossarena -class C -axis level -values 18 -gear auto -merc on -retreat on -from-town -build TABLE -tag T -seeds S1..S8` (Sorceress and Necromancer add `-belt hp1,hp1,mp1,mp1`, Necromancer `-budget 45`), Mac M4 lab, kit T18 of the class read back at start and end (`worn_start_ok` true in every counted cell), `no_writes` true in every cell, so `writes after start: 0`. The arena hero is built from the table (17 or 18 level points and the stat points are spent by the bot from the table's rows); kills are the runner's `boss_killed`. Intervals are Clopper-Pearson 95 percent.

| class | arm | table | seeds | kills of 8 | interval | deaths | potions (sum) | median ttk of kills (s) |
|---|---|---|---|---|---|---|---|---|
| Paladin | ours | paladin-normal30-v2 | 2100-2107 | 6 | 35-97 | 0 | 29 | 158 |
| Paladin | ours, A/A | same | 2108-2115 | 6 | 35-97 | 0 | 67 | 190 |
| Paladin | theirs | sololeveling_paladin_start (+1 strength write, below) | 2116-2123 | 8 | 63-100 | 0 | 7 | 106 |
| Sorceress | ours | sorceress_normal30_atk | 2132-2139 | 8 | 63-100 | 0 | 10 | 45 |
| Sorceress | ours, A/A | same | 2140-2147 | 7 | 47-100 | 0 | 16 | 39 |
| Sorceress | theirs Start (lightning profile) | sololeveling_sorceress_start | 2148-2155 | 0 | 0-37 | 3 | 58 | - |
| Sorceress | theirs Leveling (Fire Ball, fire profile) | sololeveling_sorceress_leveling | 2156-2163 | 6 | 35-97 | 1 | 27 | 63 |
| Necromancer | ours Teeth/Bone Spear | necromancer_leveling_normal30 | 2164-2171 | 0 | 0-37 | 1 | 235 | - |
| Necromancer | ours summoner | necromancer_summoner_normal30 | 2180-2187 | 0 | 0-37 | 5 | 217 | - |
| Necromancer | theirs Start | sololeveling_necromancer_start | 2188-2195 | 0 | 0-37 | 5 | 212 | - |

Per class in plain words
- **Paladin.** Theirs 8 of 8, ours 6 of 8 twice (12 of 16 pooled, A/A agree). Fisher one-sided p = 0.17 for theirs 8 of 8 against ours 12 of 16: a direction, not shown. The two ours arms differ from the 10 of 10 of the navstall doc on the same cell (other seeds, default table by omission here named explicitly, same code line): the A/A says this cell is about 6 to 7 of 8, so 10 of 10 was at the lucky end or the explicit `-build` differs (U, not checked). Why theirs might do better (I): Holy Fire 6 against 4 (fire damage and an aura on Andariel, whose fire resistance is negative in Normal per the sorcfireball doc), dexterity 27 against 21, and the same vitality 81; ours has Might 7 and strength 53. Potions 7 against 29 and 67.
- **Sorceress.** Their Start build 0 of 8 (3 deaths) against ours 8 of 8 and 7 of 8 (Fisher p < 0.001): a lightning build with 45 vitality and Charged Bolt 4 on the lightning profile cannot kill her at clvl 18. This measures table plus profile: our profiles have no Nova band (Nova 7 is unused), so their intended attack (Nova from clvl 12) is not exercised; no profile override exists without editing classdata/profiles.json (not mine), so the variant "profile follows their attack" was NOT run. Their Leveling build (Fire Ball 6 at clvl 18, vitality 42, strength 48) killed 6 of 8, ours 15 of 16 (p = 0.25, not separable).
- **Necromancer.** All three arms 0 of 8 at clvl 18 with 200+ potions each: a floor in this arena for every table, so no comparison is possible and no A/A or further SoloLeveling necromancer arm (bone, summon) was run (registered seeds 2172-2179 and 2196-2211 stay unused; amendment in the register). Another card's interim report (branch agent/necroready3) lists the summoner table at 7 of 7 at clvl 18 in its own cell; our summoner arm here got 0 of 8, a difference I did not chase (U: gear tier, belt, merc or code line).

Setup notes (V from the cheats ledger and stats read back)
- Paladin Start: its strength target 47 is one under the Chain Mail requirement (48), so the T18 kit could not be worn (first attempt BLOCKED on all 8 seeds, no game fight, not counted; a second attempt with `-strength 48` raised the BASE strength to 48 before the bot spent 22 more table points, giving str 70, and is also not counted). The counted arm uses `-strength 26` (base 25 plus 1), so the hero ends with exactly str 48 (read back), dex 27, vit 81: one extra strength point over their table, declared SETUP write. Ours needs none (str 53).
- Seeds 2116 to 2123 were run three times in total as above; only the third counts.
- Two jobs returned rc=75 (lab busy at start, nothing ran) and were rerun unchanged.

## 5. Experiment B: leveling speed to clvl 18 (NOT RUN)
An earned run (no kit, no setup write) of the same Proving Ground leveling row needs hundreds of game minutes per hero (the act1curve measurements: Paladin about 220 game minutes from clvl 14 to 18, Sorceress about 640), measured by earlier cards at about 5 to 15 game minutes per wall minute under load: a few hours per run, 12 to 18 runs for 6 seeds per arm. The M4 lab was saturated by other jobs for most of the session (4 of 4 slots, waits of 10 to 25 minutes before every arena job), so this was not run. Seeds 2220 to 2255 are registered (`sololeveling_leveling`, status not run) and ready scratch rows were drafted (copy of `loadout.paladin-andariel-board` with `trigger.build` = the table, goal `reach:19`, budget 1500 virtual minutes); nobody has data on whether their order levels faster. Deaths and time to clvl 18 per arm are therefore U.

## 6. Recommendations (proposals for the owner; no default table was changed)
1. **Paladin: investigate, do not adopt yet.** Their Start order (Holy Fire early, Zeal 4, Charge) is the only arm above ours here (8 of 8 against 12 of 16), but it is not separated (p = 0.17) and it rests on one extra strength point. A 10 to 16 seed confirmation on fresh seeds with the base-strength write replaced by a StatMove (data/gearTiers) would settle it; adopting Holy Fire from clvl 6 as a part (keep our Might 4 to 5, then Holy Fire 3, then Zeal at 12) is the cheap candidate to A/B, which is card holyfirst of the deep read.
2. **Sorceress: keep ours.** Start build loses 0 of 8 at the gate level; their Fire Ball Leveling build is close but not better (6 of 8 against 15 of 16). Nothing to adopt except Static Field earlier, which we already did.
3. **Necromancer: no result.** The arena at clvl 18 is a floor for all tables here. Ask the necromancer card for its level and kit before comparing again; their Start build also reaches Bone Spear only after clvl 18.
4. A Nova band in the Sorceress lightning profile would be needed to test their Start build fairly; it is a combat-profile change, not data of this card.

## 7. What was not done
Experiment B; the Paladin Hammerdin what-if arm (its strength target 27 cannot wear the T18 kit and a write would add 21 points: not comparable); the Necromancer bone and summon SoloLeveling arms and their A/A (floor); the profile-follows-their-attack variant (no override without a profile change). Seeds are registered; nothing else is open.
