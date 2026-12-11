# decomp61d: second independent verification of the Fire Hit per-swing to-hit fix (2026-12-10)

> status: current, 2026-12-10 (card decomp61d, Opus verifier, read-mostly: no game, no Go change, no fork change, nothing pushed or posted). Verifies decomp61c (branch `agent/decomp61c`, doc `docs/research/decomp61c-fire-hit-fix-2026-12-10.md`, draft `docs/upstream/drafts/sandraider-fire-hit.md`, both pending merge and cited by name) and the fork branch `didle/sandraider-firehit` `7a6560d34` (on the private remote, same hash). Builds on decomp61b (`docs/research/decomp61b-fire-hit-verify-2026-12-10.md`).

Tags: **V run** game.exe's own code under upstream's emulator, or a d2d build run here; **V read** disassembly or source read; **I** inferred; **U** unverified.

## 0. Verdict: VERIFIED WITH CHANGES

The rule and the d2d change are right. Everything decomp61c claims reproduced with my own reader (different hook points, the think's preceding call made, the hit history forced one step earlier, blocks natural instead of hooked) and with a world tick of real Sand Raiders through d2d's own think, `ThinkCtx::use` and `monster_update`. Rebases cleanly on upstream main; upstream has not touched the rule.

Changes needed before it is offered as a PR (none touches the rule):

1. **High (PR CI would fail): clang-tidy rejects the new test.** `tests/game/test_s1_strike.cpp:50`, `const int bonus = 20 + 3 * 10, a1 = 50 + bonus, s1 = 90 + bonus;`: `readability-identifier-length` with warnings as errors (`a1`, `s1` under 3 characters). The upstream `tidy` job runs on pull requests only, so the fork's push CI never saw it (V run, section 4). Rename (`a1_rating`, `s1_rating`).
2. **Low: a wrong function name in a new comment.** `ai.cpp` after `monster_blow`: "(FUN_005caf08)" is an address inside `FUN_005cae40`, not a function: write "FUN_005cae40, 0x5caf08".
3. **Low: two old comments still describe the old rule.** The block above the call site ("at the skill's to-hit (s1_strike)", around `ai.cpp` 3243) and the one above `s1_strike`'s definition ("the swing's S1 damage, to-hit and S1 elements as A1's", around 4197) say the S1 rating; the declaration's comment in `ai.hpp` was updated, these were not.
4. **PR text**: drop the open item "whether every non-zero result of `FUN_0057dfb0` has a d2d path with `hit = false`": it does (section 3, V read); replace "the flag's plumbing is not covered" by what section 5 shows, or add a world-tick test (medium, optional; section 5 says how).

## 1. game.exe side, read (V read, upstream `tools/emu/disasm.py`)

- `FUN_005cae40` (Fire Hit start): `0x5caec4` `FUN_006449f0` bonus, `0x5caed3` `FUN_0057ec10(game, unit, target, bonus, 0)`, `0x5caed8` `test al, 1`, `0x5caede` miss skips to the builder, `0x5caf08` `FUN_005a4f50(unit, 8)` on a hit only, `0x5caf1c` `FUN_0057dbf0` queues the record. Matches decomp61b/61c.
- `FUN_005caf30` (Fire Hit do): `FUN_0057d4f0` / `FUN_0057c9f0` apply, then `FUN_0056f640` (the start again for the next row).
- `FUN_0057ec10`: two early returns with bit 0 clear before any roll (relation `FUN_00554200`; `FUN_00622c40` at `0x57eca6`, a reach test); sure hit (`[ebp-4] = 1`) only for a player target in mode 3 (running); `FUN_0057d9b0` at `0x57eccd` (the to-hit roll), `or ebx, 1` on a pass; `FUN_0057dfb0` at `0x57ece8`; any non-zero result clears bit 0 (`0x57ed16`), its flag 1 (block) is also mapped to 0x10 and cleared again at `0x57ed21`.
- `FUN_0057dfb0`: block chance `FUN_00622720(target, expansion)`, a third of it for a player in some modes, roll on the target's seed, `0x57e080` returns 1 on a block; otherwise `FUN_0057dd60` (player-only dodge / avoid / evade / weapon block results, e.g. 0x10 at `0x57dde3`).
- `FUN_00622720` for a monster target: stat 0x14 when the class row's flag byte `+0xf` allows (or `FUN_006225f0`), at most 75 (`0x62280e`).
- The think that casts Fire Hit, SandRaider `FUN_005f0700`: before the cast at `0x5f08e3` (`FUN_005dead0(game, unit, Sk1mode, Skill1, target, 0, 0)`) an earlier think turned state 0x5a (aip6 = 1) or 0x5b on (`FUN_00639db0` at `0x5f07cf`); it is still on during the swing. decomp61b/61c called `FUN_005dead0` without it; section 2 shows it does not matter.
- Jab `FUN_005db2d0`: overlay `0x5db358` before its roll: S1's rating, unchanged.

## 2. game.exe side, run with my own reader (V run)

`docs/research/data/d61d_reader.py` (run with `PYTHONPATH=<upstream>/tools/emu`, not copied into it). What is mine and not decomp61b/61c's:

| | decomp61c | decomp61d |
|---|---|---|
| rating read | eax at `0x57dba2` inside `FUN_0057d9b0` | entry of `FUN_0057ec10` (return address `0x5caed8` only), nested call of game.exe's `FUN_00625480(attacker, 0x13, 0)` |
| hit history forced at | bit 0 of `FUN_0057ec10`'s result (`0x5caed8`) | the to-hit roll's result (`0x57ecd2`); block test and bit clears run natively, bit 0 only read |
| think's preceding call | no | `FUN_00639db0(unit, 0x5a/0x5b, 1)` before `FUN_005dead0`; `nostate` mode without it |
| block | `FUN_00622720` hooked to 1000 | no hook: a blocking class (skeleton1) with stat 0x14 = 100 (setup write on a probe unit), the game's own 75 % cap |
| lifetime | one swing each | per-frame stat 0x13 and mode; re-cast mid swing, back-to-back, two units |

Results (data `docs/research/data/decomp61d-*.txt`):

- **pattern** (rows 1 to 10, Normal / Nightmare / Hell, every pattern: 150 swings, 390 applied rolls): 0 violations of "A1 until a roll of the swing hit, then S1"; life losses exactly at frames 6 / 14 / 25 for pattern bits 0 / 1 / 2 (rows 6 to 10), at 6 for rows 1 to 5. Ratings: Sand Raider 1 Normal 213 / 305 (bonus 20), Sand Raider 7 Nightmare 1107 / 1845 (bonus 110).
- **nostate**: identical columns to pattern (diff empty): state 0x5a / 0x5b does not change the rating or the outcome.
- **chain**: a re-cast at frame 10 of a swing whose first roll hit resets stat 0x13 to A1's at that frame and its first roll is A1's (`f10:AR1107`); back to back, the overlay goes at the mode end (mode 14 -> 1 at f33 / f11) and the next swing's first roll is A1's. So "cleared at every mode start" is the game's rule.
- **two**: two Sand Raider 7 swinging in the same frames, one all-hit, one all-miss: 1107, 1845, 1845, 1845 against 1107 x 4: per unit.
- **block** (30 swings, natural block, every to-hit forced to pass): every roll whose `FUN_0057dfb0` returned 1 has bit 0 clear, no life loss, and the next roll stays at A1's unless an unblocked roll came first; every unblocked one sets bit 0, loses life at its event and turns S1 on. decomp61c Q4 confirmed without the hook.

## 3. d2d side, read (V read, fork branch `7a6560d34`)

- The flag is a `Monster` field (`ai/units.hpp:381`): per unit. Not serialized anywhere (no other use of `seq_once` / `seq_done` outside `ai.cpp` and two tests).
- Cleared at both places that start a swing with a skill (`charge_swing` 1260, `ThinkCtx::use` 1364, the same lines that clear `seq_done` / `seq_once`); the only other `monster.skill =` writes are DiabRun, teleport, curses and resets to -1 (none is a Fire Hit start). A get-hit, knockback or death ends the mode without clearing it, but the next Fire Hit can only start through `use`, which clears it; normal A1 / A2 swings never read it (`fire_hit` is false). Same as the game (section 2 chain).
- Read at the strike (`fire_hit && seq`, 3258) and set right after `monster_blow` when `taken.hit` (3292); several events reached in one update are struck in order with the flag updated in between.
- `monster_blow` (`combat.cpp` 1485..1500): miss, block, weapon block, dodge / avoid / evade each return before `taken.hit = true`, so every non-zero `FUN_0057dfb0` result maps to `hit = false`. decomp61c D3 / Q5 closed.
- `swing_stats()` scales `to_hit` and `to_hit_s1` alike (player count, MonUMod 14), so taking `stats.to_hit` as the A1 rating adds no new difference.
- Not covered (I): the strike runs only within melee reach at the event (`dist <= kMeleeReach + 0.3`), the game rolls at the swing's start; a hero who steps away between them can make the flag differ. That is decomp61 D2 (timing), not this change.

## 4. Builds and tests (V run)

Exports with `git archive` into `~/.cache/decomp61d/{line,fix,upfix}` (not the lab build dirs): `line` = `didle/line-20261209` `e882f88bd`, `fix` = `7a6560d34`, `upfix` = the change cherry-picked onto upstream main `c4a656da1` (`git merge-tree --write-tree --merge-base=e882f88bd upstream/main 7a6560d34`: clean, the tree differs from upstream main in exactly the four files). Configured as CI does: `cmake -G Ninja -DCMAKE_BUILD_TYPE=RelWithDebInfo -DD2D_TESTS_DEBUG_INFO=OFF -DD2D_WERROR=OFF -DD2D_SENTRY=OFF`.

| build | test_s1_strike | test_monster_ai | test_think_looks | test_game_missiles |
|---|---|---|---|---|
| line | 0 (old test) | 0 | 0 | 0 |
| fix | 0 | 0 | 0 | 0 |
| fix with `a1_rating = false` (the old rule) | **134** (abort, line 55) | | | |
| fix with A1 on every Fire Hit roll (the one-liner) | **134** | | | |

(`test_think_looks` and `test_game_missiles` exit 77, skip, without `D2_MPQ_DIR` / `D2_PATCH_INSTALLER`; run with them.) On `upfix` (what the PR would be), 16 tests by `ctest -R` with the data env: `test_s1_strike`, `test_monster_ai`, `test_think_looks`, `test_game_missiles`, `test_seq_rate`, `test_sequence_cut`, `test_skill_strike`, `test_elemental_beast_strike`, `test_monster_thinks`, `test_monsters`, `test_combat`, `test_game_rules`, `test_rules`, `test_charge_steps`, `test_leap_landing_wait`, `test_death_maul_timing`: **16 of 16 passed**. The full `ctest` the fork CI runs (2357 build steps) was started and stopped at step 548: the worker host was at load 45 on 16 cores (U for the rest; the change only touches `s1_strike`, its one caller and a new field, and `s1_strike` has no other caller in the tree).

clang-tidy as the PR `tidy` job runs it (`clang-tidy -p build --quiet --extra-arg=-Wno-unknown-warning-option`, the repo's `.clang-tidy`): `tests/game/test_s1_strike.cpp` fails, `readability-identifier-length` on `a1` and `s1` at line 50 (finding 1). `components/game/ai.cpp` (which includes the changed `ai.hpp` and `ai/units.hpp`): clean, rc 0.

## 5. World tick through the real plumbing (V run)

An instrumented copy of the fix tree (`~/.cache/decomp61d/fixi`, patch `docs/research/data/decomp61d-trace-patch.diff`: two `fprintf`s behind `D61D_TRACE`, one in `ThinkCtx::use`, one after `monster_blow`) and `docs/research/data/d61d_world.cpp`: real tables (`load_game_data`), two real Sand Raiders each against its own foe, `monster_update` every 40 ms for 15000 frames, so the SandRaider think itself decides when to cast Fire Hit and when to swing A1 / A2 between. Checked by `d61d_world_chk.py`: per unit, since its last `use`, the rating each Fire Hit strike used equals A1's + bonus until a strike of that swing hit, S1's + bonus after; the flag printed equals that history.

| run (row diff, foe defence / block) | Fire Hit casts | strikes by roll | hits | blocked | violations |
|---|---|---|---|---|---|
| sandraider1 0, block 0 | 55 | {0: 55} | 23 | 0 | 0 |
| sandraider10 2, block 0 | 201 | {0: 201, 1: 201, 2: 200} | 397 | 0 | 0 |
| sandraider2 0, block 50 | 64 | {0: 64} | 17 | 21 | 0 |
| sandraider3 2, block 0 | 156 | {0: 156} | 150 | 0 | 0 |
| sandraider7 1, block 0 | 186 | {0: 186, 1: 186, 2: 186} | 286 | 0 | 0 |
| sandraider7 1, block 50 | 187 | {0: 187, 1: 187, 2: 187} | 134 | 164 | 0 |

0 violations in every run, including the two block runs (foe block 50: blocked strikes never set the flag). The d2d ratings equal the game's of section 2 (Sand Raider 1 Normal 213 / 305 + 20, Sand Raider 7 Nightmare 1107 / 1845 + 110, Sand Raider 10 Hell 4086 / 6810). This is a check of the plumbing, not a d2d test: a world-tick test in the PR would close the draft's open item. Shape that would fit upstream's style (I): like `tests/game/test_elemental_beast_strike.cpp`, a made-up Fire Hit row with three event rows, `no_hit_roll` on and then off, asserting `fire_hit_landed` after the first event and its reset by the next cast.

## 6. Upstream state (V run)

- `git ls-remote upstream refs/heads/main` = `c4a656da1` (2026-12-10). `git log upstream/main -S s1_strike` / `-S kFireHit`: last rule change `79fe1e599` (the maintainer's own, which asserts the S1 rating); nothing since. The one upstream commit since the line that touches `ai.cpp` (`fe1189873`, NPC talkers) is far from the hunks.
- Other monsters on the path: Fire Hit (srvstfunc 42) is Skill1 of `sandraider1`..`10` only (decomp61b section 3, monstats re-read here); Jab is unchanged by the patch and keeps S1 (overlay first, V read). Revived Sand Raiders (Necromancer pets, `fight/pets.cpp`) do not go through `s1_strike`; whether a revive casts Fire Hit in game.exe was not checked (U, outside this PR).

## 7. PR text check (`docs/upstream/drafts/sandraider-fire-hit.md` r2)

Accurate: the addresses, the order roll then overlay, 213 / 305, 1107 / 1845, the row split 1..5 / 6..10, Jab's order, the block claim, the test's four cases. To change: the open items (finding 4), and say the evidence was reproduced by a second reader with natural blocks. Maintainer view (S): scope is right (one rule, one field, the test the maintainer wrote updated), style follows the file (FUN cites, long lines); the tidy error is the one thing CI would reject.

## 8. Commands

```
PYTHONPATH=<upstream>/tools/emu D2_MPQ_DIR=.. D2_PATCH_INSTALLER=.. venv/bin/python docs/research/data/d61d_reader.py ~/mmtab pattern|nostate|chain|two|block OUT
git merge-tree --write-tree --merge-base=e882f88bd upstream/main 7a6560d34
cmake -S TREE -B BUILD -G Ninja -DCMAKE_BUILD_TYPE=RelWithDebInfo -DD2D_TESTS_DEBUG_INFO=OFF -DD2D_WERROR=OFF -DD2D_SENTRY=OFF; ninja tests/test_s1_strike tests/test_monster_ai tests/test_think_looks tests/test_game_missiles
D61D_TRACE=1 d61d_world sandraider7 1 15000 1500 50 2; python3 -I d61d_world_chk.py w_*.txt
clang-tidy -p build-upfix --quiet --extra-arg=-Wno-unknown-warning-option tests/game/test_s1_strike.cpp
```
