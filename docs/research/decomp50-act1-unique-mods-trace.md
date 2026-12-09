# decomp50: Act 1 unique and champion mod runtime effects (matrix F20), game.exe vs d2d vs our bot

> status: current, 2026-12-09 (agent decomp50, Sonnet; docs and `tools/emu/um50_*` only; no game, no Go change, nothing posted). Source row: `act1-monster-fidelity-2026-12-04.md` F20 (section 5 rank 9). Builds on, and does not redo, [monster-mods-trace.md](monster-mods-trace.md) (the mod INITS: 157,618 cases equal), [uniqmods-trace.md](uniqmods-trace.md) (pick rules, packs, superunique records) and [../probes/fid/fid-boss-mods.md](../probes/fid/fid-boss-mods.md) (E2 cold length). The hook table and handler list are in the fork's `docs/research/re/monsters.md` "Boss mods in the fight" (S).

Tags: **V run** (game.exe's own code run in the emulator, numbers below from this run), **V read** (disassembly, `tools/emu/disasm.py`), **D** (MPQ tables), **S** (an existing doc or proof), **I** inferred, **U** unverified. Decomp43 and 44 (the only ones on main) are the monster-block and pet traces; none touches mods, so nothing there is repeated. d2d read at the fork head `cbd04ef7b` (branch `didle/line-ci-nosndio`), read only.

## 0. Answers in short

| Effect (mod id) | game.exe rule | d2d | Bot | Verdict |
|---|---|---|---|---|
| Fire Enchanted death blast (9) | **V run**: damage reads the MonLvl HP row, not the unit's life; Normal Act 1 total is 0.75 to 15 points of fire plus the same of physical | uses the boss's own (x4) life | rates it Shaman (1) in Normal | **D1**: d2d too strong, about 2.5 to 3 times in Normal (I); harmless either way in Normal |
| Lightning Enchanted bolts (17) | V read: 8 `lightunique` at level mlvl/2, on each hit taken, at most once per 10 frames; D: 2L-1 lightning each | equal (V read) | spacing 8 only, danger 0 in Normal | **the most dangerous effect in Normal Act 1** (Rakanishu and random uniques); bot B1 |
| Cold Enchanted death nova (18) | V read: nova of `coldunique` at level mlvl/2; D: 6+4(L-1) to 8+4(L-1) cold plus a chill of 75+25 L frames | equal (V read); init chill E2 merged | no rating in Normal | Coldcrow, Pitspawn, Boneash; bot B2 |
| Cursed (7) | V read: 3 in 4 per landed hit, Amplify Damage level mlvl/5+1, radius 1..40 | equal (V read) | kill first, not rated in Normal | MATCH; Griswold, Pitspawn, Flamespike |
| Spectral Hit (27) | S, I: an element per mode change at the same DM x rows as the enchanted inits (2-4 at L4, 7-11 at L17, V run of the inits) | structural match (S) | low-resist check only | U for the hook's numbers |
| Multiple Shots (29) | V read: two extra missiles one subtile either side on every missile it makes, none for a missile of the owner's `+5` flag class | structural (S) | kill first | MATCH (I) |
| Teleportation (26) | S + V read earlier: AI 40 %, then 15 %, free spot in its room | structural (S) | no kiting | U room-spot |
| Mana Burn (25) | V run (`mana_burn.py`, S): per landed hit x256, empties the pool | `mana_burn_fine` (S) | NoMelee only in Hell | B3 |
| Extra Strong / Fast | V run (this run): +135 % damage, +90 % AR, speed +100 for a unique in Normal | equal (S, 0 differ) | Shaman (1) | MATCH |
| Aura Enchanted (30) | V run (memory): level (add+mlvl) x mul / div, 1..99; at Normal Act 1 level 1 or 2 | `boss_aura` (S) | Elite (2) | bot overrates in Normal (I) |

No PR candidate (section 5).

## 1. Questions

### Q1. When does a Fire Enchanted unique explode and how hard? (V read, V run)

`FUN_005a25f0` (`0x5a25f0`, event 1: mode change) needs the unit flag (arg `[ebp+0xc]`) and the new mode 0 (death): `FUN_005417d0(7, frame+4, 0, 0)` queues event 7 four frames on. Event 2, `FUN_005a2620` (`0x5a2620..0x5a2837`), is the blast. It does not read the unit's life. Sequence (V read): `FUN_00625480(unit, 0xc)` gives the level (stat 12, after the +3 of the unique), `FUN_006538a0(class, expansionFlag, difficulty, level, flags=1, out)` fills the MonLvl row of that level (flag 1 writes the dwords at +0 and +4: the MonLvl HP column times MonStats MinHP / MaxHP of the difficulty, `0x653931..0x653994`), `v = MulDiv(maximum, DifficultyLevels+0x3c, 100)`, the maximum being the dword at +4, (`0x483360`; 50 / 35 / 20 percent, V run), then by difficulty `v - v/4` (Normal), `v - v/3` (Nightmare), `v/8` (Hell), a roll `rand(v - 0.6 v)` on the unit's seed (`FUN_0045c3e0(unit+0x20)`) from 60 % of v, and the damage record takes `roll << 6` as physical (+8) and as fire (+0x10): in 256ths that is `roll/4` points each. `FUN_0056ecb0` makes missile 117 (`monstercorpseexplode`, look only) and `FUN_0057e090` (flags 0x581) hits everything within **difficulty + 4 subtiles** (arg 2: 4 / 5 / 6, V run).

V run (`tools/emu/um50_blast.py`: umod_stats.Game boots game.exe's tables, calls `0x5a2620` on a synthetic unique, hooks only the stat getter, the path coordinates, the missile maker and `0x57e090`; 128 seeds a case): **the result does not change when the unit's own life (stat 7) is 1000 or 4000** (11 classes x 3 difficulties, 0 differing lines of 33 keys). Normal, per unit, points of fire AND of physical, low to high over 128 seeds (mod 9 on a unique, boss level = MonStats level + 3):

| class (superunique) | boss level | MonLvl HP (max) | blast low-high each | d2d estimate (I) |
|---|---|---|---|---|
| fallenshaman1 (Bishibosh) | 5 | 17 | 0.75-1.25 | 2.00-3.50 |
| zombie1 (Corpsefire has mod 27, not 9; shown for the row) | 4 | 27 | 1.50-2.25 | 2.50-4.50 |
| cr_archer1 (Coldcrow, mod 18) | 7 | 29 | 1.50-2.50 | 4.25-7.25 |
| fallen2 / brute2 (Rakanishu / Treehead rows) | 8 | 14 / 60 | 0.75-1.25 / 3.25-5.50 | 2.00-3.50 / 8.50-14.25 |
| griswold (mod 7 only) | 8 | 164 | 9.25-15.25 | 23.25-38.75 |
| quillrat4 (Flamespike, mods 9 and 7) | 12 | 34 | 1.75-3.00 | 5.75-9.75 |
| corruptrogue3 (the Countess, mod 9) | 11 | 40 | 2.25-3.50 | 6.75-11.25 |

For the three FE superuniques (Bishibosh, Flamespike, the Countess) the blast is 1 to 4 points of fire plus as much physical; even a row with Griswold's 164-point HP entry would give 15: nearly harmless for a clvl 8+ hero. The "d2d estimate" column is `rules::fire_blast` (`uniques.cpp:331`) fed the boss's life taken as 4 x the MaxHP row at the base level (x4: unique Normal life, `uniqmods-trace.md` Q3; whether d2d's `stats.hit_points` is the rolled or the maximum value is U, so this column is I, not a measurement).

### Q2. What does Lightning Enchanted do and how often? (V read)

Hooks (table `0x73c0b8`): event 1 `FUN_005a37d0` (mode change, needs the flag and new mode 3 = hit recovery) queues event 7 two frames on; event 4 `FUN_005a2ba0` (it takes damage, needs the flag) calls `FUN_005a29a0` at once when the unit is **not** in mode 3; event 2 is `FUN_005a29a0` itself. `FUN_005a29a0` (`0x5a29a0..0x5a2b97`): compares `|game+0xa8 (frame) - monsterdata+0x18|` with 10: under 10 it clears flag `0x100` of `monsterdata+0x16` and returns (no bolts), else stores the frame and sets the flag. Level = `max(stat12 / 2, 1)` (`0x5a2a3b..0x5a2a47`; `cdq / sub / sar`: trunc toward zero). A record of `0x5c` bytes: missile **0xc3 = 195 (`lightunique`)**, flags `0x21`, steering `FUN_005c9290`, its spot plus the 4 compass offsets (`0x6e2188` / `0x6e2178`), 2 missiles each (`0x5a2b76..0x5a2b81` loop of 2, outer loop `+4` to `0x10`): **8 bolts per trigger**. Data (D, `um50_data.py`): `lightunique` Range 98, Vel 12, EMin 1 = EMax 1, MinELev 2 per level (levels 2 to 8), HitClass 64, GetHit 1 (a bolt makes the target recover): damage `2L - 1` lightning per bolt: Rakanishu (mlvl 8, L 4) 7, a unique at mlvl 10 to 14 (Cold Plains to Burial Grounds Normal) 9 to 13 per bolt, up to 8 bolts (56 to 104) per trigger, and a new trigger every 10 frames (0.4 s) as long as hits keep landing (I: one Charged Bolt cast per frame group). d2d: `Fight::boss_events` (`deaths.cpp:249`, `charged_bolts("lightunique", 0)` and `boss_missile` level `max(stats.level/2, 1)`, `:355`): the same level, count, directions and missile; the GH timing (2 frames on) is in the comment. Trigger edge: any 256th in game.exe, a whole point in d2d (S, monster-mods-trace.md): U impact.

### Q3. Cold Enchanted (V read, D)

Event 1 `FUN_005a3800` (flag needed) queues event 7 four frames on, event 2 `FUN_005a2bd0` is `FUN_0056d400`'s nova of missile 194 (`coldunique`) at level `mlvl / 2` (S, `monsters.md`; the dispatch not re-read here). Data (D): EMin 6, EMax 8, MinELev1 = MaxELev1 = 4 per level (levels 2 to 8), ELen 75, ELevLen1 25 per level, Range 14, Vel 24, NextHit 1: at L the nova hits for `6 + 4(L-1)` to `8 + 4(L-1)` cold and chills `75 + 25 (L-1)` frames (I: level counted from the missile's skill level and ELevLen1 read as per level above 1). Act 1 superuniques with mod 18: Coldcrow (cr_archer1, boss level 7, L 3: 14-16 cold, about 125 frames), Pitspawn Fouldog (bighead2, level 14, L 7: 30-32 cold, 225 frames), Boneash (skmage_pois3, level 17, L 8: 34-36, 250 frames). A Normal clvl 8 Sorceress has about 80 to 130 life: Pitspawn's and Boneash's nova takes a quarter to a third in one pass; the melee hits of a Cold Enchanted unique chill for `stat12 x 5 + 100` frames (V run `um50_stats.py`: 120 at L4, 140 at L8, 185 at L17; the E2 fix is in the fork head: `uniques.cpp:252`). d2d: 64-missile ring, shared `struck` list so a unit takes one pass (`deaths.cpp:264..271`, S for the ring's aim).

### Q4. Cursed, Multiple Shots, Spectral Hit, Teleport, Mana Burn (V read where stated)

- **Cursed** (`FUN_005a2530`, event 3 = a landed hit, needs the flag): LCG step on the unit's seed (`*0x6ac690c5 + hi`), `(lo & 3) < 1` skips: **3 in 4** per landed hit; level `stat12/5 + 1` (`0x5a256e..0x5a257c`, min 1); skill 66 (Amplify Damage: `damageresist` `-par5`, Param5 100, D) through `FUN_00646ca0` (radius, capped 1..40, `0x5a25b7`) and `FUN_0056dbc0` with the enemy filter `0x5a23d0` on every foe within the radius of the one struck. d2d `cursed_hit` (`ai.cpp:3290`) copies each step (V read): MATCH. Duration of the curse U (not read).
- **Multiple Shots** (`FUN_005a3610`, event 5 = it makes a missile): unit type 3 only, the owner's MonStats class byte `+5` & `[0x6ce278]` must be clear, `FUN_005a0180(owner, 0x80)` guards recursion (flag `0x80` of the data `+0x16` is set while the two are made and cleared after), then two copies are made through `FUN_0056ecb0` one subtile to either side of the line (difference of the missile's start and the target, sign-reduced, `0x5a36fc..0x5a378b`); missile ids 63 to 66 (`0x3f..0x42`) get no side offset (`0x5a3732..0x5a373e`, V read; which ids: U). d2d `ai.cpp:2287`: unique / superunique with the mod: MATCH (I).
- **Spectral Hit**: S (`monsters.md`: hook 0 `FUN_005a3040` at each mode change and hook 5 on a missile pick one of the five elements, min / max = MonLvl DM x MonUMod rows 28 / 31). The same rows give the enchanted inits (V run, `um50_stats.py`, Normal unique): 2-4 at level 4 and 5, 3-6 at level 8, 3-5 at level 7, 7-11 at level 17. So a Spectral unique adds about that much of one element to a hit (I: "the same rows" is read from the doc, not run for the hook). Resist addition +20 on fire / lightning / cold is run (mod inits, 0 differ).
- **Teleportation** (`FUN_005b11f0`): S and earlier V read (40 %, then 15 % or low life, a free spot in its room); the room-spot choice is U.
- **Mana Burn**: `FUN_005a1f90` stores `x << 8` (V run: 2-4 at level 4, 3-6 at level 8, 7-11 at level 17) and the damage build shifts by 8 again, so a landed hit takes x256 (S, `tools/emu/mana_burn.py`, `rules::mana_burn_fine`): in Normal Act 1, a hit of a Mana Burn unique empties any pool a clvl 8 to 18 Sorceress has (about 40 to 200).
- **Extra Strong / Extra Fast** (V run, `um50_stats.py`, Normal unique): damage +135 %, to-hit +90 %, speed +100 % for Extra Fast (all Act 1 rows tested: speed formula `clamp(2048 / Velocity - 128, 10, 100)`).
- **Aura Enchanted**: table `0x73bf68` (V run, memory): Might skill 98 div 6, Holy Fire 102 /6, Blessed Aim 108 /5, Holy Freeze 114 /7, Conviction 123 /8, Fanaticism 122 /8, Holy Shock 118 /8 from monster level 20; level `(add + mlvl) x mul / div`, min 1: at Normal Act 1 (boss level 4 to 17) the level is 1 to 3.

### Q5. Which superunique carries what (D, `um50_data.py`, SuperUniques.txt)

| Superunique | Class | Mods (+22) | Minions | Note |
|---|---|---|---|---|
| Bishibosh | fallenshaman1 | 8 MR, 9 FE | 2 | the blast: 1 to 4 points |
| Bonebreak | skeleton1 | 5 Strong, 8 MR | 5 | +135 % damage; minions +67 % (S) |
| Coldcrow | cr_archer1 | 18 CE | 4 | nova 14-16, chill; a ranged unit |
| Rakanishu | fallen2 | 17 LE, 6 Fast | 8 | **LE bolts 7 each, speed +100, 8 fast minions** |
| Treehead WoodFist | brute2 | 5 Strong, 6 Fast | 2 | +135 % damage, fast |
| Griswold | griswold | 7 Cursed | 0 | own AI (S) |
| The Countess | corruptrogue3 | 9 FE | 6 | blast 2-4 points; her AI is the bigger item (`fid-boss-skills.md`) |
| Pitspawn Fouldog | bighead2 | 7 Cursed, 18 CE | 4 | **nova 30-32 cold plus the curse** |
| Flamespike the Crawler | quillrat4 | 9 FE, 7 Cursed | 6 | blast 2-3; Amplify Damage |
| Boneash | skmage_pois3 | 8 MR, 5 Strong, 18 CE | 0 | nova 34-36 cold, a caster |
| Corpsefire | zombie1 | 27 Spectral | 5 | Den of Evil |

## 2. What is most dangerous for a Normal Act 1 Sorceress at clvl 8 to 18 (I, from the numbers above)

1. **Lightning Enchanted** (Rakanishu, random LE uniques): up to 8 bolts of 7 to 13 lightning every 0.4 s while it is being hit; a ranged hero hits it from a distance, so every cast re-arms the volley. Bolts travel 98 frames and steer, so a spacing of 8 subtiles is not an escape (speed unit of Vel 12 is U).
2. **Cold Enchanted and Cursed packs** (Pitspawn, Boneash, Coldcrow): a 15 to 35 cold nova at death plus a chill of 5 to 10 seconds at the moment the hero stands next to the corpse; Cursed doubles physical damage in a radius up to 40 subtiles.
3. **Extra Strong / Fast** (Treehead, Bonebreak, Rakanishu's eight): +135 % damage and double speed; this the bot already rates.
4. Mana Burn: not life, but one hit empties the mana pool and stops every spell.
5. Fire Enchanted: **not dangerous in Normal** (Q1).

Does the bot know? Only partly (section 4).

## 3. Deviations, d2d against game.exe

| id | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | FE blast value: game.exe reads the MonLvl HP row at the unit's level (stat 12) x MaxHP of the difficulty; d2d reads the boss's own max life (`deaths.cpp:423`, `monster.stats.hit_points`, x4 for a unique in Normal) | V run (game side, life independent), V read (d2d), I (size about 2.5x to 3x in Normal) | **can be built, not built**: per (row, difficulty), `um50_blast.py` prints the game's low / high; a d2d harness builds the same `make_boss` unit (as `test_umod_stats` does) and prints `fire_blast`'s pts; oracle = the game's 128-seed min and max |
| D2 | FE blast reach: game.exe `difficulty + 4` subtiles, flags 0x581 | V run (4 / 5 / 6) | d2d `Fight::fire_blast` uses `difficulty + 4` with a line-of-sight test (`deaths.cpp:426`, `blast_reaches`): equal radius; the line test not compared (U) |
| D3 | LE trigger edge (any 256th of damage vs a whole point) | S (monster-mods-trace.md) | needs a run of `FUN_0057cee0` with a sub-point hit; not built |
| D4 | Spectral Hit's hook numbers and rotation | S, U | run `FUN_005a3040` / `FUN_005a30b0` with the stat getter hooked as in `um50_blast.py`; oracle: the stats it writes per mode change |
| D5 | Teleport room spot | U | `FUN_005b11f0` with `FUN_0054dc40` hooked; oracle d2d `ai.cpp:1104` |
| D6 | The bolts' damage and steering at runtime (the missile damage of level L from the row, GetHit effects) | D, I | `boss_missile` uses `row_damage` (`deaths.cpp:356`); a missile-hit harness exists for Charged Bolt (`test_game_missiles`, S) |

Closed since the earlier traces (V read, fork head): E2 cold length (`uniques.cpp:252`), Cursed on missile hits (`ai.cpp:3279..3297`), the minions' mod inits.

## 4. Bot findings (described, not changed)

| B | Finding | Where | Tag |
|---|---|---|---|
| B1 | LE gets only a spacing of 8 subtiles and, in Normal, no danger: `TargetDanger` returns nothing for it unless in Hell below clvl 75; `ResistDanger` raises only below zero resist. Game.exe: up to 8 bolts of `2L-1` lightning per 10 frames; the bolts chase | `internal/combat/affix.go:79..116`, `internal/combat/rules.go:137..144`, `:30` | V read, D, I |
| B2 | Cold Enchanted and Cursed are not rated in Normal (Cursed only kill-first); the Cold Enchanted death nova (14 to 36 cold, 5 to 10 s chill) is not modelled | `affix.go:89..105` | V read, D |
| B3 | Mana Burn in Normal: `NoMelee` only when `hard`, while game.exe's x256 drain applies in Normal too (V run `mana_burn.py`, S) | `rules.go:123..131` | S |
| B4 | Fire Enchanted is rated Shaman (1) in Normal, higher than Lightning Enchanted (0); the Normal blast is 1 to 15 points (Q1): the ranking is inverted | `affix.go:101` | V run |
| B5 | Aura Enchanted is Elite (2) in Normal; at boss level 4 to 17 the aura is level 1 to 3 (I) | `affix.go:98` | V run (table), I |

## 5. PR candidate

**None.** D1 is a real d2d difference in a harmless place; the differential exists only on the game side (`um50_blast.py`), and the d2d side needs a harness that builds a unique through `make_boss` and calls `fire_blast`: not built in this run, so "mismatches before > 0, after 0" cannot be shown. If built (about 80 lines of C++ plus a compare), the fix is one line (feed `fire_blast` the MonLvl HP row at the unit's level instead of `stats.hit_points`) and would need the independent verifier. Nothing posted, no fork branch made.

## 6. Drill recipe (lab binary, `docs/forkdbg.md`, `docs/d2d-fork.md`; run later, not now)

Method: `debug spawn <class> <n>` for a class with the mod (Fire Enchanted needs the `debug mon set` of mods if available; else spawn Bishibosh in Cold Plains), set the unit's life low and kill it with a throwaway character standing 1 and 5 subtiles away.

| Drill | Steps | Expect |
|---|---|---|
| K1 (Q1, D1) | spawn Bishibosh (mods 8, 9), read the hero's life before and after the kill at 2 subtiles (no fire resist) | game: about 1 fire + 1 physical (0.75-1.25 each); d2d today about 2-3.5 each (I) |
| K2 (Q2) | Rakanishu: hit it with a Fire Bolt from 6 subtiles, log the missiles `lightunique` | 8 per trigger, at most one trigger per 10 frames, 7 lightning each at L4 |
| K3 (Q3) | Pitspawn (bighead2, mods 7, 18): kill it next to the hero | cold 30-32 and a chill of 250 frames; Amplify Damage on the hero from his hits |
| K4 (Q4) | Corpsefire's hit: read the damage record for the element added per swing | U: confirms Spectral numbers |

## 7. Matrix-cell updates (proposed text)

- `act1-monster-fidelity-2026-12-04.md` F20: "**PARTIAL (decomp50)**: Fire Enchanted death blast V run (game.exe reads the MonLvl HP row, not the unit's life; d2d too strong about 3x in Normal, harmless: D1), Lightning Enchanted, Cold Enchanted, Cursed, Multiple Shots V read and equal in d2d; Spectral Hit, Teleport room spot U. The most dangerous effect for a Normal Act 1 Sorceress is Lightning Enchanted (8 bolts of 2L-1 per 10 frames), then Cold Enchanted / Cursed packs; the bot rates neither in Normal (B1, B2)."
- `fidelity-matrix.md` MA06: "mods inits equal (V run); runtime: FE blast input D1 (decomp50), LE / CE / Cursed / Multishot structural match (V read), Spectral Hit and Teleport room U."

## 8. Limits and dead ends

- The blast was run for each Act 1 superunique class at the three difficulties; Nightmare and Hell levels come from the MonStats columns, not the area level, so those lines (the script prints them) are not used above (I).
- The LE, CE, Cursed and Multishot handlers were read, not run: a run needs a missile maker and a target list hooked; the numbers in Q2 and Q3 are from the Missiles.txt rows (D) and the level formula (V read), not from a hit of the live missile (I).
- The d2d "estimate" of Q1 assumes d2d's `stats.hit_points` = 4 x the MaxHP row; the rolled life between MinHP and MaxHP is U.
- Reproduce (the worker host; `D2_BUILD` points at a build directory holding `tools/mpq-cat/mpq-cat`; `um50_*.py` copy next to `umod_stats.py` or on `PYTHONPATH`): `cd <fork>/tools/emu && D2_MPQ_DIR=<dir with bin/game.exe> D2_BUILD=<build> D2_PATCH_INSTALLER=<LODPatch_114d.exe> PYTHONPATH=<this repo>/tools/emu uv run python <this repo>/tools/emu/um50_blast.py` (also `um50_data.py`, `um50_stats.py`); about 2 minutes each at nice 19.

## 9. Shared-file lines for the merger

None written: BACKLOG, CHANGELOG and INDEX lines are generated at merge from the task card.
