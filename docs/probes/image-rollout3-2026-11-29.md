# Sandbox image rollout 3: the integrate-20261129 fork line, 2026-11-29

> status: IN PROGRESS 2026-11-29 (agent/imgroll3, card imgroll3, TASK-1213): step 0 found 6 upstream ctest failures of 657; step A showed all six fail the same way on the pure base `didle/rebase-20261128`, so the rollout continues one sandbox at a time. `d2dbot:devp30u` is built and loaded but used by no container. Owner approval 2026-11-28 ("yes when you see fit") to switch the sandboxes' d2d to the new fork line. Template: [image-rollout2-2026-11-28.md](image-rollout2-2026-11-28.md). Binary: [fork-integration-2026-11-29.md](fork-integration-2026-11-29.md). Tags: V = verified by a command on the worker host (said which), S = read in a doc, U = unverified.

## Step 0: the rebase round's open checks on the binary (V)

Binary `bin/d2d.integrate-20261129-1475e4828` under the fork directory on the worker host, sha256 `761793e3c5dda3b1...` (V `sha256sum`), fork branch `didle/integrate-20261129` tip `1475e4828`.

| Check | How | Result |
|---|---|---|
| Upstream ctest | `ninja` (all 1392 targets, nice 19) then `ctest -j8 --timeout 600` in the integration build dir (`D2D_BUILD_TESTS=ON`, 657 tests), under `tools/agentrun.sh` | FAIL: 6 of 657 (ctest: "99% tests passed, 6 tests failed out of 657"), each failure reproduced in a serial rerun (below) |
| Bot real-d2d suite | `D2D_AGENT=imgroll3 tools/d2dslot.sh run -- realtest.sh`: the binary headless in slot 0 (`--item-verbs --vault-verbs --vault-pay --no-save`, private XDG dirs), then the `go test -c` binaries of `internal/d2dctl`, `d2dinput`, `d2dsrc`, `d2dworld` from main `a1c727c55` with `D2D_SOCK` set | PASS: `d2dctl` TestRealD2D, `d2dinput` TestRealD2D, `d2dsrc` TestRealD2D, `d2dworld` TestLive (all rc 0) |
| Proving Ground fight row | `PG_D2D_BIN=<binary> tools/provingground/run.sh -id combat.point-spell-hits -class Sorceress -seed 11 -parallel 1` (lockstep, nice 19, hidden slot, main `a1c727c55`) | GREEN (`[CHEATED setup]`, mechanics only) |
| Proving Ground vendor row | same, `-id town.resupply -class Paladin -seed 11` | GREEN: three `shop: bought` lines (`path: verb`: 2 x Minor Healing Potion, Tome of Town Portal), asserts `3 x hp1`, `1 x tbk`, `writes after start: 0`, 0 ERROR lines |

### The six ctest failures (V `ctest -R ... --output-on-failure`, serial rerun; baseline = the same test scripts against the sandboxes' current d2d `d2d.devp9031-56890093-linuxbuild`, sha `4be8fb23`)

| Test | Message on the new binary | Same test on the sandbox d2d | Reading |
|---|---|---|---|
| `test_mpq` | assertion `intact.files > 2000 && intact.damaged.empty()` | not a binary test (C++ unit over the game data dir) | U: the worker host's lab data dir may not be the MPQ set the test expects |
| `test_outdoor` | assertion `monstats == 734 && superuniques == 66 && corpsefire` | as above | U: same data-dir question |
| `paygold_d2d` | `repeat leaves the digest as it was`, `refusals leave the digest as it was` FAIL (twice in a row) | FAIL (`the differing line carries only the stash gold 7200 -> 1400`) | fails on both; the integration round saw fail, pass, pass; here 2 of 2 on the new binary, with different failing lines than the old one |
| `item_create_identified_d2d` | `err dup same seed and code already carried` (4 FAIL) | the same 4 lines | pre-existing on the sandbox d2d (U why) |
| `coop_d2d` | `cmd select 32766 0 -> err select: skill 32766 is not on the hero` | the same | pre-existing on the sandbox d2d |
| `touch_controls_d2d` (`pad_use_d2d.py --touch-ux`) | `touch stock gesture did not buy` | fails earlier (`Inventory touch toggle did not close`) | U: the new line's touch buy path; the bot buys by verb (vendor row GREEN), not by touch |

None is a crash of d2d in play; four of the six fail the same way, or worse, on what the sandboxes run now. But the brief's rule was "any failure: stop", so the call is the coordinator's: accept these six as known (and then the rollout below can run as written), or have the fork owner look at `paygold_d2d` and `touch_controls_d2d` first, and check the data dir for the two C++ tests.

### Step A: baseline on the pure base `didle/rebase-20261128` (V, 2026-11-29 01:50 EST)

Coordinator decision: compare with the pure base first, continue only if no test passes there and fails on the integration line. Built `df517276a` in its own fork worktree `wt-rebase-20261128` (the integration worktree untouched), build dir `build-rebase-20261128-base`, same cmake options plus `D2D_BUILD_TESTS=ON`, targets `d2d test_mpq test_outdoor` (`ninja -j8`, nice 19, under `tools/agentrun.sh`), then `ctest -R <the six>` once with `-j6` and once serial (`D2_MPQ_DIR` = the lab data dir, `SDL_VIDEODRIVER=dummy`), then `paygold_d2d.py` three times standalone on each binary, alternating.

| Test | Fails on pure base | Same message as integration | Fails on integration | Same message |
|---|---|---|---|---|
| `test_mpq` | yes (both runs) | yes, `test_mpq.cpp:179` `intact.files > 2000 && intact.damaged.empty()` | yes | yes |
| `test_outdoor` | yes (both runs) | yes, `test_outdoor.cpp:132` `monstats == 734 && superuniques == 66 && corpsefire` | yes | yes |
| `paygold_d2d` | yes, flaky: passed in both ctest runs, failed 2 of 3 standalone | yes, `digest differs in 0 line(s)`, `repeat leaves the digest as it was`, `refusals leave the digest as it was` (the step-0 lines) | yes, flaky: failed 2 of 3 standalone (run 1 on `the differing line carries only the stash gold`, run 2 the base's lines), passed run 3; integration round: fail, pass, pass | yes |
| `item_create_identified_d2d` | yes | yes, 4 x `err dup same seed and code already carried` | yes | yes |
| `coop_d2d` | yes | yes, `select: skill 32766 is not on the hero` | yes | yes |
| `touch_controls_d2d` | yes | yes, `touch stock gesture did not buy` | yes | yes |

The two C++ tests read only the data dir: `test_mpq` asserts that `verify()` of `d2sfx.mpq` finds more than 2000 files and none damaged; `test_outdoor` loads `d2exp.mpq` and `d2data.mpq` (no patch MPQ unless `D2_PATCH_INSTALLER` is set) and asserts 734 MonStats rows, 66 SuperUniques and Corpsefire at room (40, 8) of the Den. The integration diff `df517276a..1475e4828` touches no MPQ or level code (V `git diff --stat`: cube, item generation, save file, devctl, tests, docs), so both failures come from the worker host's data dir (U which file or count differs; the test does not say which half of the `&&` fails). No game data was copied anywhere.

Result: all six fail on the pure base with the same messages, so they are upstream baseline failures (or a baseline flake, `paygold_d2d`), not regressions of our patches. The rollout continues.

## Build (V)

| Item | Value |
|---|---|
| Source | `origin/main` `a1c727c55`, tree from `git archive` |
| d2d | `d2d.integrate-20261129-1475e4828`, sha256 `761793e3c5dda3b1...` |
| Command | `tools/dev-update-host.sh --url http://127.0.0.1:18899 --image d2dbot:devp30u --d2d <that d2d> --src <tree>` (nice 19, legacy builder, 32 s) |
| Image | `d2dbot:devp30u`, id `69287b934c21`; `/opt/didle/boot` sha256 `07553152fd99b914...` (the same shim as devp30t: `cmd/didleboot` and `deploy/` unchanged since `09e249cdb`, V `git diff --stat`), `/opt/d2d/d2d` `761793e3...` (V `docker run --rm --entrypoint sha256sum`) |
| Kept | `d2dbot:devp30t` (rollback), `devp30s`, `devp30` untouched |

So the only change a sandbox sees is the d2d binary.

## Method

As rollout 2: `check.sh` before and at about 2, 10, 20 and 30 minutes (health, restarts, shim and d2d sha, `boot.pid`, release, clvl and xp from the live `.d2s`, `ERROR` lines in `bot.log` since the recreate, `SAVE FAILED` total, `docker logs` ERROR/panic, `d2bot ops save check`, newest savebackup and `.d2s.bak` times, `d2bot ops status --why`); `prep.sh` safety copy to `~/d2play-rescue3-<name>-<ts>/`; the recreate under `flock ~/.cache/d2-mergeq/autodeploy.lock`. New: `capsbox.sh` reads `caps` of the container's own `/opt/d2d/d2d` from a second headless d2d inside the container (throwaway HOME under `/tmp`, `--no-save`, 30 s timeout), because the live control socket admits one client (`err busy`) and the view tap refuses `caps`. On devp30t (sorc, before) it lists the vault names and no `cube.make` (V).

Baseline at 01:08 EST (V `check.sh`): all six healthy on devp30t, restarts 0, 0 ERROR, save check valid.

## Per container

Not started: no safety copy, no recreate, no lock taken. An autodeploy run (`5c25e9d74e2a`) was moving the followers' releases during step 0 (canary, sorc, necro at 00:50 to 01:12 EST, V `deploys.log`); that is its own, not this card's. A `capsbox.sh` run on sorc (devp30t) left nothing behind (V `ps` and `/tmp` in the container).

## Rollback (per container)

`<dir>/up.sh d2dbot:devp30t` (canary: `~/play-build-20261108/recreate-current.sh d2dbot:devp30t`). The hero is in the named volume; `~/d2play-rescue3-*` hold the pre-recreate saves.
