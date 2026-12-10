# decomp58b: Duriel's Holy Freeze level, the behavioural differential and the local fix (2026-12-10)

> status: REFUTED 2026-12-10 by decomp58c: the private fork branch `didle/duriel-hf-level` (97f17f906) moves d2d away from game.exe and must NOT be proposed upstream (branch left in place).

> status: REFUTED 2026-12-10 by decomp58c, see docs/research/decomp58c-duriel-hf-verify-2026-12-10.md: game.exe sets Duriel's Holy Freeze level to aip1 (5 / 5 / 6) in his think before the skill start, so d2d's `max(aip1, 1)` is correct. The 1 / 4 / 8 claim, the -30 / -40 / -46 slow and the reach 6 / 9 / 13 below are WRONG (kept for history).

> status: current, 2026-12-10 (card decomp58b, Sonnet; docs, `tools/emu/d58b_*` and a private fork branch; nothing posted). Follows decomp58 (branch `agent/decomp58`, doc `decomp58-duriel-holy-freeze-level-2026-12-10.md`, pending merge, cited by name), which found D1 and could not call it a PR candidate for lack of a differential. This card builds it.

Tags: **V run** observed running; **V read** read in source; **I** inferred; **U** unverified.

## 0. Answer

1. **Now a PR candidate (pending an independent verifier and the owner's go).** The differential runs d2d's real think on Duriel: `make_monster` plus `monster_update` on each difficulty until the aura starts, then reads `monster.aura` and `monster.aura_lvl`. Oracle: game.exe's own `FUN_005701b0`, run under the emulator by decomp58 (`tools/emu/d58_hf_run.sh`), stat 0x15f on the aura's list = 1 / 4 / 8 (V run, game side; the numbers are in decomp58's `data/decomp58-hf-game.txt` lines `# start`).
2. **Before the fix: 3 of 3 difficulties differ** (d2d level 5 / 5 / 6, V run). **After: 0 of 3** (1 / 4 / 8, V run). The neighbouring aura and think tests still pass (section 3).
3. The fix is one line, on a local fork branch, pushed to the private fork remote the same day. Draft text: `docs/upstream/drafts/duriel-hf-level.md`. Nothing is posted.

## 1. What was built

| Item | Where | Tag |
|---|---|---|
| The test | fork branch `didle/duriel-hf-level`, commit `97f17f906`, file `tests/game/test_duriel_aura_level.cpp` (parent: the shipped line `didle/line-20261209`, tip `e882f88bd`) | V run |
| The fix | same commit, `components/game/ai.cpp`, the `ThinkEffect::aura` line: `monster.aura_lvl = monster_skill_level(type_info.sk_lvl[effect.id], monster.difficulty)` in place of `max(input.aip[0], 1)` | V run |
| The runner | `tools/emu/d58b_run.sh before` or `after` (this repo): switches `ai.cpp` between the shipped line and the fix in the fork worktree, rebuilds only the test, prints the result and exits with the test's code | V run |

The test is tied to game.exe only through the three constants 1 / 4 / 8 it asserts; they are the values decomp58's emulator run read back from the real unit (V run, game), not derived by the test.

## 2. Reproduce (worker host, private fork checkout)

```
# once: configure and build the test in a worktree of the shipped line with the commit (offline FetchContent sources)
cd ~/d2d-lab/fork/src && git worktree add -b local/duriel-hf-level ../wt-durielhf didle/duriel-hf-level
~/d2d-lab/fork/build-durielhf.sh            # a sed copy of the armorhit build script, target test_duriel_aura_level
# game.exe side (decomp58, emulator): tools/emu/d58_hf_run.sh OUTDIR  -> stat 0x15f 1 / 4 / 8
tools/emu/d58b_run.sh before    # expect rc 1 and: diff 0..2 level 5 / 5 / 6 against expect 1 / 4 / 8, FAIL: 3 of 3
tools/emu/d58b_run.sh after     # expect rc 0 and: levels 1 / 4 / 8, OK
```
Both runs done this session on the worker host (V run). Output before: `diff 0 aip1 5 aura 114 level 5 expect 1`, `diff 1 aip1 5 aura 114 level 5 expect 4`, `diff 2 aip1 6 aura 114 level 6 expect 8`, `FAIL: 3 of 3`. After: `level 1 / 4 / 8`, `OK`.

## 3. Regression check (V run, after the fix)

`test_aura_pulse_radius`, `test_aura_states`, `test_aura_overlay`, `test_merc_aura`, `test_duriel_way_down`, `test_think_step3`, `test_think_schedule`, `test_think_looks`: all exit 0 with the data (D2_MPQ_DIR, D2_PATCH_INSTALLER). The whole suite was not run (U).

## 4. Limits, stated plainly

- The fork line has this expression at a different line number than upstream main `32caac44` (decomp58 cited `ai.cpp:1740`; the shipped line has it at 1812). The fix and test are on the shipped line only: a rebase onto upstream main and a rerun are needed before a post (U).
- The test checks the level d2d stores. That the slow and reach follow from that level is decomp58's V run of the calc evaluator plus d2d's reads of `aura_lvl` in `strike.cpp` and `tick.cpp` (V read); a hero-in-range tick test of the effect itself was not built (U). Reach in subtiles is I (decomp58 Q4).
- The verifier: an independent Opus reviewer (d2-reviewer, own harness) should rerun the game side and the before/after before the owner is asked.
- The cold pulse damage by level (decomp58 U3) is not covered.

## 5. Drill (not run)

Lab binary built from the fix branch, a throwaway Sorceress in Duriel's chamber: `debug spawn duriel 1 near`, `step 1`, `dump stats`; expect -30 on Normal (the shipped line: -42). See decomp58 section 5.

## 6. Matrix cell updates (proposed text)

- act2-monster-fidelity-d-bosses D6 and the fidelity-matrix Duriel row: "level 1 / 4 / 8 in game.exe, d2d 5 / 5 / 6 on the shipped line; behavioural differential `d58b_run.sh`: 3 of 3 differ before, 0 after the one-line fix (fork `didle/duriel-hf-level`, V run); PR candidate pending verifier and go."
