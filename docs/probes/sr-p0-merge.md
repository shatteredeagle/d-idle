# Scenario runner P0: the d2d fork line merged with upstream main

> status: result record of card sr-p0-merge (TASK-74969), 2026-12-17. Plan: `docs/research/scenario-runner-build-plan.md`. Fork code is not in this repo (private fork, GPL); this page records commands, tips and results only.

## Result in one paragraph
Upstream main was merged (not replayed) into a new fork branch `scenario-runner`, cut from the deployed line `didle/line-20261209`. Five textual conflicts, two semantic (compile) breaks and one test-parser mismatch were resolved. The d2d binary and the fork's unit and control-channel tests build and pass; `test_world_determinism` passes. Pushed to the fork's private remote (see "Pushed"). The deployed line, its binary and the running earned runs were not touched (V: only a new worktree and a new build directory were used).

## Tips (V: `git rev-parse` in the fork repo)
| Ref | Sha |
|---|---|
| deployed line `didle/line-20261209` (base, unchanged) | `e882f88bd1ee578dd1b92091306db8591ea0c9a7` |
| upstream main merged (`upstream/main`, fetched 2026-12-17) | `d4533c915e9a479e9f92439d6ced138357d9a859` |
| merge base of the two | `4fae3e750af3794ad0ac310f4bc927904aa327e8` (2390 upstream commits ahead of it) |
| merge commit | `0c52f500b955c2dfe72416303bd85c913c370eaf` |
| `scenario-runner` first green tip | `9da2482e3b6db02c04003b9af28cd856eb747fcf` |
| `scenario-runner` tip (pushed) | `0d3e596eda337c4d55c33caf7c8bf31d2023fc55` |

After the merge `scenario-runner` is 190 commits ahead of `upstream/main` (the fork's lab patch set minus what main already had; V: `git rev-list --count upstream/main..scenario-runner`). Fork commits already on main under other hashes drop out of the merge with no action (S: git's merge did not re-apply them; nothing was cherry-picked).

## Commands (V)
```
git -C <fork repo> fetch upstream
git -C <fork repo> worktree add <work>/p0 -b scenario-runner didle/line-20261209
git merge --no-ff upstream/main            # in the new worktree; 5 conflicted files
cmake -S <work>/p0 -B <work>/p0-build -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_WERROR=OFF -DD2D_BUNDLED_STORMLIB=OFF
nice -n 19 ninja -C <work>/p0-build -j4 d2d test_world_determinism <lab and fork tests>
D2_MPQ_DIR=<read-only game data> D2_PATCH_INSTALLER=<read-only patch> SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy nice -n 19 ctest -R '<names>' -j1
git push <private remote> scenario-runner:scenario-runner
```
Everything ran at nice 19, ninja -j4, through `tools/agentrun.sh d2-srp0`. The deployed binary directory, the data directory (read only) and the `didle/line-20261209` branch were not written. The old CLI11 and sentry source overrides of the earlier build scripts no longer exist on disk; this build let CMake fetch them (download only).

## Conflict resolutions (V: each file read in the merge and compiled)
Textual (5 files; forkmap listed more, act2.cpp and others merged clean because main moved those lines):
- `.github/workflows/ci.yml`: kept the fork's Debian-container build matrix (its steps and the SDL3-without-sndio build are fork-specific); main's `changes.outputs.builds` matrix expression is unused for now. The other main changes in the file (Homebrew Python step, AppImage notes) merged clean. YAML parses (V: `yaml.safe_load`).
- `components/game/world.hpp`: both declarations kept: the fork's `warp_click_point` (lab verbs, optional point) and main's new `warp_click_spot` / `warp_has_click_box` (pad and touch). Both definitions are in `world/travel.cpp` and both have callers (V: build and `test_warp_click_spot`, `test_warp_walk`).
- `docs/control_channel.md`: main's `state` row (adds `clock=`) plus the fork's `caps`, `item equip`, `item merc-equip`, `item unequip` rows.
- `components/game/fight/strike.cpp` (2 hunks): the fork's combat journal notes (`journal.note(...)` for block, miss, hit) kept, and main's `raise_attack_event()` calls and `KillRecord` argument to `killed()` added at the same points; the journal note comes before the event. Behavioural ordering relative to `item_event_skills` is U (no combat parity run was made).
- `apps/d2d/devctl/debug_level.cpp` (3 hunks): the fork's `debug rooms up` and main's `debug rivers` both kept; the `warps` verb keeps the fork's 8-column form (main's 6 columns are its prefix).

Semantic (compile) breaks the merge did not flag:
- `components/mpq/mpq.hpp`: main's file overlay (`Stack::overlay(files)`, member `overlay_`) collided with the fork's table overlay (`set_overlay`, `OverlayState overlay_`). Main's member renamed `file_overlay_`; `reopen()` copies both; `contains` and `try_read` consult main's file overlay first, as main does, then the fork's tables after the failed-read check, as before. `test_mpq_overlay`, `test_overlay`, `overlay_d2d` pass.
- `components/game/item_verbs.hpp` and `apps/d2d/devctl/direct_equip.hpp`: main's `rules::type_class` now returns the class index (`kNoClass` = any); the fork's wear verbs compared a class code string. Now compare indexes. `item_verbs_d2d`, `vault_verbs_d2d`, `test_item_verbs` pass.

## Tests (V: the commands above, on tip `9da2482e3`; the later test-only commit does not change these)
- Passed: `test_world_determinism` (needs `D2_MPQ_DIR`; without it the test reports Skipped), `test_item_verbs`, `test_merc_verbs`, `test_mpq_overlay`, `test_overlay`, `test_framefeed`, `test_cube_make`, `test_save_file`, `test_rules`, `test_drops`, `test_warp_click_spot`, `test_warp_walk`, `test_warp_click`, `test_warp_close` (14 of 14), and the control-channel tests `smoke_d2d`, `lab_verbs_d2d`, `overlay_d2d`, `item_verbs_d2d`, `vault_verbs_d2d`, `levelmap_d2d`, `merc_verbs_d2d` (7 of 7).
- Build: configure plus `d2d` and the 14 test targets, 134 steps, 106 s on the loaded worker host for the last pass after two failed passes (cold TUs were compiled in the first two). A full build of the 2193 targets is slow here (about 12 steps a minute at nice 19 under earned-run load).

### Full build and full ctest (V: tip `0d3e596ed`)
- Full build of all 2193 targets: green, 2449 s at nice 19, ninja -j4, on the loaded worker host (one pass after the three fixes above).
- Full `ctest -j4` (972 tests, 528 s) with the game data and patch installer read only: 953 passed, 14 Skipped (tests that need game.exe or data this host lacks; `test_world_determinism` is NOT among them when `D2_MPQ_DIR` is set), 5 failed. Triage:
  - `pad_use_d2d`, `pad_skill_use_d2d`: failed on the merge, pass on the unmerged line (V: line built in a second worktree, same tests). Cause: main's new pad test parses `debug warps` rows with exactly 6 columns; the fork's verb has 8 (the bot reads the click cell). Fix on the branch: the test accepts 6 or more columns (commit `0d3e596ed`). Both pass after it (V), and `warptriggers_d2d` passes (V).
  - `coop_d2d` and `item_create_identified_d2d`: fail the same way on the unmerged line (V: second worktree and binary, same scripts): `coop_d2d` asserts on `cmd select 32766 0` (`skill 32766 is not on the hero`); `item_create_identified_d2d` is refused by the fork's own duplicate-seed check (`err dup same seed and code already carried`). Pre-existing on the deployed line, not caused by the merge; not fixed here (U whether they are stale tests or stale code).
  - `test_mpq`: aborts copying the data directory's `d2sfx.mpq` to `/tmp` (`Permission denied`); the installer-layer parts of its output are OK. Environment, not code (U: not run on the baseline).

## Not done, open
- K5: the Tyrael door drill stays an open live check (no game used here).
- No fidelity or earned run on the merged binary: it is a lab binary candidate only, not deployed (U for any gameplay claim).
- The merge result's strike.cpp event order (journal note vs `raise_attack_event`) is untested for parity.
- K4 (V: `git grep -il scenario upstream/main`): 137 files match, none is a scenario runner (hits are prose or unrelated loop variables); nothing upstream to reuse or collide with.

## Pushed (V: `git ls-remote`)
The fork's private remote (the fork checkout's `git remote -v`): `refs/heads/scenario-runner` = `0d3e596eda337c4d55c33caf7c8bf31d2023fc55`; `refs/heads/scenario-runner-wip` = `b8ac01da7` (merge plus the mpq fix, pushed earlier as a safety copy). `refs/heads/didle/line-20261209` still `e882f88bd1ee578dd1b92091306db8591ea0c9a7`. Nothing went to any public remote.

## Output hashes (V: `sha256sum`)
- `d2d` built from `scenario-runner` (the binary of the first green tip; the later commit changes only a test script): `720cb8da67ef0c26f746280dd9a1773b3628eeb3231468b59985b8dbfe529e91`. Lab binary candidate only; not deployed, not copied under the deployed bin directory.
- full ctest log: `57109438c49244066989e29e4ecfff08aeb1b75707c12d6e50e2df6a66c5bb93`.
