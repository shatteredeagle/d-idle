# Act 1 Normal leveling curve and the Andariel gate levels (card act1curve, 2026-12-04)

> status: current, docs only, recommendations for the owner (no code, no data changes). Tags: V = read this run (file and function named), S = derived from V numbers, U = unverified or assumed. Target classic 1.14d; nothing here is D2R. Verified: offline (tables and lab bot logs read, no live game).
> status (2026-12-04, testing methodology review, owner decisions in [variable-control](../process/variable-control.md)): section 5 mixes replays and seeds and rests on a CHEATED arena kit; not a source for gate levels, which are PROVISIONAL until re-derived from staged-tier runs (findings 1, 11). Review: [testing-methodology-review-2026-12-04](testing-methodology-review-2026-12-04.md).

## 0. Answer in eight lines
1. The experience penalty is real and steep: a kill is worth 100 % while the hero is at most 5 levels above the monster, then 81 / 62 / 43 / 24 / 5 % at 6 / 7 / 8 / 9 / 10+ levels above (section 1, V).
2. Normal Act 1 monsters are level 1 to 12 (Andariel 12). Beyond clvl 17 the best Act 1 field (Catacombs 3, level 12) pays less every level: 140 XP per kill to clvl 17, then 113 / 87 / 60 / 33 / 7 at clvl 18 to 22 (V, section 2).
3. The XP a level needs grows 25 % per level, so kills per level at the best Act 1 field go 760 (clvl 18), 1,236, 2,234, 5,035 (clvl 21), 29,534 (clvl 22) (S).
4. Measured, one seed each (V, section 3): from clvl 14 the Paladin needed 44 / 99 / 223 / 517 game minutes to reach 15 / 16 / 18 / 20; the Sorceress 81 / 228 / 637 / 1,591, and 2,459 for clvl 21 (the 20 to 21 stretch alone took about 870 game minutes at 129 to 209 XP per game minute).
5. The Sorceress is slow mostly because the default leveler keeps her in fields that pay 3 to 70 XP per minute at clvl 15 to 20 (Burial Grounds, Stony Field, Dark Wood, Black Marsh, Cold Plains: 585 of 1,702 game minutes) while Catacombs 2 and 3 paid about 600 (V). The Paladin's rate in the same band was 480 to 1,030.
6. The cheapest big lever is the attack table, not more grind: the opt-in Fire Ball table kills Andariel in the arena 3 of 3 seeds at clvl 18, 20 and 22 and 2 of 3 at 16; the default table 0 / 0 / 2 / 1 of 3 at 16 / 18 / 20 / 22 (V, probe docs; CHEATED arena kit, mechanics only).
7. Recommended gates: Paladin unchanged (15 alone with the retreat on, 14 with a merc); Sorceress 18 with the Fire Ball table (about 640 instead of 1,590 to 2,460 game minutes from clvl 14), keep 21 / 20 only if the default table stays.
8. Once Andariel is dead, level in Act 2: monsters are level 13 to 20 and pay 235 to 270 XP per kill at clvl 20 against 60 in Catacombs 3 (S, section 4).

## 1. The rule (V: the d2d fork source and the game tables)

### 1.1 Where it is
- The player's award is `kill_award` (fork `components/rules/combat/combat.cpp`, ported from game.exe `FUN_0057e480`, documented in `docs/research/xp-award-trace.md`, emu-checked by upstream `tools/emu/kill_exp.py`): `kill_exp` (level difference, `FUN_0057e2f0`), then the Experience.txt ExpRatio step (`exp_ratio_apply`, `FUN_0057e390`), then + `item_addexperience` percent. A clvl at or above Experience.txt MaxLvl gets 0 (V, `kill_award`).
- The monster's base XP is `monster_stats` (`components/rules/monsters/monsters.cpp`): MonLvl.txt `L-XP` at the monster's level times the MonStats `Exp` percent. In Normal the monster's level is its own MonStats `Level` column; the area's Levels.txt `MonLvl1Ex` column is used only in Nightmare and Hell (`start_level`, comment "FUN_00573cb0 0x573e15", V). So Act 1 Normal levels come from monstats.txt, not from the area.

### 1.2 The multiplier table (V: `kill_exp`, constants in 256ths)
| clvl - monster level | hero above the monster | monster above the hero (monster level - clvl) |
|---|---|---|
| 0 to 5 | 100 % | 100 % |
| 6 | 80.9 % (207/256) | 87.9 % (225/256) |
| 7 | 62.1 % (159/256) | 68.0 % (174/256) |
| 8 | 43.0 % (110/256) | 35.9 % (92/256) |
| 9 | 23.8 % (61/256) | 14.8 % (38/256) |
| 10 or more | 5.1 % (13/256) | 2.0 % (5/256) |

- From clvl 25 a monster above the hero scales by clvl / monster level instead of the right-hand column (V, `kill_exp`); not reached in this question.
- ExpRatio: Experience.txt rows 1 to 69 are all 1024 at shift 10, so the step changes nothing below clvl 70 (V, table read with `cmd/mpqcat`; `xp-award-trace.md` oracle). Rows 70 to 73 fall to 976 to 832, irrelevant here.
- Party and difficulty factors: a monster's XP rises by 0 / 50 / 100 / 150 percent for 1 / 2 / 3 / 4 players (`player_exp_pct`, V, single player = 0); a shared kill adds (n-1) x exp x 89/256 and splits by level (`party_shares`, V); multiplayer is not our case. The hireling gets its own award, capped by its level span / 64 (`Fight::merc_share`, V); it does not reduce the player's XP in the source read (U: not traced against game.exe for a kill the merc lands).
- Cross-check against a played run (V): the earned Sorceress logged `combat kill monster=Andariel boss=true xp=1036` at clvl 18 (probe `andariel-heldout-sorceress-2026-12-03.md` section 2); the formula gives 140 (L-XP at level 12) x 916 % = 1,282 at full rate and 1,037 at clvl 18 (6 above, 80.9 %). Exact.

### 1.3 Level XP table (V: Experience.txt, `cmd/mpqcat`)
XP to go from clvl c to c+1: 14: 35,226; 15: 44,033; 16: 55,042; 17: 68,801; 18: 86,002; 19: 107,503; 20: 134,378; 21: 167,973; 22: 209,966. Each level needs 25 % more than the one before.

## 2. XP per kill by Act 1 field at each clvl (V formula, S field averages)
Monster levels from monstats.txt `Level` and the monster lists of each Levels.txt row (`mon1` to `mon10`, read with `cmd/mpqcat`); XP per kill = L-XP(level) x Exp % x penalty. The averages weight each listed monster type equally and ignore champions, uniques and minions (U: those raise the played numbers, e.g. the Paladin logged 125 per kill in Catacombs 2 against 113 here). Not the density or kill rate of a field.

| field (monster levels) | clvl 14 | 16 | 18 | 20 | 21 | 22 |
|---|---|---|---|---|---|---|
| Blood Moor / Cold Plains / Stony Field / Dark Wood (1 to 5) | 1 to 13 | 1 to 3 | 1 to 3 | 1 to 3 | 1 to 3 | 1 to 3 |
| Black Marsh (5 to 8) | 44 | 16 | 4.5 | 4.5 | 4.5 | 4.5 |
| Tamoe Highland (8) | 63 | 33 | 3.9 | 3.9 | 3.9 | 3.9 |
| Cave 1 to 5 (1 to 8) | 2 to 49 | 2 to 21 | 2 to 4 | 2 to 4 | 2 to 4 | 2 to 4 |
| Crypt (7) | 46 | 18 | 3.8 | 3.8 | 3.8 | 3.8 |
| Jail 1 to 3 (9 to 10) | 91 | 70 | 36 | 4.6 | 4.6 | 4.6 |
| Cathedral / Catacombs 1 (10 to 11) | 107 / 102 | 100 / 96 | 59 / 57 | 18 | 5 | 5 |
| Catacombs 2 (11) | 119 | 119 | 74 | 28 | 6 | 6 |
| Catacombs 3 (12) | 140 | 140 | 113 | 60 | 33 | 7 |
| Catacombs 4 (12) | 133 | 133 | 107 | 57 | 32 | 7 |
| Andariel (boss, level 12, 916 %) | 1,282 | 1,282 | 1,037 | 551 | 305 | 65 |

Validation (V): the measured XP per kill of the Sorceress at clvl 15 to 20 was 2.9 (Burial Grounds), 4.5 to 4.9 (Dark Wood, Stony Field), 7.8 (Black Marsh) and 125 to 173 in Catacombs 2 and 3; the formula gives the same order (section 3 table).

Reading: Act 1 gives full XP to clvl 17 and only in Catacombs 2 to 4 (level 11 to 12); at clvl 20 only Catacombs 3 and 4 still pay, at clvl 21 one field, and at clvl 22 nothing. Act 1 has no field that pays after clvl 21, so "Act 1 is not worth it" becomes literally true at clvl 21 to 22.

## 3. Measured: game minutes per clvl (V, lab bot logs; one seed per class)
Method: the bot log writes one `minute` line per game minute (`docs/floormeasure.md`); per clvl I took the line count, the XP and kill deltas and the area id. Sources: lab dirs `earnedandy` (Paladin, seed 13, fresh to clvl 20, zero setup writes, 1,129 minutes), `sorcheld/out-clone` (Sorceress seed 7, fresh to clvl 20, 2,111 minutes) and `sorcheld/out-clone2` (resumed at clvl 20 to 21, 1,493 lines of which 670 at clvl 20). Wall time is 8 to 16 times shorter than game time in these lockstep runs (Paladin 1,127 game minutes in about 72 wall minutes, `earned-paladin-andariel-accel-2026-12-03.md`; clone2 about 8 game minutes per wall minute); at real speed Sorceress 14 to 21 would be about 41 hours.

### 3.1 Cumulative game minutes from the first minute at clvl 14
| to clvl | Paladin | Sorceress (default table) | Sorceress / Paladin |
|---|---|---|---|
| 15 | 44 | 81 | 1.8x |
| 16 | 99 | 228 | 2.3x |
| 18 | 223 | 637 | 2.9x |
| 20 | 517 | 1,591 | 3.1x |
| 21 | about 850 (S: 134k XP at 400 per minute, the clvl 20 rate) | 2,459 (V, clone plus clone2) | 2.9x |

### 3.2 XP per game minute at each clvl and where the time went
| clvl | Paladin XP/min (main fields) | Sorceress XP/min (main fields) |
|---|---|---|
| 14 | 744 (Catacombs 3 walk and fight) | 416 (Cat 4 walk, Black Marsh) |
| 15 | 782 (Cat 3, Black Marsh) | 296 (Stony Field, Crypt) |
| 16 | 944 (Cat 3, Cat 4) | 325 (Crypt, Black Marsh) |
| 17 | 974 (Cat, Black Marsh) | 270 (Dark Wood, Crypt) |
| 18 | 645 (Cat 1 to 3) | 188 (Mausoleum, Catacombs) |
| 19 | 643 (Cat, Tower Cellar) | 213 (Catacombs, Stony Field) |
| 20 | 399 (Cat, Cathedral); 417 and 517 in the two held-out Paladin runs (`pallheld`, 110 and 121 minutes at clvl 20) | 209 (clone) then 129 (clone2, 670 minutes) |

Area split at clvl 15 to 20 (V, minutes in the field, XP per minute, XP per kill):
- Paladin (734 min): Catacombs 2 176 min 866/min 125 per kill; Cathedral 130 min 479; Catacombs 1 101 min 667; Catacombs 3 90 min 1,032 (206 per kill); Black Marsh 90 min 141 (12.7 per kill).
- Sorceress, clone (1,702 min): Burial Grounds 259 min 28/min (2.9 per kill); Catacombs 3 210 min 584 (173 per kill, only 3.4 kills per minute); Black Marsh 185 min 70; Catacombs 2 161 min 602; Cold Plains 144 min 121; Stony Field 130 min 55; Dark Wood 104 min 66.
- Sorceress, clone2 at clvl 20 (669 min): Burial Grounds 96 min 10/min, Stony Field 80 min 44, Black Marsh 75 min 39, Dark Wood 63, Cold Plains 57; Catacombs 3 56 min 408 (118 per kill); Catacombs 2 50 min 335. Only 106 of 669 minutes were in the two fields that pay (S).
- Kills per minute are not the limit in the low fields (9 to 15 per minute there) but each kill is worth 1 to 8 XP; in Catacombs 3 the Sorceress kills 3.4 to 5 per minute against the Paladin's 5 to 7, because the default build puts every skill point into Charged Bolt until clvl 21 (V, `internal/plandata/build-sorceress_normal30.json` rows 13 to 20) and Andariel's resistances are 3x worse for it (the `sorceress_normal30_atk` note, V monstats.txt).
- Why the leveler picks Burial Grounds and the low fields at clvl 20: not traced (the plan rows and area logic were not read; U). The data say the choice, not the monsters, is what costs time.

### 3.3 What the Sorceress would cost with the right fields (S, not run)
Taking 600 XP per minute in Catacombs 2 and 3 (the measured clvl 15 to 20 rate) and 450 / 370 for clvl 18 to 19 / 20 (the 20-level penalty from section 2, scaled from the clone2 Catacombs figures 408 and 335): clvl 14 to 18 needs 203,102 XP, about 340 minutes; to 20 about 775; to 21 about 1,140 (against 637 / 1,591 / 2,459 measured). That is 45 to 54 percent fewer minutes. U: needs the fields to be safe and not exhausted (a Catacombs level holds about 100 to 200 monsters, `docs/research/areamon-trace.md`); `docs/levelsim.md` models a supply decay that would raise this.

## 4. Where staying in Act 1 stops paying (S from sections 1 to 3)
| clvl | Catacombs 3 XP per kill | kills for the next level | Act 2 Lair / Valley of the Kings XP per kill | kills for the next level there | Act 2 / Act 1 per kill |
|---|---|---|---|---|---|
| 14 | 140 | 252 | 235 / 271 | 150 / 130 | 1.7 to 1.9x |
| 16 | 140 | 393 | 235 / 271 | 234 / 203 | 1.7 to 1.9x |
| 18 | 113 | 760 | 235 / 271 | 366 / 317 | 2.1 to 2.4x |
| 19 | 87 | 1,236 | 235 / 271 | 457 / 396 | 2.7 to 3.1x |
| 20 | 60 | 2,234 | 235 / 271 | 571 / 495 | 3.9 to 4.5x |
| 21 | 33 | 5,035 | 235 / 271 | 714 / 619 | 7 to 8x |
| 22 | 7 | 29,534 | 216 / 271 | 971 / 774 | 31 to 39x |

- Act 2 Normal monsters are level 13 to 19 in the common fields (Sewers 13, Desert 14 to 17, Tombs and Lair 14 to 18, Valley 19; Tal Rasha's tombs 19 to 23), V monstats.txt and Levels.txt; no penalty for a clvl 14 to 21 hero except Tal Rasha's at the low end.
- Staying in Act 1 pays about as well as Act 2 only up to clvl 13 to 14 (Act 2 per kill already 1.7x at 14). From clvl 18 Act 2 is at least twice as good and each further Act 1 level is a trap: clvl 20 to 21 is 2,234 kills in Act 1 against about 500 in Act 2.
- Access: Act 2 opens after Andariel dies (S, quest chain; the board's `act1_done/sail_east` step). The leveling goal therefore cannot move to Act 2 before the gate. U: whether the bot survives the Act 2 fields at clvl 15 to 18; no run exists.
- XP per game minute in Act 2 is not measured: the same kill rate gives the section 4 ratios, but Act 2 monsters have more life and the kill rate may be 1/2 to 2/3 of Act 1's (U).

## 5. What clvl does Andariel need (V from the probe docs, CHEATED arena kit)
All arena numbers are mechanics only: SETUP-written level, gear tier T10, potions, scrolls, merc and Str 20, `writes after start: 0` (probe docs). They are not pace or balance evidence.

| class and table | clvl 15 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | source |
|---|---|---|---|---|---|---|---|---|---|
| Paladin, retreat on, merc on | clean 5/5 | - | - | - | - | - | clean | - | `bossarena-sweep-2026-12-03.md` 4.3 (12 of 12 clean seed-cells) |
| Paladin, retreat off | died | - | died | - | died | - | clean 4/5 | - | same |
| Sorceress default table, retreat off | - | 0/3 | - | 0/3 (1 kill after a death) | - | 2/3 | - | 1/3 | `sorceress-atk-arena-2026-12-03.md` section 2 |
| Sorceress Fire Ball (`sorceress_normal30_atk`) | - | 2/3 | - | 3/3 | - | 3/3 | - | 3/3 | same |

- Boss floor: `internal/plandata/boss_levels.go` has 14 / 13 recommended and 11 / 10 floor for every class (user recalibration 2026-11-24: a human kills her at clvl 9 to 10, so the gates in `actgates.json` are the unattended margin, not the game's need). Andariel is level 12 in Normal (V monstats.txt); the penalty only hurts the hero's XP, not her damage.
- The played Sorceress killed Andariel by accident as a plain monster at clvl 18, 21, 22 and 23 with the T18 kit (V, `andariel-heldout-sorceress-2026-12-03.md` section 2). The leveler clearing Catacombs 4 is therefore also a source of kills and a defect (the clone had already finished the quest and the held-out check measured nothing).
- Paladin cost to the gate: 44 game minutes after clvl 14 (section 3). Without the retreat the lowest clean level is 21 (about 850 minutes), so the retreat is worth more than any grind.
- Sorceress cost: gate 21 is 2,459 game minutes from clvl 14, gate 20 (with merc) 1,591. A gate of 18 is 637 and with better fields about 340 (S).

## 6. Recommendations (the owner decides; no change made)
| class | readiness gate (alone / merc) | game minutes from clvl 14 to the gate | expected kill rate (arena, mechanics only) | level goal before the boss |
|---|---|---|---|---|
| Paladin (retreat on) | 15 / 14, unchanged | 44 | 12 of 12 seed-cells clean | `reach:15` is enough; do not grind past it in Act 1 |
| Paladin (retreat off) | 21 / 21 | about 850 | 4 of 5 clean at 21 | do not use; turn the retreat on |
| Sorceress, default table | 21 / 20, unchanged | 2,459 / 1,591 | 2 of 3 at 20, 1 of 3 at 22 (not monotone) | `reach:21` costs 2,459 minutes, the longest step of the campaign |
| Sorceress, Fire Ball table | 18 / 18 (merc value 17 not tested; take 18 until a cell at 17 exists, U) | 637 (about 340 with Catacombs 2 and 3 only, S) | 3 of 3 at 18, 20, 22; 2 of 3 at 16 | `reach:18`; then Act 2 for XP |

Levers, cheapest first:
1. Make the Fire Ball table the default Sorceress attack table (data row, `sorceress_normal30_atk` as default or promoted). It is the only change that moves the Sorceress kill rate from 0 of 3 to 3 of 3 at clvl 18; it replaces 954 to 1,822 game minutes of grind (60 to 74 percent) and probably also speeds her leveling (Fire Ball on Act 1 monsters not measured, U).
2. Fix the Sorceress leveler's field choice at clvl 15 and later (Catacombs 2 and 3 instead of Burial Grounds, Stony Field, Black Marsh, Dark Wood, Cold Plains): about half the minutes at any gate (section 3.3, S; the plan-row logic not read). Needs its own card.
3. A merc: one level off the gate (`levelMerc`), a small saving (about 40 to 100 minutes at clvl 17 to 20) and cheap.
4. The staged retreat: decisive for the Paladin (21 to 15), inert for the caster (V, `bossarena-sweep` and `sorceress-atk-arena`).
5. Leveling in Act 2: only after Andariel. Gives 2x to 8x the XP per kill at clvl 18 to 21 and removes the clvl 21 wall; needs a survivability run first (U).
6. Not changing the gate: the Sorceress gate stays 21 / 20 and the campaign pays 1,600 to 2,500 game minutes for it. Reasonable only if the default table stays and the owner prefers margin over speed.

## 7. Limits and open points
- One seed per class timeline; XP per game minute varies 300 to 970 across clvl for the same Paladin (section 3.2).
- Section 2 averages weight monster types equally and exclude uniques, champions and minions (played numbers are higher in Catacombs 2 and 3).
- Act 2 kill rates and survival unmeasured; Act 2 XP per kill uses the formula only.
- The leveler's reasons for the low fields (plan rows, `reach_level` goal, the quest taps for Burial Grounds) were not read; one possible cause (the `den`, `burial` taps and Blood Raven) would explain the Burial Grounds minutes (U).
- Merc kills: `Fight::merc_share` gives the merc its own award; whether the player also gets full XP on a merc kill was not traced against game.exe (U).
