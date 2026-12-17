# El rows: formulas as an oracle spec for `mf2a_el.py`

> status: result, 2026-12-17, card `elreference` (TASK-2093). Docs only, no game, no Go, no emulator run. Source: section 4 b and c of `engine-knowledge-2026-12-05.md`, re-read here in the three source trees.
> Tags: **V (read)** I read the lines named in the public source trees; **UNVERIFIED** not checked against game.exe or a run; **J** judgement. Nothing here is V run (no number was produced by game.exe). The prior art is the oracle SPEC; the oracle itself stays game.exe through the emulator.

## 0. Result

- `tools/emu/mf2a_el.py` does not exist in the tree (checked in this worktree and with `git log --all`): the fidelity docs (`act2-monster-fidelity-a-desert-2026-12-05.md:128,191`, `fidelity-open-items-2026-12-05.md:39,97,112`) list it as "to write from `monster_damage.py`", and `monster_damage.py` does not exist either. The closest existing scripts are `tools/emu/monster_hit.py` (its `dmg` function, FUN_0057b420, physical stats 21/22 only) and `tools/emu/mh_rows.py` (table-only El columns, `--el`). So "where it matches or differs" below is stated against (a) what those docs say mf2a_el.py will compute and (b) what `mh_rows.py` / `monster_hit.py dmg` compute today. I did not edit anything under `tools/emu`.
- Eight formulas (F1 to F8). Two differences from the existing helpers that matter: `mh_rows.py` does not apply the nine-roll chance, the random type, or the NoRatio quirk of the El columns (F1, F2, F3), and `monster_hit.py dmg` has no El side part at all (F4 to F8).
- A D2MOO reading trap (F2): its local names `nElemMinDamage` and `nElemMaxDamage` are swapped; the net effect is min stat = ElMinD, max stat = ElMaxD.

Files read (all read-only): `~/d2d-lab/priorart/D2MOO/source/D2Game/src/MONSTER/MonsterMode.cpp`; `.../D2Game/src/UNIT/SUnitDmg.cpp`; `.../D2Common/src/DataTbls/MonsterTbls.cpp`; `.../D2Common/include/D2StatList.h`, `D2Combat.h`; `~/d2d-lab/priorart/redivivus/Source/D2Game/Unit/SUnitDmg.cpp` (lines 90 to 110 only); `~/d2d-lab/priorart/diablo-2-recompilation/docs/specs/combat/damage.md` (340 to 360), `delivery.md` (215 to 240, 322 to 335); in this repo `tools/emu/mh_rows.py`, `tools/emu/monster_hit.py` (header), the two fidelity docs above. Not read here: Redivivus `Monsters.cpp:3874` onward and `SUnitDmg.cpp:721-760` (the engine-knowledge doc cites them; D2MOO lines are the ones I verified).

Line numbers below are D2MOO `source/` relative: **MM** = `D2Game/src/MONSTER/MonsterMode.cpp`, **SD** = `D2Game/src/UNIT/SUnitDmg.cpp`, **MT** = `D2Common/src/DataTbls/MonsterTbls.cpp`. game.exe 1.14d addresses given in the D2MOO comments: MM `UpdateModeAttackStats` = `0x005A4F50`; SD `ApplyPoisonDamage` = `0x0057AC50`, `CalculateTotalDamage` = `0x0057C1E0`.

## 1. Formulas

### F1. Which El slots fire, and the chance roll

- Inputs: monster row `El{i}Mode`, `El{i}Pct[difficulty]` (i = 0..2), the mode being built (`nMode`), the unit's seed.
- Rule (V read, MM:262-272): for i in 0, 1, 2 in order: skip unless `ElMode[i] != 0` and `nMode == ElMode[i]` (equality with the mode being built; the attack mode that built it is 8 for A1, 16 for A2, 32 for S1 by the three branches at MM:221-241; the El mode column is compared with the same numbers). Then `chance = ElPct[i][difficulty]`; the slot fires when `chance != 0` and (`chance >= 100` or `seedRoll(unit) % 100 < chance`). `chance >= 100` makes NO draw; `chance < 100` draws exactly once from the monster's own seed (`ITEMS_RollRandomNumber(&pUnit->pSeed)`, MM:271), in slot order, before F2's possible draws.
- Tag: V read (D2MOO); the draw order matters for any seed-after comparison. UNVERIFIED against game.exe bytes in this card (engine-knowledge section 4b said the same function is `FUN_005a4f50`; it carries the 1.14d address in the D2MOO comment, MM:161).
- Worked example (hypothetical row): El1Mode A1, El1Pct 40 (Normal), mode A1 built, seed roll r: fires when r % 100 < 40; one seed draw. With Pct 100: fires, no draw, seed unchanged. With Pct 0: never fires, no draw.
- mf2a_el.py: the docs plan "per row: FUN_005a4f50 then the record builder" so the draw is in the oracle by construction. `mh_rows.py` differs: it prints `Pct or 100` (`or 100` turns a 0 into 100, mh_rows.py:68), which is the opposite of the engine (0 never fires). Treat the helper's pct column as a display, not as the chance. Do not feed its output into the oracle cases without fixing that `or 100`.

### F2. The row's El numbers: ratio, NoRatio, expansion multiplier

- Inputs: MonLvl `DM[difficulty + offset]`, row `El{i}MinD`, `El{i}MaxD`, `El{i}Dur` (each per difficulty), the `NoRatio` flag, `nMultiplier`, expansion flag.
- Rule for the values before F1's switch (V read):
  1. `ElMinD = ApplyRatio(DM, El{i}MinD, 100)`, `ElMaxD = ApplyRatio(DM, El{i}MaxD, 100)`, `ElDur = El{i}Dur` (MT:691-695, slot 2 at 707-711, slot 3 at 723 onward). `ApplyRatio(v, m, 100)` is `m * v / 100` with truncation toward zero in the normal range (MT:946-957).
  2. NoRatio rows: the code writes the raw column to `nS1MinD`/`nS1MaxD` (MT:685-688) and does NOT write `nElMinD`/`nElMaxD`/ the 0 init stays. `nElDur` is still written (MT:695). So a NoRatio El row has min = max = 0 and only the duration (d2-recon `damage.md:345-348`: V read there too, tagged [C]; 31 NoRatio rows, only `firegolem` has an El column).
  3. Expansion and `nMultiplier != 0` (evil monsters on Nightmare or Hell with player count 2 or more, `{0,0,8,16,24,32,40,48,56}`, then `8 * count - 16` above 8, MM:197-212): `min = ElMinD + mult * ElMinD / 128`, `max = ElMaxD + mult * ElMaxD / 128`, `dur = ElDur + mult * ElDur / 128` (MM:279-284). Player count 1 gives mult 0 (no change). In non-expansion games the multiplier is not applied to El at all.
  4. **Trap**: the D2MOO locals are crossed: `nElemMinDamage = nElMaxD`, `nElemMaxDamage = nElMinD` (MM:277-278, 281-282) and the stat writes are crossed back (`STAT_..MINDAM <- nElemMaxDamage`). Net: min stat = ElMinD (scaled), max stat = ElMaxD (scaled). A port that copies the names without the crossing writes min and max reversed.
- Worked example (hypothetical): Normal, single player, MonLvl DM = 50, row ElMinD 20, ElMaxD 40, ElDur 5: min 50*20/100 = 10, max 50*40/100 = 20, dur 5. With 3 players on Hell (evil row, expansion): mult 16, min 10 + 16*10/128 = 11, max 20 + 16*20/128 = 22, dur 5 + 16*5/128 = 5.
- Tag: V read (D2MOO MT and MM). Game.exe's own `MonLvlStats` is the oracle, `0x00653BC2-0x00653C2D` per d2-recon (damage.md:345-347, [C] there).
- mf2a_el.py: the docs say the oracle runs the real record builder, so F2 is implicit. `mh_rows.py` matches F2 step 1 for non-NoRatio rows (`scale()` is `base * v // 100`, python floor division; equal to C truncation for the non-negative values in the tables, UNVERIFIED for negatives) and keeps the NoRatio raw value as the min/max (`scale` returns `v`), which DIFFERS from step 2 (the engine zeroes it). It also ignores the multiplier of step 3 and only keeps rows with `max > 0`, it needs `ElMaxD` raw, not the scaled value. Use it only for picking row ids.

### F3. Type switch: stat ids written

- Inputs: `ElType[i]`, F2's min, max, dur.
- Rule (V read, MM:289-343; stat ids counted from `D2StatList.h` enum order, STAT_INVALID excluded, matches engine-knowledge 4b and d2-recon `damage.md:353`):

| type (D2Combat.h) | stats written (id) |
|---|---|
| 1 fire | min 48, max 49 (STAT_FIREMINDAM, FIREMAXDAM; the enum run is fire 48/49, lightning 50/51, magic 52/53, cold 54/55: ids counted by me from the enum, not printed in the file) |
| 2 ltng | lightning min/max |
| 3 magic | magic min/max |
| 4 cold | cold min/max and stat 56 = dur (COLDLENGTH, `D2StatList.h:70`, the entry right before POISONMINDAM) |
| 5 pois | stat 57 = 10 * min, 58 = 10 * max, 59 = 2 * dur |
| 6 life | 60 min, 61 max |
| 7 mana | 62 min, 63 max (plain values, no `<< 8`) |
| 8 stamina | 64 min, 65 max |
| 9 stun | 66 = dur only |
| 10 rand | draw `seedRoll % 5 + 1` from the unit's seed, then switch as that type; dur = 25 when it is 0 (MM:290-298) |
| 11 burn | burning min/max (316/317 per d2-recon) and fire length 315 = dur |
| 12 freeze, 0 | nothing (default case) |

  Seed draws: F1 (conditional), type 10 (one more draw). Nothing else here draws.
- Tag: V read for the mapping; the numeric ids of fire/ltng/magic/burn rows are my enum count (UNVERIFIED against game.exe) and d2-recon marks types 3 and 6 to 12 "[I] never applied in logs" (damage.md:353-357). Poison `x10`/`x2`, cold dur and 1, 2, 4, 5 are [C] there (308, 611, 108, 298 applications) but that is d2-recon's log, not our run.
- Worked example (hypothetical): F2 gave min 10, max 20, dur 5. Mana: stats 62 = 10, 63 = 20. Poison: 57 = 100, 58 = 200, 59 = 10. Cold: min 10, max 20, stat 56 = 5.
- mf2a_el.py: the docs list "reading stats 0x39 to 0x3b, 0x3e / 0x3f and stamina" (`fidelity-open-items-2026-12-05.md:97`): 0x39 to 0x3b = 57 to 59 (poison), 0x3e / 0x3f = 62/63 (mana), "stamina" = 64/65 (0x40/0x41). This agrees with F3. Missing from that list: 56 (cold length), 60/61, 66, and fire/lightning/magic ids; add them if rows with those types are in the case list (the desert list includes fire and lightning rows).

### F4. The hit roll for the El stats (points to 256ths)

- Inputs: the attacker's El stats from F3, `nSrcDam` (128 when the skill passes none: `SD:261-264`), the attacker's seed.
- Rule (V read, SD:360-405 for srcdam 128, SD:406-469 for other srcdam):
  - fire, lightning, cold, magic: `max256 = stat_max << 8`; rolls only when `max256 >= 8`; `min256 = stat_min << 8`; `val = min256 + (max256 > min256 ? rand_limited(seed, max256 - min256) : 0)`; clamp at 0 from below. Mastery bonus percentages (STAT_PASSIVE_*_MASTERY) are 0 for monsters (the engine reads them; UNVERIFIED that a monster row never has them). Branch srcdam == 128: `SUNITDMG_RollDamageValueInRange` (SD:746-762, no scaling). Other srcdam: the roll, then `val * nSrcDam / 128` (SD:~426, per element).
  - life, mana, stamina drain (attacker is a monster and not a hireling, hit flag `LIFEDRAIN`/`MANADRAIN`/`STAMINADRAIN` not already set): same roll on stats 61/60, 63/62, 65/64 (`<< 8`, `>= 8` guard, else `max(acc, 0)`), then `leech += leech * nSrcDam / 128` (SD:~483-520). Note `+=` with nSrcDam 128 doubles the value on this line as D2MOO prints it: `dwManaLeech += dwManaLeech * nSrcDam / 128` (SD:~512). UNVERIFIED which of this or the engine-knowledge reading "scales by srcdam over 128" is the true game.exe behaviour; they differ by a factor of 2 for srcdam 128. This is the most important open point of F4.
  - poison: the stats are used WITHOUT `<< 8` (SD:598-633): `min = stat_57`, `max = stat_58`; `mastery` percent; `pois = min + rand_limited(seed, max - min)` when `max > min` (only when `stat_58 > 0`); clamp at 0; `pois = pois * nSrcDam / 128`. So the stored poison figure is "10 * ElMin .. 10 * ElMax", used as 256ths per frame (F6).
  - `rand_limited(seed, n)` draws once from the attacker's seed per element roll with `max > min` (exact LCG is the game's; `monster_hit.py` ports it as `lcg`/`rand`, multiplier 0x6AC690C5, high word carry, `%` by bound, `& (bound-1)` for powers of two). `SEED_RollLimitedRandomNumber` itself I did not read; the port is the existing one, tagged V run in the monsterhit trace for the physical roll.
- Draw order inside the hit (the one that sets the seed after): physical (not El), fire, lightning, cold, magic, then life/mana/stamina leech (monster, non-hireling), then poison length work (no draw). For exact seed-after comparison the oracle must run the real function, not a Python model.
- Worked example (hypothetical, srcdam 128): mana row min 10, max 20: `min256 = 2560`, `max256 = 5120`, range 2560; roll `r in [0, 2560)`; value = 2560 + r, i.e. 10.0 to 19.99 points. A row with max stat 0 (< 8 after the shift is only possible for max 0) rolls nothing (engine-knowledge 4b says "a max below 8" meaning below 8 in 256ths = under 1/32 point; with integer stats `max << 8 >= 8` is true for any max >= 1, so in practice only max 0 skips: J, not a game.exe finding).
- Tag: V read (D2MOO), UNVERIFIED in game.exe for the drain `+=` line.
- mf2a_el.py: matches the plan if it runs the real hit-fill function; DIFFERS from `monster_hit.py dmg`, which hooks only the physical roll `min << 8 + rand((max - min) << 8)` and has no El rolls.

### F5. Applying mana and stamina drain to the defender

- Rule (V read, SD:1325-1350; d2-recon `delivery.md:230-231,[C] 462 deliveries for mana`): `mana = mana - leech`, set to 0 when the result `< 256`; the same for stamina. Life: `hp - total`, 0 when `< 256`. The check happens only when `leech > 0`.
- Worked example: defender mana 12.5 points (3200), leech 2560 + r with r = 100 (so 2660): 3200 - 2660 = 540 >= 256, mana 540 (2.1 points). With r = 600: 3200 - 3160 = 40 < 256, mana set to 0 (the remainder under one point is forfeited). With leech larger than mana: negative, below 256, so 0.
- Tag: V read (D2MOO), [C] in d2-recon for mana; stamina [I] (not logged there). UNVERIFIED in game.exe by us.
- mf2a_el.py: the plan reads "mana rows through `mana_burn.py` ... stamina through the player defender runner" (`fidelity-open-items:112`); `mana_burn.py` does not exist in `tools/emu` either (the nearby files are `sk_mana.py`, `msk_mana.py`, etc.). The unit warning stands: the unique mod Mana Burn writes 256ths, an El row writes plain points (damage.md / delivery.md B4, 226 of 226 hits). Do not share a case builder.

### F6. Poison: per-frame figure, length, state

- Rule (V read):
  1. Figure: F4's poison roll `p` (10*ElMin .. 10*ElMax, srcdam 128 means no scaling). `dwPoisDamage = p` (SD:630-631).
  2. Length (only if `p != 0`): `len = stat_59` (= `2 * ElDur`) unless the attacker has `POISON_OVERRIDE_LENGTH > 0` (then that value); if the attacker's `POISON_COUNT > 1`, `len /= poison_count` (SD:633-646).
  3. Resistances: poison damage by `STAT_POISONRESIST` (cap `MAXPOISONRESIST`, piercing `PASSIVE_POIS_PIERCE`); length by `ITEM_POISONLENGTHRESIST` (table row `Plen`, SD:777-782 in the `sgDamageStatTable`).
  4. Total hit damage includes the poison figure once (`dwDmgTotal = phys + fire + ltng + mag + cold + pois`, SD:939). That is the one point where the per-frame figure acts as immediate damage as well.
  5. Applying (`ApplyPoisonDamage`, SD:1472-1516, game.exe 0x0057AC50): returns when `len <= 0` or `dmg <= 0`. For a monster defender it re-arms the regen event. If the defender already has the poison state: when `-HPREGEN <= dmg` it sets the expiry to `frame + len` and `HPREGEN = -dmg`; otherwise nothing changes (the larger figure stays; a longer but weaker poison does not extend it). Otherwise it creates the state with `HPREGEN = -dmg`, expiry `frame + len`.
- Total life lost over the state: `figure * len / 256` points (HPREGEN is in 256ths of a point per frame; the engine-knowledge doc says the same, V in d2-recon `delivery.md` D4; D4 is tagged [I] there). For a full roll: `ElMin*10 .. ElMax*10` times `2*ElDur` / 256.
- Worked example (hypothetical): F2 gave min 10, max 20, dur 5: stats 57 = 100, 58 = 200, 59 = 10. Roll p = 150, len = 10 frames. HPREGEN = -150. Over 10 frames: 150*10/256 = 5.86 points, plus the one-time `p` = 150/256 = 0.59 points in the hit total (item 4). With 50% poison resist: p -> 75 and the damage scale halves; length cut only by `poisonlengthresist` (0 here).
- Tag: V read (D2MOO); [I] in d2-recon (D4); UNVERIFIED in game.exe by us. The unit of HPREGEN (256ths per frame) is not checked here, only taken from the same two sources.
- mf2a_el.py: the plan names "poison conversion" among the checked items (`fidelity-open-items:112`); to be an oracle it must read stats 57 to 59 after the builder (F3) and the figure/length after the hit (F4, F6 steps 1 and 2) and run the real `COMBAT_ApplyPoison` at `0x0057AC50` for the state result. An engine-knowledge reading stays unmatched by any script for steps 3 and 5 (resist and stacking), because `monster_hit.py` hooks the stat getters; they would need hooks for `POISONRESIST` and the state list.

### F7. Cold, stun, burn, rand lengths (outside the 4 b/c claims, listed so the script's row list is complete)

- Cold: `ColdLen += nSrcDam * stat_56 / 128` when `ColdDamage > 0` (SD:656-659, V read). Stun and burn: F3 gives stat 66 and 315; the stun length is capped 250 and 13 for hirelings (SD:1345-1362). UNVERIFIED anything beyond this; not in the card's scope.

### F8. Defence-side order (so the oracle compares the right number)

- `SUNITDMG_CalculateTotalDamage` runs the 12-row table in order (phys, fire, ltng, cold, magic, then lengths, poison, then the monster-only drains) with `ApplyResistancesAndAbsorb` per row (SD:782-940); the drain rows (bMonsterDamageOnly 1) are handled only for monster attackers. Total includes life drain too (`dwDmgTotal += dwLifeLeech` when attacker is a monster, SD:~940). V read; for mana and stamina the defender subtraction is F5.

## 2. Matrix of the oracle spec (what a case must carry)

| field | source | note |
|---|---|---|
| row id, difficulty, expansion flag, player count | MonStats, DifficultyLevels, game | F1, F2 |
| El{i}Mode/Type/Pct/MinD/MaxD/Dur per difficulty, NoRatio, MonLvl DM | tables | F1, F2; use the real builder, do not re-implement |
| mode built (8, 16, 32) | case | F1 equality |
| attacker seed (2 words) | case | F1, F3 type 10, F4 order |
| srcdam (128 for melee) | case | F4 |
| defender mana, stamina, life, resists, poison state | case | F5, F6 |
| outputs to compare | stats 56 to 66, 316/317/315, hit record elemental fields, drain fields, defender stats, poison HPREGEN and expiry, seed after | |

## 3. Differences found (what to fix or watch when writing the script)

| # | item | against | tag |
|---|---|---|---|
| X1 | `mh_rows.py` prints `El{i}Pct or 100`: 0 shows as 100, engine never fires on 0 | F1 | V read |
| X2 | `mh_rows.py` NoRatio rows: raw column shown as min/max; engine zeroes El min/max, keeps only the duration | F2 | V read (D2MOO MT:685-695, d2-recon damage.md:345) |
| X3 | `mh_rows.py` has no expansion multiplier and no player count | F2 | V read |
| X4 | D2MOO crosses min/max local names (net no crossing) | F2 | V read |
| X5 | `monster_hit.py dmg` models only the physical roll (stats 21/22) | F4 | V read of the header |
| X6 | the leech lines: D2MOO writes `leech += leech * nSrcDam / 128`, engine-knowledge 4b reads "scales by srcdam over 128"; factor 2 apart for srcdam 128. Decide by running the real function | F4 | UNVERIFIED, highest value |
| X7 | `mana_burn.py` and `monster_damage.py` named in the plan do not exist | script | V read (listing) |
| X8 | engine-knowledge 4b says "stats are in points, roll shifts left 8, scales by srcdam over 128" for El in general; for poison there is no shift and the figure is in 256ths per frame already (4 c is right, 4 b's "in points" does not apply to poison) | F3, F4 | V read |

## 4. Proposed cases for the first run (no run done here)

- Desert rows from the plan (`zombie5, sandraider2, clawviper2, clawviper3, swarm1, scarab1, scarab2, scarab4, mummy3, unraveler2`), and `wraith3`, `wraith4` (mana), `swarm2` mode A1 (stamina), for difficulty 0..2, player count 1 (and 3 for the multiplier), 100,000 seeds each. First compare the stats 56..66 after F3, then the hit record, then the defender, then the seed.
- Hooked-getter note: the stat getters and `FUN_0057cb00` style hooks of `monster_hit.py` give the pattern; only a mana/stamina/poison defender needs extra hooks.

## 5. Dead ends and limits

- I could not read game.exe here (docs only); every statement is from the three public trees, so every tag is V (read) of source, never V run. A claim a PR rests on needs the emulator run of F3 to F6.
- Redivivus `Monsters.cpp` and `SUnitDmg.cpp:721-760` were not opened (D2MOO lines used instead).
- I did not verify `SEED_RollLimitedRandomNumber` (no definition found by grep in D2Common/Fog source paths I searched); the physical-roll port in `monster_hit.py` is the existing reference.

## 6. Shared-file lines for the merger

None. The card's generated lines are enough.
