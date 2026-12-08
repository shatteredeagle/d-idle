# Act 1 decomp refresh on upstream main (card act1refresh, 2026-12-07)

> status: research, current. Re-runs the Act 1 differentials behind `act1-monster-fidelity-2026-12-04.md` (section 14) on upstream main and updates the verdicts. Docs and emulator runs on the worker host only: no game, no d2d slot, no Go change, nothing pushed or posted. The dated audit docs are not edited; the held issue draft gets a status note only.
> Tags: **V run** game.exe's own code under the emulator against d2d's code (counts below); **V read** read in a file at a commit; **S** an earlier trace of ours; **I** inferred; **U** unverified.

## 1. Answer in six lines

1. Upstream main `32caac449b3859165a08376808f8c5c04b3ca7de` (2026-12-07), fresh shallow clone, built Release (flags in section 2). 3,000 fresh cases per AI, seeds 20261207 (the fresh one), 20261204 and 20261206 (the old seeds, for a like-for-like count).
2. Fetish: 0 of 3,000 on all three seeds (was 14 and 16). It is **fixed upstream, and the cause was the replay harness, not d2d**: until upstream `70a2d11` (2026-12-06) the Act 1 replay left the target's life at 100 where game.exe's FUN_00621f20 answers the scene's life, so the Fetish "backed off where game.exe walked in" (the commit's own words). Control (V run): the same corpora with that one line removed give 14 (seed 20261204) and 16 (seed 20261206) again, exactly the old counts. The Fetish row of our audit was a harness artifact, not a d2d deviation (D, section 3).
3. Arach 0, Foul Crow Nest 0, Skeleton Mage 0, Vampire 0 of 3,000 on all three seeds.
4. Monster mode rate: 100,000 cases, 0 differ. Get-hit length: 110,836 cases, 0 differ (seed 20261207).
5. No row "still differs", none "newly differs". Every row is MATCH on upstream main (Act 1 think replay).
6. Not re-done: the rows that never were think-replay rows (Section 5).

## 2. Method and build (V run)

- Upstream: `git clone --depth 1` of the public upstream repository into `~/.cache/act1refresh/up` (outside this repo), head `32caac449b3859165a08376808f8c5c04b3ca7de`, committed 2026-12-07 03:48 EST ("emu: use named struct views in act2_search oracle"). Deepened to 400 commits only to read the log.
- d2d build flags: `cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF` plus `-DFETCHCONTENT_SOURCE_DIR_{CLI11,SENTRY_NATIVE,STORMLIB}` pointing at an existing offline copy of the three dependencies and `-DD2D_FFMPEG_SOURCE_DIR` at an existing ffmpeg source tree (no network fetch); GCC 16.2.1, `-O3 -DNDEBUG -std=c++23`. Targets built: `test_monster_ai`, `test_mode_rates`, `test_combat`, `mpq-cat`. The recipe is the lab's `build-up1113.sh` shape (docs/d2d-fork.md "Rebuild").
- Oracle: upstream's own `tools/emu/mon_ais_act1.py` (25 Act 1 AIs plus SkeletonMage, Vampire, CorruptArcher, Bighead, 3,000 each) and `mon_ais_pace.py` (the seven AIs whose labels it normalises: Fallen, FallenShaman, GargoyleTrap, FoulCrowNest, BloodRaven, Wraith, SkeletonBow; `MAI2_CMD=none1`), from the fresh clone, run against the lab's game.exe copy. They drive game.exe's own think functions under the emulator and dump each case with the answer.
- Replay: upstream's own `tests/monsters/test_monster_ai.cpp` (`rules::mon_think` and friends), patched only to count instead of abort: `tools/emu/ar1_patch.py` (assert off; an extra back-off ask prints and answers no; the effect loops stop at the shorter list; a Fallen Shaman's rally is pushed like the Fallen's; the other ten corpora emptied by `tools/emu/ar1_replay.sh`). Counting: `tools/emu/mf1_count.py` (the earlier card's script, unchanged). The harness edits are the same as in the 2026-12-04 run; upstream's test now already prints each mismatch, which made the patch smaller.
- Cadence: upstream `mode_rates.py` and `hit_len.py` (gen, game, d2d, compare), d2d side `test_mode_rates --mode-rates` and `test_combat --get-hit-length` from the same build.

## 3. Per-row verdicts (Act 1 think replay, mismatching cases of 3,000)

| Row (family) | before (fork head `c8e3eeeab`, seed 20261204 / 20261206) | upstream main, seed 20261207 (fresh) | 20261204 | 20261206 | verdict |
|---|---|---|---|---|---|
| Fetish (F16, FUN_005f53e0) | 14 / 16 | **0** | 0 | 0 | fixed upstream: harness feed, test change `70a2d11`; control reproduces 14 / 16 |
| Arach (F17, FUN_005f4510) | 923 (pace corpus; 101 after our branch) | **0** | 0 | 0 | fixed upstream (Spider Lay at no unit `cc46d2c`, the walk `43a9c27`; the oracle's flags-0 back-offs `967600d`) |
| Foul Crow Nest (F6) | 1,018 (pace corpus) | **0** (act1 corpus), **0** (pace corpus) | 0 / 0 | 0 / 0 | fixed upstream (a nest done laying is gone `ff94232`) |
| Skeleton Mage (FUN_005f96c0) | not run | **0** | 0 | 0 | MATCH (new V run) |
| Vampire (FUN_005f4a70) | not run | **0** | 0 | 0 | MATCH (new V run) |
| Corrupt Archer, Bighead | not run | 0 | 0 | 0 | MATCH (new V run, bonus rows) |
| Zombie, Brute, Blood Hawk, Corrupt Rogue, Corrupt Lancer, Skeleton, Goatman, Quill Rat, Griswold, Smith, Gargoyle Trap, Andariel (think replay only) | 0 (Andariel 1,112 = a harness label) | 0 each | 0 | 0 | MATCH, unchanged (Andariel now 0 too) |
| Fallen, Fallen Shaman, Blood Raven, Wraith, Skeleton Archer (pace corpus) | 0 | 0 each | 0 | 0 | MATCH, unchanged |
| the same five, act1 file | label artifacts (not comparable) | 2,319 / 144 / 2,621 / 477 / 1,482 | similar | similar | not comparable by design (the pace corpus normalises them; same as 2026-12-04) |
| Dark Wanderer | 3,000 (quest lookup is outside `mon_think`) | 3,000 | 3,000 | 3,000 | not comparable by design |

Attribution of the Arach row (V run, one swap): the 2026-12-04 oracle (`tools/emu` of the fork head) with upstream main's d2d, seed 20261204, gives Arach **824** and every other row 0 as above; upstream main's oracle gives 0. So the Arach residual of our old branch (101, "unexplained") and most of the count came from the oracle's treatment of the flags-0 back-offs, fixed in `967600d` (2026-12-05), plus d2d's own Spider Lay fix `cc46d2c`. (I: the split between oracle and d2d is not separated further; the swap shows only that d2d now agrees with the better oracle.).
The Fetish control (V run): with `AR1_OLD_TARGET_LIFE=1` the patch removes `input.target_life_pct = input.life_pct;` from the Act 1 path (the pre-`70a2d11` test): Fetish 14 of 3,000 (seed 20261204) and 16 of 3,000 (seed 20261206), `ask` mismatches only, exactly the audit's numbers. The d2d `fetish()` source is byte-equal between the fork head and upstream main (diff of the function, V read).

Cadence (V run, seed 20261207): `mode_rates.py` 100,000 cases 0 differ; `hit_len.py` 110,836 cases 0 differ.

## 4. Updated conclusions of the Act 1 audit

- The audit's three DEVIATES rows (F6 Foul Crow Nest, F16 Fetish, F17 Arach) are all closed on upstream main. Totals for the think replay: the 23-family list is 18 MATCH (15 before plus these three) and 5 UNTESTED as before (F2 raise outcome, F15, F18, F20, F21: not in the think replay; unchanged). Plus Skeleton Mage and Vampire MATCH.
- Fetish is retracted as a d2d deviation: our audit measured a replay feed difference (the target's life), not a d2d rule. The fork's `didle/navtruth-20261204` head still carries the pre-`70a2d11` test, so a re-run there shows 14 again (S, control above).
- The matrix text proposed on 2026-12-04 changes: ledger rows Fetish, Arach, FoulCrowNest -> TESTED-0-DIFF on upstream main (3 seeds); MA08 "Act 1 AI types: deviations: none on upstream main"; MA09 / MA12 mode rate 100,000 and get-hit 110,836 cases 0 differ on upstream main. (Proposed text; I did not edit the ledger.)

## 5. Not re-done (no new information expected, or not a think-replay row)

Missile flight (L6), pack integration (L12), path and crowd (L9), unique runtime effects, and the Act 1 live comparison (`fiddyn`) were not part of the deviation rows and not re-run. The other decomp session's shared list (a Claude Docs page) could not be read: the read tool returned only the page's metadata, not its text, so nothing was skipped on its account (U; if that session redid a row, its counts should be compared with the table above).

## 6. Bot findings and PR candidates

No bot finding. No PR candidate: nothing differs on upstream main, so there is nothing to fix (the old local branch `didle/monfid1-arach` is superseded by upstream `cc46d2c` and can be retired). Glossary: no missing term.

## 7. Files and how to repeat

`tools/emu/ar1_patch.py`, `tools/emu/ar1_replay.sh` (header says the arguments), `tools/emu/mf1_count.py`. Generation: `mon_ais_act1.py <ai list> 3000 <seed> --dump <dir>/act1/mon_ais_act1_cases.inc` and `MAI2_CMD=none1 mon_ais_pace.py all 3000 <seed> --dump <dir>/pace` from the upstream clone's `tools/emu` with `PYTHONPATH` set to it and the emulator's own `tools/emu`; then `ar1_replay.sh UP BUILD DIR DIR` and `mf1_count.py` run in `DIR`. Results and corpora live under `~/.cache/act1refresh` on the worker host (not in the repo).
