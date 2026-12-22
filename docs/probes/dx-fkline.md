# dx-fkline: one fork line with upstream main, the runner and its two fixes

> status: written 2026-12-22 (card fkline, TASK-75128; plan item 11 of [../research/devctl-exit-plan-2026-12-19.md](../research/devctl-exit-plan-2026-12-19.md), card text in [../research/devctl-exit-cards-2026-12-19.md](../research/devctl-exit-cards-2026-12-19.md)). Tags: V verified by the command named, S secondary, U unverified. Fork code is not in this repo (GPL, docs/decisions.md); this file is the record. Fork commits are cited only after `git ls-remote` of the private remote showed them.

## The line (V)

Private fork remote, new branch `didle/line-20261219` (never rewritten; no force). `git ls-remote` of the private remote printed `d743b4336a58e84fbabab2414f484aebe0b609b4 refs/heads/didle/line-20261219` after the last push.

| Step | Result |
|---|---|
| start | `sr-r3-levels` `b7887427d`. V by `git merge-base --is-ancestor`: it already contains the current runner line `didle/line-20261209` (`e882f88bd`) and `scenario-runner` (`5051ddd36`), so those two are in the line by ancestry, not by a second merge |
| merge 1 | `sr-sessiontick` `63100bb9e` (one commit on `5051ddd36`): clean, `58b54f2c0` |
| merge 2 | upstream main of the day `564b44792` (3560 commits past the line's last merge base): `594b92a7f`, 3 conflicted files, below |
| fix 1 | `4d1b8c8b8`: the runner's size guards and one fork-only file (below) |
| fix 2 | `039748532`: `d2d_headers` links `scenario` (the header check of `scenario_app.hpp` failed; also on the old line, U) |
| fix 3 | `d743b4336` (tip): `cmd select` accepts the co-op Resurrect pseudo-skill `0x7ffe` (the upstream `coop_d2d` test sends it; the fork's check refused it); `item_create_identified_d2d` names a `key=` per create (the fork's dup-seed guard refused the second create of one record; test and guard are both older than the merge, U which side broke it) |

Merge, not replay: both are `git merge --no-ff` commits. The rebase round `didle/rebase-20261221` (`94f590c99`, a different lineage with no runner) was used as a hint only; its resolutions were NOT needed here (V: the line built without them): the `mpq.hpp` `overlay_` clash, the `type_class` int fixes and the `cubemake_d2d` clock row do not occur on this line (the line already names the file overlay `file_overlay_` and the earlier line had adapted those call sites).

## Conflicts and how each was resolved (V, read in the merge)

- `apps/d2d/devctl/debug_level.cpp`: the fork's `debug rooms up` verb kept, upstream's new comment and `sound` rows of `debug rivers` taken.
- `apps/d2d/scene.hpp`: the fork's `inv_tint_colour` kept, upstream's reworded `mapped` comment taken.
- `apps/d2d/main.cpp`: three hunks. The `info` reply keeps the fork's `overlay=` tag and takes upstream's variable `fb_height()`; the `screenshot` lambda and the fork's `framefeed` reply use `fb_height()` where they had `kScreenHeight`; the present gate is both conditions (`view` matches the frame as upstream, and not `lockstep::skip_draw()` as the fork). The frame feed's `offer` call (auto-merged) was changed by hand to `fb_height()` too (U: not exercised at a non-600 height).
- Not a textual conflict, found by the build: upstream removed `kCharPanelX` (panel offset, `75b4a8c4a`); the fork-only `devctl_dump.hpp` now uses `panel_dx()` (V: `d2d` builds and the `dump` verbs answer in the wire check).

## Dropped at the merge (AC2)

- B1, itemgen (forkmap B1): V, `git merge-base --is-ancestor` for `9dc98c9c4`, `c8dcf5f02`, `eba90be8d`, `811cfedc7`, `8b8b9c248`, `18a207669` (main's commits) is true for both upstream main and the line: the line carries main's versions, not a second copy. What `git diff upstream/main HEAD` still shows in `cube.cpp`, `cube.hpp`, `item_gen.hpp`, `rules.cpp` is fork-only additions (`cube_dry`, the dry transmute), not itemgen fidelity.
- B2, save writer (forkmap B2): V the same way: `components/d2s/save_file.hpp` equals main's `write_file_atomic` plus the fork's lab fault hook `D2D_SAVE_FAIL_AFTER` (`8b5fc381f`, gated by `--lab-verbs`), which is kept on purpose.
- Tyrael's door: the fork's own commit `29e0d5786` (branch `didle/tyraeldoor-on-line20261209`) is NOT in the line; the line takes main's version (V: `FUN_0059d050` / `FUN_00581490` are cited in main's `quests/act2.cpp`). Its lab drill is a live box: U, not run (no game here).

## Build (AC3)

Command (worker host, `nice -n 19`, `ninja -j4`, one job at a time through `tools/agentrun.sh`): `cmake -S <line worktree> -B <build> -G Ninja -DCMAKE_BUILD_TYPE=Release -DD2D_BUILD_APPS=ON -DD2D_BUILD_TESTS=ON -DD2D_BUILD_TOOLS=ON -DD2D_BUNDLED_FFMPEG=ON -DD2D_BUNDLED_STORMLIB=OFF -DD2D_CCACHE=ON -DD2D_CHECK_HEADERS=ON -DD2D_TESTS_DEBUG_INFO=ON -DD2D_TESTS_SHARED=ON -DD2D_WERROR=OFF`, then `ninja -k 0`. First build: 3 compile errors, all in fork-owned places (the statehash size guards, `devctl_dump.hpp` `kCharPanelX`, the header check); after the fixes above `ninja` ends rc 0 with all 2118 steps (V; the `d2d_headers` checks included).

`ctest -j3 --timeout 900` in the build dir, `D2_MPQ_DIR` and `D2_PATCH_INSTALLER` set: 1052 tests. Result of the full run on tip `039748532`: 1035 passed, 14 skipped, 3 failed. After fix 3 the two fork-side failures pass (re-run V). Named tests (V, `ctest -R`, all Passed): `test_world_determinism` (2.6 s), `test_sr_p1b_stepping`, `test_sr_p2_includes`, `test_sr_p2_json`, `test_sr_p2_runner`, `test_sr_p3_statehash` (the mutation cases), `sr_sessiontick_d2d`, `sr_p4_scenario_d2d`; verb tests `test_item_verbs`, `test_merc_verbs`, `item_verbs_d2d`, `vault_verbs_d2d`, `merc_verbs_d2d`, `input_verbs_d2d`, `lab_verbs_d2d`, `combat_reads_d2d`, `coop_d2d`, `smoke_d2d`, the `quests_act1..5` tests.

Not green, and why: `test_mpq` (1 test) fails its damaged-archive case: it copies a game MPQ to a fixed `/tmp` name and the lab's data files are read-only, so the copy keeps `-r--r--r--` (V: the first run died on `Permission denied`, a stale 17 Dec copy; after removing it the assert `damaged.files == intact.files` fails). The same test aborted in the 13 Nov full run of the rebase round (`ctest-rb.out`), so it is an environment of the lab data dir, not of this merge (S). The 14 skipped tests (`test_armor_hit`, `test_boss_level`, `test_cold_length`, `test_freeze_resume`, `test_freeze_rules`, `test_hammer_hit`, `test_light_pierce`, `test_missile_hit`, `test_next_hit`, `test_sk_resist`, `test_static_field`, `test_walk_velocity`, `test_umod_stats`, `test_exe_tables`) are the same 14 the rebase round skipped (they need the game exe, not in the lab data dir; S). `input_verbs2_diff_d2d` (the open regression of the other worker) is not in this line's ctest set (V: not listed).

## scenario-run reproduces the recorded digests (AC4)

Inputs: `p5a.json` sha256 `a5a362d7...` and `p5b.json` sha256 `cf2f943e...`, byte-equal to the ones in [sr-p5-proof.md](sr-p5-proof.md) (V: `sha256sum`). Command, worker host, nice 19, one at a time: `D2_MPQ_DIR=<data> scenario-run FILE --events OUT | grep -E '^(H |events |done)'`.

| | recorded (sr-p5-proof, binary `1d38e670...`, re-run V today: byte-equal to the record) | this line |
|---|---|---|
| p5a event digest | `6e638655...ff23` | same (V) |
| p5b event digest | `e49b1e9e...7732` | same (V) |
| p5a H/events/done file | `b94887da...` | `e14d2efa655a084043b2ea0523f55c15f3b1af63ee70be83195191600d1a9458` |
| p5b H/events/done file | `d07e266d...` | `5f6bd02fa26883c4fb776566502e7c7524a1a54e8ad0bce989ada941fc8c3045` |
| `--twice` (both) | identical | `twice identical t0 2400 vs 123457, 132 checkpoints, 51 / 70 events` exit 0 (V) |

The world-tier H lines moved, events and the rounded digest did not (V). Bisected by section: only the `monsters` section differs (p5a: first at tick 100, `kept` too; p5b: from tick 25; `D2D_SR_SECTIONS=1`, `D2D_SR_SPLIT=1`), then to one 8-byte word of one monster (a throwaway trace in both the old line and this line, not committed): old `0`, new `-4`, the word of `Monster::chase`. Cause (V by the experiment): upstream `91cda415e` "ai: a monster's chase names its foe by Foe::id, not its place in the list" changed what `chase` holds (the player foe's list place 0 became its id). Control (V): with `chase == -4` written as 0 in the hash, both files reproduce the recorded `b94887da...` and `d07e266d...` exactly. So the one upstream change in range `4fae3e750..564b44792` that moved the digests is `91cda415e`; the hash code was NOT changed to hide it. The new values above are the baseline of this line.

## Size guards (found by the build) (U for hashing)

Eight guards in `components/scenario/statehash.cpp` (World, Player, Fight, Hero, Pet, Monster, Missile, UnitState) stopped the build: upstream added members (a leap's arc `jump` in `UnitState`, striker and skill-move coordinates, a missile's motion record, light and client-hit counters, a boss's Conviction list and the merc's mana on `Hero`, the merc's gear and made speeds on `Pet`, `Fight::frame_crowd`). The numbers were raised and the new members are LISTED IN the fork's `docs/scenario-runner.md` as not hashed, so that the digests stay comparable with the recorded ones. Hashing them is a follow-up with a mutation case each; it changes every digest, so it comes after this proof (S: needs a runner card; not filed here).

## dxwirelive on the build (AC5)

`tools/d2ddet/wirecheck.sh <build>/apps/d2d/d2d` from a worktree of this repo, worker host, one engine at a time, nice 19, private HOME and socket (a short `TMPDIR`: the socket path of a long one is refused): binary sha256 `2d92360cedee3cc523188e321039b34251cb68730b513a6c544cbcd6f8a2ee86`. Exit code 1, 17 blocks differ (the run on the lab default build of [dx-wirelive.md](dx-wirelive.md) had 18). So "passes" is NOT reached; the differences are the old ones: `quest status` / `quest text` unknown verb (the fork's quest verbs are on another branch, U), rows of another field count in `debug players`, `presets`, `objectlist`, `items`, `states`, `passives`, the invented `aabbccdd11` item hex, and two lockstep answers (`lockstep on` has a payload line, `events since 0` has none). The `hash` verb of lockstep.txt now answers (it did not on the default build). None is a regression of this merge (S: the same blocks fail on the default build; not re-run with a bisect). Which side is wrong, the golden file or the binary, is the wirelive card's open question.

## The four trigger greps on upstream main `564b44792` (AC6, V)

| Grep | Result | Meaning |
|---|---|---|
| scenario runner | `git grep -i scenario`: 12 files, none a runner: one comment in `apps/d2d/main.cpp` (a comment about a beachball), the design docs (`controller-*.md`, `determinism.md`, `modding.md`), research notes, and the tests `test_council_a1/s1`, `test_world_determinism` | no upstream runner |
| devctl option | `git grep DEVCTL`: 0; `git grep -i devctl` in the CMake files: `apps/d2d/CMakeLists.txt` lists `devctl/*.cpp` sources and links the `devctl` component, no option | no CMake option yet |
| `--mod` or `-direct` | `--mod`: 0 hits in `apps` and `components`; `--direct` (game.exe's `-direct`, loose files before the MPQs) is in `options.cpp`, `README.md`, `gamedata*` | `--direct` is the old one; `--mod` not there; `modding.md` is still a draft |
| new `Event` kinds | `components/game/world.hpp` line 133: the `Event` variant has the same 15 kinds as at `406318668` (V: both read) | unchanged |

## Same-day push (AC7)

V: `git push <private remote> didle/line-20261219` (the private remote only; no GitHub remote touched) for each of the four commits on 2026-12-22; `git ls-remote <private remote> refs/heads/didle/line-20261219` printed `d743b4336a58e84fbabab2414f484aebe0b609b4`. Merge parents: `58b54f2c0` is `sr-r3-levels` + `sr-sessiontick`; `594b92a7f` is that + upstream `564b44792`.

## Notes for others

- Known open issue on the line, not mine: `input_verbs2_diff_d2d` regression, being looked at by another worker; not met here (U: the test was not run on this build, see the build section).
- Nothing was switched: `tools/fork/current-line` and the lab default link are untouched; the line's binary is a side file in the fork build dir.
- Needed from other lanes: a runner card to hash the listed new members (above); the wirelive card to decide golden vs binary for the 17 blocks.
