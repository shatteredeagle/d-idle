# Timed-state D4: ruff B007 fix on fid/timedstate-d4-r2-fix

> status: current, 2027-01-04 (card d4rufffix, TASK-76402, Sonnet). Local only: nothing posted to GitHub. The fix is on the private fork remote. Tags: V = run by me today on the worker host, S = someone else's report, U = not verified.

## Branch (V)
- New branch `fid/timedstate-d4-r2-fix` from `fid/timedstate-d4-r2` (`2a2c4fd8e`), made in a new worktree of the fork; r2 and every other branch untouched.
- One new commit `930201485`: `tools/emu/state_length.py:242` `for i, seq in make_cases(...)` becomes `for _i, seq in ...` (1 line; `i` is not used in the `inc` loop body). Author and committer `Claude <noreply@anthropic.com>`; the owner's committer step covers the final squashed tip at post time (pack section 9).
- Pushed to the private remote the same day: `git push <private remote> fid/timedstate-d4-r2-fix`, then `git ls-remote <private remote> fid/timedstate-d4-r2-fix` gives `930201485b99e745c8fcd38cd60a612aa5a35f68` (V).

## Checks on `930201485` (V, exit codes read directly)
| check | result |
|---|---|
| `python3 tools/presubmit.py --quick --base 578d3e3ef` | 0 FAIL, 4 WARN, `ok ruff: 1 files`; the same four WARN as on r2: data-gating `tests/game/test_state_length.cpp:4`, doc-claims `tools/emu/README.md:118`, build skipped (--quick), gcc (no compile_commands.json). Answer each in the PR body. |
| `python3 -I tools/pr_guard.py upstream/main HEAD` | `0 FAIL, 0 WARN`, exit 0 |
| 15 data-free related tests (`test_curse_gates`, `test_curse_put`, `test_monster_curse_area`, `test_shrine_curse_slot`, `test_taunt_leader`, `test_taunt_pick`, `test_taunt_after`, `test_life_tap`, `test_overseer_whip`, `test_area_walk`, `test_monster_foe_res`, `test_cloak_of_shadows`, `test_death_states_containers`, `test_minion_search`, `test_deaths_boss_hooks`) and `test_state_length` | all exit 0 (`D2_MPQ_DIR=<read-only data>`, `nice -n 19`) |
| build | CMake Release, Ninja, `-j2`, `nice -n 19`, under the shared build lock, load1 low throughout |

## Differentials on the new tip (V)
Oracle = game.exe under the emulator through `tools/emu/tsd4_fight.py` of this repo (identical to the fork's `state_length.py` except the renamed variable, V `diff`). d2d side = `test_state_length --state-length` of the new tip.

| set | cases | differing | cmp exit |
|---|---|---|---|
| mix (seed 20261223) | 100,000 | 0 | 0 |
| focus (Taunt 60%, seed 7) | 100,000 | 0 | 0 |
| pairs | 109,230 | 0 | 0 |

The fix is in a Python tool only (the oracle's `inc` mode, which writes the frozen `.inc` file); it cannot change the d2d result or the counts, and they equal r2's (0/0/0). Parent-rule counts (16,950 / 81,379 / 18,930) and mutants were not re-run: unchanged by a tool-only rename (S: `timedstate-d4-r2-tests.md`).

## Not done
- Gate 4 (state hashes): not recomputed here; recompute on the final content per the lane-lab recipe `~/.cache/tick/d4-gate4-recompute.md` (pack section 8b).
- Committer of the final tip: the owner's step at post time.
