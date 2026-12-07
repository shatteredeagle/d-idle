# Act 3, 4 and 5 decomp refresh on upstream main (card act345refresh, 2026-12-07)

> status: research, current. Re-runs the Act 3, 4 and 5 differentials behind `act3-monster-fidelity-2026-12-06.md`, `act4-monster-fidelity-2026-12-06.md` and `act5-monster-fidelity-2026-12-06.md` on upstream main and updates the verdicts. Same method as `act1-refresh-upstream-main-2026-12-07.md`. Docs and emulator runs on the worker host only: no game, no d2d slot, no Go change, nothing pushed or posted. The three dated audit docs are not edited (their charts under `docs/research/data/` are, where a verdict moved).
> Tags: **V run** game.exe's own code under the emulator against d2d's code (counts below); **V read** read in a file at a commit; **S** an earlier trace of ours; **I** inferred; **U** unverified.

## 1. Answer

1. Upstream main `32caac449b3859165a08376808f8c5c04b3ca7de` (2026-12-07), the same shallow clone and Release build as the Act 1 refresh (flags in its section 2), plus the targets `test_boss_level`, `test_monster_missile`, `test_monster_drain`, `test_mosquito_bite`. Fresh seed 20261207, 3,000 cases per AI for 83 AI scenes (about 255,000 cases; the Bat Demon, Fetish Shaman, Frog Demon and Sand Maggot count their own and "other" thinks, 6,000; Baal Crab and Mephisto write fewer, see section 4), and a second full replay at seed 20261206.
2. **No row newly differs.** Every Act 3, 4 and 5 think row that differed before is now 0, or is a known generator or label artifact (section 3).
3. **Fixed upstream (V run):** Arach 832 to 0, Fetish 13 to 0 (a replay-feed artifact, as in Act 1), Diablo 72 to 0, Imp Ride 1 to 0, Will-o-Wisp 0 on reachable scenes.
4. **Still differs, all as generator artifacts (I):** Putrid Defiler 3 of 3,000 (was 8), Generic Spawner 3 (was 7), Catapult Spotter 5 (was 4), Will-o-Wisp 57 on unrestricted scenes (was 52; reachable 0), Ancient 499 with the generator's independent scene (was 468; 31 of 3,000 with the spots tied, all in a cast point, was 38), Wraith 499 in the act-1 style file (was 516; a label, the pace corpus is 0 of 3,000).
5. **The El side-part deviations (D2 Mosquito skill, D3 mana, stamina and stun) are ported upstream** (`4a0de480`, `9baf321c`, 2026-12-06, each with a game.exe oracle). Fresh oracle runs: `monster_drain.py` 4,000 cases 0 differ, `mosquito_bite.py` 2,000 cases 0 differ (V run).
6. Cadence on upstream main (V run): mode rate Act 3 100,000 cases 0 differ (68 rows), Act 4 65,423 cases 0 differ (32 rows), Act 5 100,000 cases 0 differ (194 rows); boss level 136,624 cases, 1 differs (the known Act 1 champion sub-point case, as before); get-hit length 110,836 cases 0 differ.
7. **Chart tallies (families):** Act 3 MATCH 8, DEVIATES 0, UNTESTED 26 (was 8, 5, 21); Act 4 MATCH 4, DEVIATES 0, UNTESTED 16 (was 4, 1, 15); Act 5 MATCH 5, DEVIATES 0, UNTESTED 16 (no change: it had no DEVIATES row). Five Act 3 rows and one Act 4 row moved off DEVIATES; none became MATCH, because each keeps open layers (the verdict rule of the charts: MATCH only when nothing is open). The combined Act 1, 2, 4 chart: MATCH 39, DEVIATES 6, UNTESTED 60 (was 39, 7, 59); its three Act 1 DEVIATES rows (Fetish, Arach, Foul Crow Nest) are still marked DEVIATES there because the Act 1 refresh card does not edit charts.

## 2. Method (V run)

- Cases: upstream's own `tools/emu/mon_ais_act1.py` (it runs any AI of `mon_ais.py` and its own list) with the union of the Act 3, 4 and 5 AI lists of `mf3_gen.sh`, `a4_gen.py` and `mf5_gen.sh`, run against the lab's game.exe copy, two halves, one dump. The case numbers index the names file the generator writes, so all three acts replay in one run.
- Replay: upstream's own `tests/monsters/test_monster_ai.cpp` with the Act 1 refresh's harness edits (`tools/emu/ar1_patch.py`: count instead of abort), compiled and linked against the build's shared rules library by `tools/emu/ar345_replay.sh UP BUILD CASES WORK`; count with `tools/emu/mf3_count.py WORK` (unique case lines per AI). The Act 5 scene fields are read by upstream's loader from the case line (the names file carries the per-AI scene flags).
- Ancient control: `TIE=1 ar345_replay.sh` puts the Ancient's target spot `dist` east of it (the `mf5_replay.sh tie` edit).
- Will-o-Wisp reachable scenes: `a4_gen.py` with `A4_WISP_REACHABLE=1` (dance states the think can write), replayed the same way.
- Wraith: the act-1 style file labels it differently (the `keep` y label); the pace corpus is the comparable one. It was re-run today at the same head and seed by the Act 1 refresh (0 of 3,000, V run, that card), not repeated here.
- Cadence and stats: upstream `mode_rates.py` (gen 1,500,000, filter the Act's rows: Act 3 `act3_rows.txt` of the Act 3 card, Act 4 the 32 rows of `a4_rates.sh`, Act 5 the 194 rows of `mf5_oracles.sh`), `boss_level.py`, `hit_len.py`, d2d sides `test_mode_rates`, `test_boss_level`, `test_combat --get-hit-length`.
- Baal and Act 5 oracles: `tools/emu/mf5_up.sh` (with its `room_spot` edit) and the copy without it, `tools/emu/ar345_up_noroom.sh`.
- Side parts: upstream's `monster_drain.py 4000 20261207` and `mosquito_bite.py 2000 20261207` write fresh `.inc` files, swapped into the scratch clone (restored after), rebuilt and replayed by upstream's `test_monster_drain` and `test_mosquito_bite`.
- Work dir `~/.cache/act345refresh` on the worker host (not in the repo).

## 3. Per-row verdicts

### Act 3 (audit: fork head `c8e3eeeab`, seed 20261206 / 20261207)

| Row | before | upstream main, seed 20261207 | verdict |
|---|---|---|---|
| Arach (F12) | 832 | **0** | fixed upstream (`cc46d2c`, `43a9c27`, oracle `967600d`), as in the Act 1 refresh |
| Fetish (F1) | 13 | **0** | replay-feed artifact, fixed in the test (`70a2d11`); not a d2d deviation |
| Will-o-Wisp (F19) | 52 (unreachable input) | 57 unrestricted, **0 of 3,000** on reachable scenes | still differs only at the input the dance never sets (I); reachable MATCH |
| Wraith (F30) | 516 (label) | 499 act-file label; pace corpus 0 (Act 1 refresh) | label artifact, MATCH |
| the other Act 3 AIs (Swarm to Vampire, Mosquito, Thorn Hulk, Zealot, Priest, Frog Demon, Shaman, Blowgun, Mephisto, High Priest, Hydra, tentacles, traps, Skeleton, Corrupt Rogue and Archer, Zombie, Blood Hawk, Brute, Baboon, Sand Raider and Leaper, Claw Viper, Scarab, Mummy, Greater Mummy, Pin Head, Bat Demon, Sand Maggot, Vulture) | 0 | **0** | MATCH, unchanged |
| D2 Mosquito skill (do 107) | d2d had no do-function 107 (V read) | ported upstream (`4a0de480`); `mosquito_bite.py` 2,000 fresh cases **0 differ** (V run) | fixed upstream |
| D3 El mana, stamina, stun parts | typed -2, no effect (V read) | land on the player (`9baf321c`); `monster_drain.py` 4,000 fresh cases **0 differ** for life, mana, stamina drains (V run); the stun length U (not in the oracle) | fixed upstream |
| D1 FetishAura | not a deviation | unchanged (the fetishfix card) | not a deviation |

Fixed upstream for D3: the drain record and the heal are V run; that the MonStats El columns feed the rows (the per-row roll unit, MA18, MA19) is V read of the commit only, so the rows stay UNTESTED.

### Act 4 (audit: fork head `c8e3eeeab`)

| Row | before | upstream main | verdict |
|---|---|---|---|
| Diablo think (A4B2) | 72 of 3,000 | **0 of 3,000** | fixed upstream (`39b189c6`, 2026-12-06: solo Bone Prison difficulty gate, null-target unit, portal-prison args); the signature of covmonai2 D4 / D5 |
| Will-o-Wisp (A4F9) | 47 unrestricted, 0 reachable | 57 unrestricted, 0 reachable | unchanged (artifact) |
| the other Act 4 AIs (Sand Leaper, Vile Mother, Vile Dog, Finger Mage, Regurgitator, three Knights, Megademon, Izual, Smith, Minion, maggots, Trapped Soul, Hell Meteor, Bat Demon, Pin Head, Bighead) | 0 | **0** | MATCH, unchanged |
| mode rate, 32 Act 4 rows | 0 differ (34,587 cases) | 65,423 cases **0 differ** | MATCH |

### Act 5 (audit: fork head `4a766efab`)

| Row | before | upstream main | verdict |
|---|---|---|---|
| Ancient, independent scene | 468 | 499 | generator artifact (the scene draws spot and distance independently, D1 of the audit), same |
| Ancient, spots tied (`TIE=1`) | 38 (cast point only) | **31 of 3,000**, every one in the Skill1 cast point | artifact, unchanged |
| Putrid Defiler | 8 | 3 | still differs (generator scene, I; upstream `ce498c64` touched its search on 2026-12-07, count changed with the seed) |
| Generic Spawner | 7 | 3 | still differs (I, same cause as the audit's D3) |
| Catapult Spotter | 4 | 5 | still differs (I) |
| Imp Ride | 1 | **0** | no longer differs at this seed (U whether fixed or the seed) |
| the other Act 5 AIs (Baal, crabs, tentacles, minions, Nihlathak, Imp, Overseer, Succubus, Blood Lord, Frozen Horror, Death Mauler, Reanimated Horde, Siege Beast, Minion lines, Uber four, Bighead, Claw Viper Ex ...) | 0 | **0** | MATCH, unchanged |
| Baal oracles as shipped | 4 of 5 failed (no `room_spot`) | melee, blocked, clear, hand predicate, dispatch FAIL without the input (case 10, 51, 49, 129, 51); clone count, portal, score probes pass; **all 8 pass with the input** | the oracle scripts still predate the input (harness drift, not a d2d deviation); unchanged |
| Korlic, Madawc, imp teleport, imp ride init, catapult, spawner, minion detach, remove, retreat | 0 | **0** (1,024, 1,152, 1,088, 1,024, 5, 9, paths) | MATCH |
| mode rate 194 rows | 0 | 100,000 cases **0 differ** | MATCH |
| boss level | 1 (Act 1 champion) | 136,624 cases, **1** (the same case kind) | unchanged |

The small residual rows (Putrid Defiler, Generic Spawner, Catapult Spotter) were attributed to the generator's scene leaving a skill slot unset (audit D3, I). I did not re-isolate them: the three counts are 11 of 9,000 against 19 of 12,000 in the audit, the same order. A PR candidate would need the scene fix first; there is none.

## 4. Seed check

The same 83 AIs at the older seed 20261206 (V run, a full second replay): Arach 0, Fetish 0, Imp Ride 0 and every other row as in section 3 except these: Ancient 544 (artifact), Wraith 485 (label), Will-o-Wisp 52 (unrestricted), Putrid Defiler 4, Generic Spawner 3, Catapult Spotter 3, and single cases in Baal Minion (1 of 3,000), Imp (1 of 3,000), Baal Crab (1 of 643) and Diablo (2 of 937). The Baal Minion and Imp cases differ in the cast spot (a spot the scene leaves unset, the same kind as D3 of the Act 5 audit, I); none of the four recurs at the fresh seed.

The Diablo and Baal Crab cases show a limit of upstream's dump: `mon_ais.py` keeps a case only for the first 40 outcome shapes of an AI (plus shapes already seen), so Diablo, Baal Crab and Mephisto write fewer than 3,000 lines (the Act 5 audit patched this, `mf5_gen.sh`). Re-generated with all cases kept (`~/.cache/act345refresh/keepall.sh`, same patch): Diablo 3,000 cases 0 differ on both seeds (20261207 and 20261206), Baal Crab 788 and 714 lines 0 differ, Mephisto 1,356 and 1,305 lines 0 differ. So the "Diablo 2 of 937" was not a regression: the fuller corpus has none. (Baal Crab and Mephisto still write fewer lines than cases run; I did not trace why: U, no difference in what they write.)

## 5. Updated conclusions and proposed matrix text

- The Act 3 deviation list changes: D1 (FetishAura) stays withdrawn; D2 (Mosquito do 107) and D3 (El mana, stamina, stun) are fixed upstream; the think rows Arach and Fetish are closed. Bot findings B3 (gates and kill rates optimistic by D3) lose their d2d cause: a d2d run on upstream main drains the player's mana and stamina as game.exe does (V run on the drain record, U on a live fight).
- The Act 4 audit's single deviation (Diablo's think, D1) is closed on upstream main.
- Act 5 has no deviation row in the verdict tables; its think residuals are artifacts (I) as before.
- Proposed matrix text: ledger rows Act 3 Arach, Fetish, Mosquito skill, El side parts; Act 4 Diablo think -> fixed on upstream main (32caac4); MA09 / MA12 mode rate Acts 3, 4, 5: 100,000, 65,423, 100,000 cases 0 differ. (Proposed text; I did not edit the ledger or the human dashboard.)
- The fork head `didle/navtruth-20261204` still carries the old behaviour: a re-run there reproduces the old counts (S, the audits).

## 6. Bot findings and PR candidates

No new bot finding. No PR candidate: nothing differs on upstream main that a differential proves. The residual rows are generator artifacts. Glossary: no missing term.

## 7. Not re-done

Population and stats at unit level (`mf3_pop.sh`, `mf5_pop.sh`, `a4_stats.sh`: they use an older d2d test build and the stat rows have not changed; boss level and mode rate were re-run), the monster missile record oracle (`mf5_mm.sh`, `mm_diff.py`), missile flight and pack integration, the live comparisons. Skill outcomes not covered by an oracle stay UNTESTED.

## 8. Files and how to repeat

`tools/emu/ar345_replay.sh`, `tools/emu/ar345_up_noroom.sh`, `tools/emu/mf3_count.py`, `tools/emu/ar1_patch.py`, `tools/emu/a4_gen.py`. Generation: `mon_ais_act1.py <ai list> 3000 20261207 --dump DIR/mon_ais_act1_cases.inc` (the list is `A3`, `A4`, `A5` of `~/.cache/act345refresh/gen.sh`, i.e. the lists of `mf3_gen.sh`, `a4_gen.py` and `mf5_gen.sh` joined), then `ar345_replay.sh UP BUILD DIR WORK` and `python3 -I tools/emu/mf3_count.py WORK`. Charts: `python3 -I tools/research/act3_chart_gen.py`, `python3 -I tools/research/check_act3_chart.py`, `python3 -I tools/emu/a4_chart.py`, `python3 -I tools/research/build_fidelity_chart.py`, `python3 -I tools/research/check_fidelity_chart.py`, `python3 -I tools/research/check_act5_chart.py`.
