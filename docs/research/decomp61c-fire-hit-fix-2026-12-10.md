# decomp61c: Fire Hit per-swing rating, the fork fix and its differential (2026-12-10)

> status: current, 2026-12-10 (card decomp61c, builds on decomp61 `docs/research/decomp61-fire-hit-tohit-2026-12-10.md` and the verification `docs/research/decomp61b-fire-hit-verify-2026-12-10.md`, both cited by name; this branch does not carry them). No game run, no Go change, nothing posted. The fix is in the private fork: branch `didle/sandraider-firehit` (commit `7a6560d34`, pushed to the private remote the same day), off `didle/line-20261209`.

Tags: **V run** game.exe's own code run under the emulator, or a d2d build run here; **V read** disassembly read; **I** inferred; **U** unverified.

## 0. Result

The corrected rule is built and passes the extended differential: **per swing, Fire Hit's roll uses A1's rating until a roll of that swing has hit, then S1's**. Over every Sand Raider row (1 to 10), three difficulties and every scripted hit pattern, d2d's rating equals the rating game.exe's own code rolled with for all 390 applied rolls (0 differ); the unfixed line differs in 240 of them, decomp61's one-liner in 150 (V run, section 3). `tests/game/test_s1_strike.cpp` now asserts both rules and aborts (exit 134) on the unfixed code and on the one-liner. The open question is settled: **a blocked roll does not set the hit bit and does not turn the S1 overlay on** (V run, section 2).

## 1. Questions

| Q | Answer | Tag |
|---|---|---|
| Q1 What does the first roll of a swing use? | The unit's A1 rating (Sand Raider 1 Normal 213 + bonus 20), not S1's (305): the roll `FUN_0057ec10` at `0x5caed3` comes before the S1 overlay `FUN_005a4f50(unit, 8)` at `0x5caf08`. | V run (decomp61b instant read; re-run here for all rows) |
| Q2 What do later rolls of a flurry use? | Sand Raiders 6 to 10 (`seq_sandraiderflurry`, three event rows) run the start function again at each event with the overlay still on: roll k uses S1's rating iff some roll before it in the swing hit, else A1's. 150 of 150 forced-pattern swings follow this exactly (section 2). Rows 1 to 5 (`seq_firehit`) have one event row: only roll 0 is applied, A1's; their second recorded roll (S1 after a hit) is built and dropped. | V run |
| Q3 Which roll becomes which hit? | The roll at frame 0 (the start) becomes the hit applied at the first event (frame 6), the roll at frame 6 the hit at frame 14, the roll at frame 14 the hit at frame 25; the roll at frame 25 is never applied. Target life losses sit at exactly the pattern's bits (150 of 150 swings). | V run |
| Q4 Does a blocked roll set the hit bit? | No. With the target's block chance forced to 1000 (`FUN_00622720` hooked, so `FUN_0057dfb0` takes its block branch, `0x57e080..0x57e082`), in 60 swings 150 rolls passed the to-hit roll (`FUN_0057d9b0`, read at `0x57ecd2`), every one took the block branch (counts equal in all 60 swings) and every one returned bit 0 clear; the 30 rolls that missed also have it clear; no life was lost and every rating stayed A1's. Control without the hook: the to-hit result and the final bit agree in all 540 rolls (467 passed and set it). Reading agrees: `FUN_0057ec10` clears bit 0 (`and ebx, 0xfffe`, `0x57ed16`) whenever `FUN_0057dfb0` returns non-zero, and `0x57ed1c..0x57ed21` also clears it when flag `0x10` is set. | V run (block forced by one hook) + V read |
| Q5 Does d2d's `taken.hit` match that bit? | d2d's `monster_blow` returns early with `blocked = true`, `hit = false` at the block roll (`components/rules/combat/combat.cpp`, two returns before `taken.hit = true`), so the flag set on `taken.hit` is not set by a block. `FUN_0057dfb0` can also return non-zero for the other results of `FUN_0057dd60` (flags `2`, `4`, `0x10` mapped to `0x100`, `0x80`, `0x8000`); whether every one of them has a d2d early return with `hit = false` was not checked. | I |

## 2. game.exe side, run (V run)

`tools/emu/d61c_flurry.py` (run by `tools/emu/d61c_run.sh`, about 10 s): per difficulty a fresh game, the real monster (`FUN_00555230`) and a zombie one cell away as target (its life set large: setup write on a probe unit), `FUN_005dead0(game, unit, 14, Skill1, target, 0, 0)` exactly as the think calls it, then `FUN_005414d0` per frame for 30 frames. Native: the whole chain, the roll and the S1 overlay. Hooked, not the claim: `FUN_00554200` -> 1. Instruments: a code hook at `0x57dba2` (inside `FUN_0057d9b0`) reads eax, the attack rating (stat 0x13) the roll uses, and `[ebp+8]`, the to-hit bonus; a code hook at `0x5caed8` (the return of `FUN_0057ec10` inside `FUN_005cae40`) reads the roll's bit 0 and then **replaces** bit 0 by the scripted pattern bit (bit k scripts roll k). The roll itself ran natively, so its rating is read at the real instant, and every hit / miss history is reachable (8 patterns for the flurry rows, 2 for rows 1 to 5, 3 difficulties, 10 rows = 150 swings). Data: [decomp61c-flurry-game.txt](data/decomp61c-flurry-game.txt), line `diff id level pattern dex roll(index:frame:AR:bonus:natural_bit:used_bit:to_hit_passed)... block_branch loss frames`.

Observations (all 150 swings, no exception):

- Roll 0 is always at A1's rating (Sand Raider 1 Normal 213, bonus 20; Sand Raider 7 Nightmare 1107, bonus 110).
- Every later roll is at the S1 rating (305, 1845 ...) when an earlier used bit is 1, at A1's when all earlier bits are 0.
- Life losses are at frames 6, 14, 25 for the bits 0, 1, 2 of the pattern (rows 6 to 10) and at frame 6 for bit 0 (rows 1 to 5).
- Dexterity is 0 on every row, so the `5 * dex` term of the decomp61 ROLL check is 0 here.

Block run: `d61c_run.sh d61c_flurry.py TABLES OUT BLOCK` ([decomp61c-block-game.txt](data/decomp61c-block-game.txt), 60 lines): per swing `block_branch` equals the number of rolls whose to-hit roll passed (field 7 of each roll), every final bit is 0, no life loss, every rating A1's. The forced block chance is a setup write that stands for a target with block chance; it shows what the code does with a blocked roll, not how often a hero blocks.

## 3. d2d side, V run

Fix in `components/game/ai.cpp`, `ai.hpp`, `ai/units.hpp` of the fork branch: `Monster::fire_hit_landed`, cleared where `seq_done` / `seq_once` are cleared (the two mode starts), set after `monster_blow` when a Fire Hit strike's `taken.hit` is true; `s1_strike(stats, tables, skill, lvl, fire_hit_landed)` rolls with `stats.to_hit` (A1) for a `kFireHit` skill while the flag is clear, `to_hit_s1` otherwise, and always `to_hit_s1` for Jab. Damage and elements stay S1's.

Differential (`tools/emu/d61c_flurry_d2d.cpp` + `d61c_build.sh` + `d61c_cmp.py`; for every Fire Hit row, difficulty, level 1..last MonLvl row, pattern, d2d's `s1_strike` rating per roll with the flag kept as `ai.cpp` keeps it, joined to the game lines on (difficulty, id, level, pattern); game total = AR + 5 * dex + bonus, the decomp61 formula):

| d2d build | swings | applied rolls | ROLL differing | life-loss frames differing |
|---|---|---|---|---|
| line `didle/line-20261209` (S1 on every roll) | 150 | 390 | **240** (rows 1 to 5: roll 0, 6 each; rows 6 to 10: roll 0 24, roll 1 12, roll 2 6 each) | 0 |
| decomp61's one-liner (A1 on every roll) | 150 | 390 | **150** (rows 6 to 10: roll 1 12, roll 2 18 each) | 0 |
| this fix | 150 | 390 | **0** | 0 |

(The "before" and one-liner builds are the fixed tree with `a1_rating` replaced by `false` and by the one-liner's condition, rebuilt and relinked; counts in `data/decomp61c-counts-*.txt`, case lists in `data/decomp61c-diffs-*.txt`.) Tests on the fixed tree: `test_s1_strike` rc 0, `test_monster_ai` rc 0, `test_think_looks` rc 0, `test_game_missiles` rc 0; `test_s1_strike` aborts (rc 134) on the unfixed rule and on the one-liner. Build: `cmake -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TOOLS=OFF -DD2D_BUILD_TESTS=ON -DD2D_BUNDLED_FFMPEG=OFF`, the six `tests/lib*_shared.so`, `tests/test_s1_strike`, `tests/test_monster_ai`.

On decomp61b's remark that the test's asserts are compiled out: in this tree `tests/CMakeLists.txt` removes `NDEBUG` from the test flags (V read), so the old test was only blind because its Skill never set `srvstfunc`; the new one fails on the old code (V run above).

## 4. Deviations

- **D1 (fixed in the fork, not posted)**: first roll of a Sand Raider's Fire Hit swing, A1 in game.exe, S1 in d2d. V run, differential yes (section 3).
- **D1b (same change)**: later flurry rolls, S1 after a landed hit in game.exe, S1 always in d2d (right only after a hit). V run, differential yes.
- **D2 (not touched)**: game.exe decides the hit at the swing's start (rolls before each event), d2d rolls at the event; the rating history per swing is the same, the target's state at the roll differs (decomp61 D2). I; a timing differential would need the hero's reach at the start against at the event.
- **D3 (U, small)**: dodge / avoid results of `FUN_0057dd60` clear bit 0 in game.exe; d2d's `hit` for them not traced (Q5).

## 5. Bot findings B1.. (described, not changed)

- B1. `internal/danger/generate.go:106-108` averages the A1, A2 and S1 to-hit columns (decomp61 B1). With the per-swing rule a Sand Raider's Fire Hit swing rolls at A1 first and S1 only after a hit in the same swing, so the A1 column is right for the first roll and the mean over the three columns still overstates it. Not changed here (the line numbers are those of decomp61's branch; re-check after it merges).

## 6. PR candidate

**Yes, for a second verification**: draft [docs/upstream/drafts/sandraider-fire-hit.md](../upstream/drafts/sandraider-fire-hit.md); fork branch `didle/sandraider-firehit` `7a6560d34`; mismatches before 240, after 0 on the existing differential style (extended to all rolls). Nothing is pushed upstream or posted.

Not covered (say so in the PR text): the plumbing in `ai.cpp` that sets and clears the flag is not exercised by a test, the differential feeds `s1_strike` the way `ai.cpp` does; whole-swing plumbing would need a world-tick test with a Sand Raider against a hero (not built; U for the flag's lifetime beyond what section 3 reads). A mode restart in the middle of a swing clears the flag (both mode-start sites reset it).

## 7. What a second independent verification must re-run

1. Read `FUN_005cae40` (`0x5caed3` roll, `0x5caede` branch, `0x5caf08` overlay), `FUN_0057ec10` (`0x57ecde..0x57ed21`: where bit 0 is cleared) and `FUN_0057dfb0` (`0x57e06e..0x57e082`: the block branch).
2. Write your own instant reader (not `d61c_flurry.py`): `FUN_005dead0` for `sandraider6` and `sandraider1` per difficulty, stop at each `FUN_0057ec10` call and read stat 0x13 of the attacker, with the roll's hit bit forced both ways; check Q2 and Q3 (ratings and life-loss frames).
3. Re-run the block case your way (set the target's block stat instead of hooking `FUN_00622720`, if the rig allows) and read bit 0 and the next rating.
4. Rebuild the fork branch and the line, run `tools/emu/d61c_build.sh` + `d61c_cmp.py` against your own game dump, and run `test_s1_strike` on both (it must abort on the line).
5. Check the flag's lifetime in `ai.cpp` by reading every place a Sand Raider's strike runs (`seq_done` / `seq_once` resets at the two mode starts) and, if possible, a world-tick check; check Q5 (every non-zero return of `FUN_0057dfb0` against d2d's `hit = false` paths).

## 8. Drill recipe (fork verbs, NOT run; lab binary per docs/d2d-fork.md, docs/forkdbg.md)

U-flurry: hidden slot, a throwaway Paladin; `debug goto` an Act 5 Nightmare level with Sand Raiders (Ice Cave, Throne Room), `debug stat` a defence that puts A1's chance near 60 percent and S1's near 85, `debug spawn sandraider7` next to the hero, count hits per flurry over 300 flurries from the combat log: game.exe predicts the 1.22 per flurry of decomp61b's illustration, the fixed binary the same, the unfixed 1.42. Not run (no game).

## 9. Matrix and doc cell updates (proposed text, not applied)

- act2-monster-fidelity-a-desert D12 / b-dungeons D7 and act5 Sand Raider rows: "V run (decomp61c): Fire Hit rolls A1 first, S1 after a landed hit in the swing (flurry rows 6 to 10: three rolls); fixed in fork branch `didle/sandraider-firehit`, 0 of 390 rolls differ; blocked roll does not set the hit bit".
- decomp61 section 6: superseded by this document (the one-liner is wrong for rows 6 to 10).
- Missing glossary term (not edited): "swing's hit bit" (bit 0 of the `FUN_0057ec10` result: the roll passed and nothing blocked or avoided it).

## 10. Commands

`tools/emu/d61c_run.sh d61c_flurry.py ~/mmtab OUT` (game side), with `BLOCK` as a fourth argument for the block run; `OUT=DIR tools/emu/d61c_build.sh BUILD_DIR` then `DIR/d61c_flurry_d2d > D2D.txt`; `tools/emu/d61c_cmp.py GAME.txt D2D.txt [DIFFS]`. `-DD61C_OLD` (`EXTRA=` of `d61c_build.sh`) builds against a tree without the flag.
