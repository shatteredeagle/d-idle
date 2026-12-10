# decomp60: re-audit of decomp56 and decomp57 from the real entry, then the Summoner's three carried spells, game.exe vs d2d vs bot (2026-12-10)

> status: current, 2026-12-10 (card decomp60, Sonnet; docs and `tools/emu/d60_*` only: no game, no Go change, no fork change, nothing pushed or posted). Re-audits [decomp56](decomp56-melee-el-side-parts-2026-12-10.md) and [decomp57](decomp57-andariel-poison-and-modes-2026-12-10.md) for the class of mistake found in decomp58 (see [decomp58c](decomp58c-duriel-hf-verify-2026-12-10.md)): an oracle that starts at a callee and skips the calls the real caller makes first. Then traces the highest-value untraced Act 2 behaviour for the Sorceress and Paladin gate: the Summoner's Fire Ball, Glacial Spike and Frost Nova (item D5 of [act2-monster-fidelity-d-bosses](act2-monster-fidelity-d-bosses-2026-12-05.md), "covmissiles2 not compared"). Data: `data/decomp60-*`.

Tags: **V run** game.exe's own code run under the emulator (the upstream tools/emu checkout used since decomp52, scripts `tools/emu/d60_*`, run locally in 7 to 15 s each, no game); **V read** disassembly (`disasm.py`); **D** MPQ tables; **I** inferred; **U** unverified. d2d side = upstream main as built in the shared act1refresh scratch build (`32caac44`); the fork head and the shipped line were not run (U for them).

## 0. Answer

1. **decomp56 still holds from the real entry (V re-run, 996 of 996).** The mode overlay `FUN_005a4f50` is reached in the game through the mode entry `FUN_005a7c20` (from `FUN_005dead0`, the call every think makes, or `FUN_005ddf90` for melee), which first runs `FUN_005a68e0` (leave the old mode) and `FUN_005a63f0` (rate, start). I ran that entry on the same 996 (difficulty, row, mode) cases decomp56 ran with the overlay alone: the El and damage stats (0x15, 0x16, 0x30..0x42) are identical in all 996, including the 36 D1 cases. The overlay does not stack (a second A1 swing writes the same numbers) and is gone when the mode ends (V run, section 2). No banner needed.
2. **decomp57 holds except for two rows (V re-run on a sample).** Its "from the function's entry" oracle hooked the stat getters, the mode record (with the AnimData speed typed in) and the current skill, so it never ran on a real unit. Through the real entry on a real Andariel, with the case's stats set on the unit, the stored rate (unit +0x4c) equals decomp57's value in 33 of 33 sampled cases that entered the mode: NU 7 (the unit is born in NU, so trivially entered), GH 6, A1 melee 7, A1 bolt 6, SC 6, WL 1. **Not re-run: WL (5 cases) and SQ (6 cases)**: `FUN_005dead0` did not enter those modes in my harness. SQ is her spray, a SEQUENCE skill whose rate game.exe reads from the sequence record (+0x3c), not from `FUN_00623f50` alone (boss-fidelity-static Q3). So decomp57 Q1 "SQ 256" and the "567 of 567" claim stand only for `FUN_00623f50`'s value, and the spray's real cadence stays U. Proposed banner for decomp57 in section 6.
3. **The Summoner's three spells: d2d equals game.exe on the element pair, the level, the length and the 64-missile ring in 9 of 9 cases (floor of the game's 256ths), exactly equal in 4 of 9 (V run both sides).** game.exe runs the think's own start `FUN_005dead0(game, unit, SC, skill, target)` on a real Summoner, then its per-frame event runner `FUN_005414d0`, which reaches the skill's action event and `FUN_0059fa30` by itself on frame +8; no stat or level is written. The skill level is the unit's own: Sk lvl + 0 / 3 / 7 (Glacial Spike 6 / 9 / 13, Frost Nova 5 / 8 / 12, Fire Ball 5 / 8 / 12), the same as d2d's `monster_skill_level`. The think does NOT set a level before the start (section 1, Q2): the Duriel trap of decomp58 does not exist here.
4. **One small d2d deviation (D1): d2d keeps whole points, game.exe 256ths.** In 5 of 18 bounds the game's value ends in .5 (Normal Glacial Spike max 61.5; Nightmare Nova max 21.5, Fire Ball 51.5 to 66.5; Hell Nova max 35.5, Fire Ball 97.5 to 116.5) and d2d truncates (61, 21, 51 to 66, 35, 97 to 116): about 0.5 points a hit, under 1 percent (I). The hit-side roll was not compared (U).
5. **No PR candidate** (section 6): D1 is real but tiny, and no fix was built or measured before / after.
6. **Bot findings:** the Summoner script models only potions and "raised adds" (he raises nothing) and quotes his life as "129..172 (V)", which is the MonStats column, not game.exe's life (section 5).

## 1. Questions (Summoner)

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | Which skills does the Summoner carry, and what do the think and the table say? | Sk1 Glacial Spike (id 55, lvl 6), Sk2 Frost Nova (44, lvl 5), Sk3 Fire Ball (47, lvl 5), Sk4 VampireFirewall (lvl 7), Sk5 Weaken (lvl 4); all Sk?mode SC; aip1..8 Normal 85 / 5 / 63 / 40 / 120 / 33 / 5 / 40 (NM aip1 93, Hell 98, aip5 100 / 80, aip6 20 / 10) | MonStats `summoner` (hcIdx 250) | D |
| Q2 | What does his think do before it starts a spell? | `FUN_005f85c0` calls `FUN_005dead0(game, unit, mode byte [row+0x184], skill [row+0x178], target, x, y)` at `5f8781` and at `5f8844`, `5f888d`, `5f88dd`, `5f892b`, `5f8988`. Its other calls: `59c330` (his quest opens on the first think), `5defe0`, `5ddc30` (target pick), `6488c0` / `648900` (target coordinates), `5de200`, stat getters. **None sets a skill level**: no `FUN_0056deb0` or `FUN_00647280` (the Duriel think `FUN_005f67b0` has both). The level is whatever the unit's skill list holds | `5f85c0` whole function read | V read |
| Q3 | What is the unit's skill level, and the missile's? | Unit level before the start (`FUN_006447b0`): Glacial Spike 6 / 9 / 13, Frost Nova 5 / 8 / 12, Fire Ball 5 / 8 / 12 (Normal / Nightmare / Hell) = Sk?lvl + DifficultyLevels bonus 0 / 3 / 7. The missile builder's param +0x30 (level) in the real chain is the same number in all 9 cases | `d60_sum_game.py` | V run |
| Q4 | When does the missile appear? | `FUN_005dead0` returns 1, the mode goes to SC (7), events pending at +8, +12 and +15 (the first two are the action and the end, the third the unit's first think: I, by their frames). `FUN_0059fa30` is called by the event runner on frame +8 in all 9 cases and the mode is NU again on +12. Glacial Spike and Fire Ball make 1 missile, Frost Nova makes 64 (flags 0x21, rows 96, 62, 119) | `d60_sum_game.py`, `d60_sum_cadence.py` | V run |
| Q5 | What does each missile carry? | Physical 0 / 0 in all 9 (his own damage stats 0x15 / 0x16 are 0 / 0: no MonStats melee numbers). Element in 256ths, read right after the frame that made it (the unit is freed later): Normal Glacial Spike cold 13056 / 15744 (51 to 61.5), Frost Nova cold 2560 / 3584 (10 to 14) with length 300, Fire Ball fire 8192 / 11264 (32 to 44). Nightmare 78 to 90, 16 to 21.5 / 375, 51.5 to 66.5. Hell 130 to 144, 28 to 35.5 / 475, 97.5 to 116.5. Skills.txt's synergy term (`EDmgSymPerCalc`, e.g. Fire Bolt + Meteor) adds 0 on both sides: a monster owns neither | [data](data/decomp60-sum-game.txt) | V run |
| Q6 | What does d2d make of the same spell? | The real loader and the real `andariel_missile` (`ai.cpp:839`, the function the Summoner's cast ends in; carried skill = the Skills.txt row; level = `rules::monster_skill_level(Sk?lvl, difficulty)` as `skill_level()` at `ai.cpp:982`): the same level, the same cold / fire pair in whole points, the same Nova length, physical 0 / 0. The Frost Nova branch makes 64 damaging missiles (`ai.cpp:2834`..`2844`), as the game does | [data](data/decomp60-sum-d2d.txt), [compare](data/decomp60-sum-compare.txt) | V run (probe), V read (call sites) |
| Q7 | How does the Summoner come out of `FUN_00555230`? | Bare spawn (no boss init): level 18 / 55 / 80, life 82 / 1417 / 5405, defence 165 / 546 / 1129, fire, lightning and cold resist 50 / 50 / 75 (stat 0x27, 0x29, 0x2b), poison and magic 0, walk velocity percent 75, damage 0 / 0, to-hit 0. The act2 fidelity doc's "life 328 to 440" is 4 x 82 (I: the boss multiplier step is not in this spawn) | [data](data/decomp60-sum-life.txt) | V run (bare spawn), I (the x 4) |

## 2. Audit of decomp56 and decomp57

### 2.1 Method and why

The lesson of decomp58c: the oracle must start at the function the claim is about and include every call the real caller makes first. For decomp56 the claim is "what stats does a monster's mode start write". Its oracle called `FUN_005a4f50` on a fresh unit. The real caller `FUN_005a7c20` (reached by every think through `FUN_005dead0`, and by melee through `FUN_005ddf90`, which calls `5a7e60` then `5a7c20`) runs `FUN_005a68e0` (leave the old mode) and `FUN_005a63f0` (the rate, the mode start) before the overlay (`5a7d2f`..`5a7d39`), and `FUN_005a4350`, `FUN_005a78a0` after. For decomp57 the claim is "what rate does the unit store"; its oracle called `FUN_00623f50` with hooked inputs.

### 2.2 decomp56, claim by claim

| decomp56 claim | Re-run | Result |
|---|---|---|
| Q1/Q2: the overlay writes the El stats from ONE `FUN_006538a0` call (percent of the level's damage) | all 996 (difficulty, row, mode) cases of decomp56 through `FUN_005dead0` -> `FUN_005a7c20`, same game seed and spawn order (same unit seeds): stats 0x15, 0x16, 0x30..0x42 compared with the overlay-alone run (`d60_el_chain.py direct` / `chain` / `cmp`) | 996 same, 0 differ ([data](data/decomp60-el-chain-cmp.txt)); the unit is in the asked mode afterwards (mode 4: 720 cases, 5: 216, 7: 24, 8: 36) |
| Q3: Andariel's melee poison 20 / 20 / 60 (Normal), 240 / 130 / 66 (NM), 280 / 280 / 450 (Hell) | Andariel A1 through the real entry, per difficulty | 0x39 / 0x3a / 0x3b = 20 / 20 / 60, 240 / 130 / 66, 280 / 280 / 450 ([data](data/decomp60-el-twice.txt)) |
| D1: slots 2 and 3 take slot 1's numbers | contained in the 996 | holds (the 36 D1 cases are among the 996 equal ones) |
| Q7 / D2: the chance is rolled once at the mode start | the chain used the same unit seeds and reached the same stats for rows under 100 percent: no earlier call in the entry draws from the unit's seed (V run, 996 equal) | holds |
| new check: stacking and end | A1 twice in a row, then 40 frames of the event runner: the stats are the same after the second start (the leave step removes the first) and 0 after the mode ends (NU) | no stacking, bounded by the mode (V run) |

Not covered by the re-run: melee goes through `FUN_005ddf90` (V read: it calls `5a7e60`, `5a7c20`), not `FUN_005dead0`; the overlay's inputs (mode, unit) are the same, so I take them as one path (I). decomp56 needs no banner.

### 2.3 decomp57, claim by claim

| decomp57 claim | Re-run | Result |
|---|---|---|
| Q1/Q2: her rates NU 160, GH 128, A1 256, SC 256 equal d2d | 44 cases (every 13th of its 567, `d60_rate_chain.py`): the case's stats (0x43, 68, 69, FHR, IAS, non-zero ones) set on a real Andariel, then `FUN_005dead0(mode, skill)` and the unit's +0x4c read | NU 7 of 7, GH 6 of 6, A1 melee 7 of 7, A1 bolt (skill 201) 6 of 6, SC (skill 164) 6 of 6, WL 1 of 1: **33 of 33 equal the value decomp57 recorded** ([data](data/decomp60-rate-chain.txt)) |
| the same for WL | 5 more cases did not enter WL through `FUN_005dead0` (mode stays NU): the walk is started by `FUN_005dec80` | U for the real entry; decomp57's value stays V run through a hooked `FUN_00623f50` |
| the same for SQ ("her spray, 256") | 6 cases: `FUN_005dead0` returns 0 for mode 14 and leaves her in NU (cause not found: her `Sk1mode` is `seq_andarielspray`, a sequence skill, and `5dead0` refuses a mode byte of 0x10 or more; the byte the think passes for a sequence was not read) | **U**: the spray's real rate and length come from the sequence record (+0x3c, +0x34) per boss-fidelity-static Q3, which decomp57 did not run |
| item 2: "melee never cuts a running bolt poison" | not an entry question (a V read rule plus decomp56's values) | unchanged, I |
| Q3 "walk is 75 percent" | the WL case that entered gave 192 at vel 75 (equal) | holds for the one case |

Proposed banner for decomp57: "re-audited by decomp60: the rate of NU, GH, A1 and SC is V run from the real entry; WL and the SQ spray were not (SQ is a sequence skill: U)".

## 3. Method (Summoner)

`tools/emu/d60_sum_game.py OUT` (run with `tools/emu/d60_run.sh d60_sum_game.py OUT`, 11 s): for each difficulty a fresh game; `FUN_00555230` spawns class 250; `FUN_005dead0(ecx = game, edx = unit, SC, skill, 0, x + 5, y + 5)` exactly as the think calls it (the three arguments after the skill are the target and its coordinates; no target unit given); then for 39 frames `[game + 0xa8] += 1` and `FUN_005414d0(game)` (the event runner: its callers are the two loops at `541517` / `541526`). A code hook at `FUN_0059fa30` records each call's parameter block and its return value; the missile's stats are read with `FUN_00625480` right after the frame that made it. Nothing is written to the unit. `d60_sum_cadence.py` repeats the 9 runs for 80 frames and records the mode changes. `d60_sum_d2d.cpp` (built by `d60_build.sh` against the act1refresh build's libraries) runs d2d's real loader, `rules::monster_skill_level` and `andariel_missile` for the same nine cases. Compare in [decomp60-sum-compare.txt](data/decomp60-sum-compare.txt) (game 256ths over 256 against d2d points).

Dead end: a first run read the missile's stats after all 40 frames and got zeros; the missile unit is freed on its own events by then. The stats must be read after the frame that made it. Another: reading stats from inside the code hook (a nested `emu_start`) crashes; the hook only records, the read happens after the frame call.

## 4. Deviations D1.. (d2d upstream main against game.exe)

| id | rule, game.exe | rule, d2d | tag | differential |
|---|---|---|---|---|
| D1 | missile element pair kept in 256ths (the missile's stats 0x30 / 0x31, 0x36 / 0x37 are 256ths; five of the 18 bounds are x.5) | `MissileDamage` min / max in whole points (truncated), `row_damage` | V run (record values), I (the effect: about 0.5 points a hit) | yes, built (this doc): compare file; the hit-side roll (256ths rolled then shifted against points rolled) needs the player-defender hit path run natively, not built |
| D2 | the unit's skill level is the unit's own (set at spawn) | `monster_skill_level(Sk?lvl, difficulty)` | equal (V run, 9 of 9) | not a deviation |
| D3 | the cast: SC at +0, missile on +8, back to NU on +12 | `set_mode` by the AnimData frames at the unit rate, strike on `frame_tick` (as Andariel, boss-fidelity-static Q7) | game V run; d2d V read, not run for his row | no differential yet: a d2d probe of `monster_update` for the Summoner's SC would do (oracle: the 8 / 12 above) |
| D4 | whether `FUN_005dead0` starts a sequence skill (the spray) | not asked | U | see 2.3: needs the sequence entry |

## 5. Bot findings B1.. (described, not changed)

- B1. `internal/boss/act2.go:77-78` (comment) "has few hit points in Normal (V: 129..172)": 129 / 172 are MonStats `minHP` / `maxHP`, not game.exe's life. A bare spawn is 82 life at Normal (V run, Q7); the act2 fidelity doc has 328 to 440 (I, 4 x 82). The comment's "V" is wrong; which number the fight sees needs the boss-init step (U).
- B2. `internal/boss/act2.go:83` hazards for the Summoner: `NoPotionLowLife(30)` and `RaisedAdds(6, 12, 10*time.Second)`. He raises nothing and has no minions (MonStats minion none, D; decomp54/55). The hazard can only fire on the Arcane Sanctuary crowd. What is missing is any model of what he casts: per Normal hit before resists Glacial Spike cold 51 to 61.5, Fire Ball fire 32 to 44, Frost Nova cold 10 to 14 plus a 300-frame chill from each of 64 missiles; Hell 130 to 144 / 97.5 to 116.5 / 28 to 35.5 (Q5, V run). A hero's own resist and how often he casts (his think's `roll < aip` chances, columns in Q1, D; the branch each aip drives was not decoded here) are what the survival gate needs (I).
- B3. `internal/boss/act2.go:71` `MinLevel: {24, 50, 70}` for the Summoner is hero levels (catalog). His own level is 18 / 55 / 80 (V run): at Nightmare and Hell the floor is below his level. Not an error by itself (a hero floor), only worth a cell in the gate table (I).
- B4. His resists: 50 / 50 / 50 fire, lightning, cold at Normal and Nightmare, 75 at Hell (V run, bare spawn). A Sorceress build that casts into them (fire, cold or lightning) deals 50 / 25 percent of its listed damage to him; bare spawn only, boss modifiers not applied (U). The plan's damage numbers should carry it; no code reads it for him today (grep `internal/boss`, `internal/combat`: none, I).

## 6. PR candidate

None. D1 is a proven (compare file) but tiny difference; no fix was built and no before / after pair run. A fix would change the missile damage type from points to 256ths across `MissileDamage`, a wide change for under 1 percent per hit. Not proposed.

Proposed text for decomp57 banner: see 2.3.

## 7. Drill recipe for the fork verbs (NOT run; lab binary `d2d.lab-debug-skills`, docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md)

One hidden slot, a throwaway Sorceress (or Paladin) with a large life pool, resist stats set with `debug stat` / `debug states`:
- U1 (D1 on a real hero): `debug goto` the Arcane Sanctuary level, `debug spawn summoner` (class 250), stand in line at range, `step` and `dump stats` on the frame a Fire Ball lands: expected life lost 32 to 44 (Normal) before the hero's fire resist; read over 30 hits and compare the mean to 38 (game, exact) against d2d's integer rolls (expected mean 38 as well: the .5 matters only at Nightmare and Hell, where 51.5 to 66.5 and 97.5 to 116.5 are the game's).
- U2 (Frost Nova ring): `debug spawn summoner`, step until it casts Frost Nova (a roll of the think, U how often); expected 64 missiles, one hit of 10 to 14 cold plus the chill state on a hero in the ring; the monsters / missile listing counts them.
- U3 (D3 cadence): `monsters` per `step 1`: the Summoner's mode SC for 12 ticks, missile on the 8th (V run).
- U4 (D4): spawn Andariel, force her spray (a hero out of melee) and read the mode ticks: the spray's real length, the open item of decomp57.

## 8. Matrix cell updates (proposed text, not applied)

- act2-monster-fidelity-d-bosses D5 (Summoner carried skills): "V run decomp60: level (Sk lvl + 0 / 3 / 7) and the cold / fire pair equal d2d in 9 of 9 cases, floor-equal, 4 of 9 exact; d2d truncates the .5 of the 256ths. Ranking item 5 closed."
- sorc-skill-matrix / the Summoner encounter row: "casts per hit before resist: Normal Glacial Spike 51 to 61.5 cold, Fire Ball 32 to 44, Frost Nova 10 to 14 (64 missiles, chill 300 frames); Nightmare 78 to 90 / 51.5 to 66.5 / 16 to 21.5 (375); Hell 130 to 144 / 97.5 to 116.5 / 28 to 35.5 (475). His resists 50 / 50 / 75 (bare spawn)."
- decomp56 rows: "V re-run from the real mode entry (decomp60): 996 of 996 same". decomp57 rows: NU, GH, A1, SC re-run (33 of 33); WL and SQ U.
- Process: add to the PR proof standard (decomp58c) the line "an oracle that is a rate or stat function hooks no input that the real caller computes; run it on a real unit through the caller".

## 9. Reproduce

`tools/emu/d60_run.sh d60_sum_game.py OUT`, `d60_sum_cadence.py OUT`, `d60_sum_life.py OUT`, `d60_el_chain.py direct|chain $MMTAB OUT` then `d60_el_chain.py cmp A B`, `d60_el_twice.py OUT`, `d60_rate_chain.py CASES OUT` (CASES = a sample of [decomp57-andy-modes-game.txt](data/decomp57-andy-modes-game.txt), every 13th line), `tools/emu/d60_build.sh` then `d60_sum_d2d`. All local, under 15 s each; the emulator image is the one in `~/d2d-lab/emu`.

## 10. Dead ends and open

- `FUN_005dead0` does not enter WL or SQ in my harness (2.3); the SQ spray's real rate needs the sequence entry.
- The target of the cast is a coordinate, no target unit: the Summoner's `5ddc30` target pick and the hit on a real hero were not run.
- Hit side (the missile hitting a hero, resist, chill, the 256ths roll) not compared (U).
- Vampire Firewall (Sk4) and Weaken (Sk5) not run (the fire wall's maker path is the Countess's, decomp46).
- Fork head and the shipped line were not run (U).

Missing glossary term: "real entry" (the caller the game uses to reach a function, as opposed to calling the function alone).
