# sr-p2-loader: scenario runner P2 (runner library, WorldSession, JSON reader, setup operations, seal)

> status: current, 2026-12-17 (card sr-p2-loader, TASK-74971). Plan: [../research/scenario-runner-build-plan.md](../research/scenario-runner-build-plan.md) section 2 and the P2 row. Fork code is not in this repo (GPL); this file is the record.

Tags: V = verified this session (command named), S = secondary, U = not verified.

## Fork commits (on the private remote)

| Sha | What |
|---|---|
| `37b8f4dd7a98ea822a5adec39d28c31fdfc8667d` | the library, the CLI, the tests, two CMake lines |
| `daf65c1de30d469ca6b2be28966e49248a9f6cd3` | `docs/scenario-runner.md` in the fork (file format, operations) |

Branch `scenario-runner` on the private d2d fork remote (never a public one; `git remote -v` checked before each push). Proof (V): `git ls-remote <private remote> scenario-runner` printed `daf65c1de30d469ca6b2be28966e49248a9f6cd3 refs/heads/scenario-runner` after the push; parent chain `906522c31` (P1b) then the two shas above. Worktree `sr-work/p0`, build dir `sr-work/p0-build`. Nothing written to the deployed binary directory, the data dir, the arm X run dirs or the line branch; no process killed.

## What was built (V by build and test)

- `components/scenario/`: `json.{hpp,cpp}` (strict reader), `scenario.{hpp,cpp}` (format `d2d.scenario/1`, the setup operation and command types), `session.{hpp,cpp}` (`WorldSession`: builds GameData and World itself, owns the tick as `World::tick(orders, t0 + (n+1)*40, t0 + n*40)`, holds the seal, applies setup operations, provisional digest), `runner.{hpp,cpp}`, `CMakeLists.txt`, `check_not_linked.cmake`. Library `scenario` links `game` only.
- `tools/scenario-run/`: the command-line binary `scenario-run <file> [--data-dir D] [--patch F]`, prints `H <tick> <digest> <monsters>` per checkpoint and `done <ticks>`.
- Edits outside the new directories: one `add_subdirectory` line in `components/CMakeLists.txt` and one in `tools/CMakeLists.txt`.
- Reader: objects, arrays, strings, int64, booleans. Refused with file:line:column: null, floats and exponents, leading zero or plus, int64 overflow, duplicate keys, control characters, bad escapes, surrogates, trailing text, depth over 64. The scenario layer refuses unknown keys by path (`setup[6].flagz: unknown key`), wrong types, out-of-range values, a wrong format tag.

## Final setup-operation list

`rng_seed`, `goto`, `spawn` (MonStats Id or row, count 1..20), `give` (ground item at the hero's feet), `set_level`, `set_stat` (0..15, so purse and stash gold), `set_points`, `quest` (a 16-bit quest word). Not done (U, left for the next worker): `merc`, `object`; `set_level` sets the level stat and refreshes the panel only, it does not set the experience to the level's threshold. Bodies are the same World calls the lab debug verbs use (read in `apps/d2d/devctl/debug_*.cpp`); the verbs themselves are not used.

## The seal and R6 (V)

- Seal: `WorldSession::apply_setup` throws `SealedError` once a tick has run and counts the refusal; the first `step` seals. Test: a purse change after tick 1 is refused, counted once, and changed nothing.
- Plain app target: `scenario_not_in_d2d` (ctest, `components/scenario/check_not_linked.cmake`) fails if any `CMakeLists.txt` or `.cmake` under `apps/` mentions `scenario`, or if `nm -C` of the built `d2d` binary shows `d2d::scenario`. Passed on the real `d2d` build; the negative control (the same script on the `scenario-run` binary) failed as it must. Limit: setup operations exist only in the runner library, which the `--scenario` session tier (P4) does not use yet, so "reachable only with `--scenario`" is not yet testable (U).
- Include check: `test_sr_p2_includes` greps `components/scenario` and `tools/scenario-run` (9 files) for chrono, ctime, thread, mutex, atomic, future, socket headers, SDL, devctl and net includes; zero hits. The CLI reads no time. Note the game library itself uses threads for level builds; the check covers the runner only.

## Tests (all V, same host, nice 19)

| What | Command | Result |
|---|---|---|
| Build | `tools/agentrun.sh d2-srp2 --ttl 3600 -- sr-work/p2-build.sh` (cmake, then `ninja -j4` of the three tests and `scenario-run`) | rc 0 |
| Reader and format | `./tests/test_sr_p2_json` | `scenario reader: ok` (about 40 cases: valid, invalid, unknown key, big ints, int64 limits) |
| Include check | `./tests/test_sr_p2_includes` | ok, 9 files |
| Runner | `./tests/test_sr_p2_runner` (14 s) | every operation read back from the World; goto and bad values; seal; two runs alike with the heap shifted; controls (command one tick later, other rng seed, other map seed) each differ |
| ctest set | `ctest -R "sr_p2\|scenario_not\|test_sr_p1b\|test_world_determinism\|lab_verbs_d2d\|smoke_d2d"` | 8 of 8 passed (`smoke_d2d` and `lab_verbs_d2d` still pass with the P2 CMake lines) |
| 5 processes | `scenario-run multi.json` five at once, 600 ticks, checkpoints every 25, a level change, 8 spawned zombies, two moves | the five `H`/`done` streams (25 lines) have one sha256 `f700f1258cf93329cf714dea5ffb77f12b9666f106effd02d888ea7d0b9c235c`; 15 distinct digests in the stream |

The hash here is the provisional FNV state digest (the P1b test's fields plus level and gold), not `d2d.statehash/1`; P3 replaces it. No full ctest was run this phase (P1b's baseline had 3 unrelated failures).

## Interface decisions for P3 and P4

- Commands name a player by its index in the game; the runner maps it to the unit id the World's orders carry (a first draft passed the index and the command did nothing; found by a control test).
- Positions are whole cells; sub-cell positions are not expressible in the file yet (U).
- `WorldSession` is non-movable (GameData is built in place).
- The CLI prints the game library's own log lines on stdout too; consumers filter on `^H |^done `.

## Left

`merc` and `object` operations; experience for `set_level`; the `--scenario` entry in the app and the reachability test of R6 (P4); the full state hash and event log (P3); no fork test of the doc-only claim that nothing under `apps/` includes the library other than by CMake name.
