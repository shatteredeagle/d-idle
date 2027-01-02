# Timed-state D4 (Taunt length 0): test re-run on r2 and its parent

> status: current, 2027-01-04 (card d4packfix, TASK-76400, Sonnet). Local only: nothing posted or pushed to GitHub; the fork branch was read and built, not changed (no commit rewritten, committer untouched). Offline: no game, no lab binary. Tags: V = run by me today on the worker host (the exit codes and counts are from my own runs), S = someone else's report, U = not verified.

Subjects (V, `git rev-parse`): r2 tip `2a2c4fd8e` (branch `fid/timedstate-d4-r2`, on the private remote); its parent = upstream `578d3e3ef`. Builds: CMake Release, `-DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF -DD2D_BUILD_APPS=ON`, Ninja, `nice -n 19`, `-j2`, under the shared build lock, load1 checked before each build step (well under 45 throughout). Game data: the emulator's MPQ stack for the oracle, a read-only data dir through `D2_MPQ_DIR` for the tests. Every process started through `tools/agentrun.sh d4packfix`; `tools/agentreap.sh d4packfix` at the end: nothing left.

## 1. Related tests (V)

Command per test: `D2_MPQ_DIR=<data> nice -n 19 ./tests/<name>`, exit code read directly. The parent has no `test_state_length` (it does not exist there).

| test | r2 tip | parent | without game data (r2) |
|---|---|---|---|
| test_curse_gates | 0 | 0 | 0 |
| test_curse_put | 0 | 0 | 0 |
| test_monster_curse_area | 0 | 0 | 0 |
| test_shrine_curse_slot | 0 | 0 | 0 |
| test_taunt_leader | 0 | 0 | 0 |
| test_taunt_pick | 0 | 0 | 0 |
| test_taunt_after | 0 | 0 | 0 |
| test_life_tap | 0 | 0 | 0 (its striker check skips: "no game data") |
| test_overseer_whip | 0 | 0 | 0 |
| test_area_walk | 0 | 0 | 0 |
| test_monster_foe_res | 0 | 0 | 0 |
| test_cloak_of_shadows | 0 | 0 | 0 |
| test_death_states_containers | 0 | 0 | 0 |
| test_minion_search | 0 | 0 | 0 |
| test_deaths_boss_hooks | 0 | 0 | 0 |
| test_state_length (new) | 0 | absent | 0 |
| test_curse_resistance (game data) | 0 | 0 | 77 |
| test_target_cursed (game data) | 0 | 0 | 77 |
| test_iron_maiden (game data) | 0 | 0 | 77 |
| test_taunt_think (game data) | 0 | 0 | 77 |
| test_cursed_search_think (game data) | 0 | 0 | 77 |
| test_sk_resist | 77 by design (oracle mode) | 77 by design | not run |

So: 15 data-free related tests plus `test_state_length` exit 0 on r2 with and without data; the 5 game-data tests exit 0 with data on both and 77 (skip) without; `test_sk_resist` without arguments is the oracle-mode skip (77), as the pack says.

## 2. test_sk_resist, d2d side (V)

Cases: `sk_resist.py gen 20000 7` (the boundary grid plus 20,000 random; 67,628 cases). Command: `test_sk_resist --resist CASES > out` on the r2 build and on the parent build, exit 0 on both. Output without the MPQ log lines (timestamped): 67,628 lines, md5 `1ed981a9dd00` on both = byte-identical, r2 equals parent (V). The game.exe half was not run (S: earlier reports; U here).

## 3. Differentials on r2 (V)

Oracle: `tools/emu/tsd4_fight.py` of this repo (game.exe's `FUN_0056e970` under the emulator), re-run today: `gen 100000 20261223`, `focus 100000 7`, `pairs 0 0`, then `game`. Its three answer files are byte-identical to the rebase agent's (`cmp`, V). d2d side: `test_state_length --state-length < cases > out`, then `tsd4_fight.py cmp game.tsv out` (absolute paths).

| set | cases | differing, r2 tip | differing, parent rule (`strike.cpp` = `578d3e3ef`, same harness) |
|---|---|---|---|
| mix (seed 20261223) | 100,000 | **0** | **16,950** |
| focus (Taunt 60%, seed 7) | 100,000 | **0** | **81,379** |
| pairs (330 + 330 x 330) | 109,230 | **0** | **18,930** |

The parent-rule counts equal the r1 pack's (16,950 / 81,379 / 18,930). Method for the parent rule: the harness files (`tests/game/test_state_length.cpp`, `tests/state_length_cases.inc`) copied into a scratch checkout of `578d3e3ef`, built there; the self-test `test_state_length` aborts on its first Taunt assertion there (exit 134; V).

## 4. Mutants of the fixed line (V)

Each mutant is the r2 `strike.cpp` with only the `until` line changed, in the same scratch checkout; killed when the differing count is above 0 (the self-test also aborts, exit 134, for each).

| mutant | line | focus | mix | pairs | |
|---|---|---|---|---|---|
| M2 | `until = ~0u` (every curse never ends) | 56,189 | 96,651 | 108,300 | killed |
| M5 | length 0 forever only above level 1 (`length == 0 && lvl > 1`) | 2,856 | 556 | 631 | killed |
| M9 | `length < 0` instead of `== 0` (the parent's behaviour) | 81,379 | 16,950 | 18,930 | killed |

M2 / M5 / M9 focus and mix equal the pack's section 3 table. M11 and M12 (equivalent mutants) were not re-run (not asked; U for r2, V on r1 in the pack).

## 5. presubmit --quick (V)

`python3 tools/presubmit.py --quick --base 578d3e3ef` in the r2 worktree (exit 1): **1 FAIL, 4 WARN**.
- FAIL `ruff: tools/emu/state_length.py:242: B007 Loop control variable 'i' not used within loop body` (line in the harness's `inc` mode: `for i, seq in make_cases(...)`). The r1 pack recorded "printed nothing"; this is new on today's tool set (U which of the presubmit/ruff versions changed). It is a finding for the coordinator: the fix (rename `i` to `_`) needs a change on the fork branch, which this card does not touch (the commit is not rewritten here).
- WARN data-gating `tests/game/test_state_length.cpp:4` (reads game data; "1.14d-only? gate on data->patched"); WARN doc-claims `tools/emu/README.md:118` ("all/every/never" wording, the README row is the new one); WARN build skipped (`--quick`); WARN gcc (no `compile_commands.json` from a presubmit build). All four are answerable in the PR body; none was answered by editing the branch.
- The parent: `presubmit: nothing changed against 578d3e3ef` (exit 1 is that message; there is no diff to check).
- The tool tests inside presubmit all print `ok`.

## 6. Not done

- gate-4 state hashes on an r2 lab build: not attempted (needs the lab patch set on r2, not in scope). The pack records them as carried over from the r1 base, decision for the coordinator.
- `tools/pr_guard.py` on r2 and the full (non-quick) presubmit build/ctest: not run here (S: the rebase result says pr_guard 0/0).
- Committer of the r2 commit (`Claude`, not the owner): left as is; the owner sets it at post time (pack section 9).
