# Sandbox image rollout 3: the integrate-20261129 fork line, 2026-11-29

> status: DONE 2026-11-29 07:25 EST (agent/imgroll3-cont2, card imgroll3, TASK-1213): round 2 below rebuilt the integration d2d in the linux build container (`d2d.integrate-20261129-1475e482-linuxbuild`), made `d2dbot:devp30v`, passed the new step-0 checks inside the image and moved all six sandboxes to it one at a time, each clean after a 30-minute watch, no rollback. Round 1 (above round 2) stopped at the first sandbox on `d2dbot:devp30u` (`GLIBC_2.44` not found, host-built d2d) and rolled sorc back to devp30t. Owner approval 2026-11-28 to switch the sandboxes' d2d to the new fork line. Template: [image-rollout2-2026-11-28.md](image-rollout2-2026-11-28.md). Binary: [fork-integration-2026-11-29.md](fork-integration-2026-11-29.md). Tags: V = verified by a command on the worker host (said which), S = read in a doc, U = unverified.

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

Result: all six fail on the pure base with the same messages, so they are upstream baseline failures (or a baseline flake, `paygold_d2d`), not regressions of our patches. The rollout continued (and then stopped at the first sandbox, below).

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

| Container | Old image | Recreated (UTC) | Rescue copy | Result |
|---|---|---|---|---|
| d2play-20261128-sorc | devp30t | 06:38:20 (`~/play-20261128-sorc/up.sh d2dbot:devp30u` under the autodeploy lock) | `~/d2play-rescue3-sorc-20261129T063815Z` (live `Sorbox.d2s`, newest savebackup set, `tuning.json`, `didle/state.json`; save check valid) | REGRESSION, ROLLED BACK (V): the container came up `starting`, and every d2d launch ended `d2denv: d2d exited during startup` (supervise restarts 1, 2, 3 at 06:38:21, :27, :38); `d2d.out` says `/opt/d2d/d2d: libm.so.6: version GLIBC_2.44 not found` and `libstdc++.so.6: version GLIBCXX_3.4.36 not found`. The image's base has glibc 2.43 (Ubuntu `2.43-2ubuntu2.4`, V `docker run --rm d2dbot:devp30t ldd --version`); `objdump -T` of `d2d.integrate-20261129-1475e4828` needs up to `GLIBC_2.44`. Earlier sandbox d2d files carry a `-linuxbuild` suffix (built in the build container by the ops `tools/build-fork.sh`); this one was built on the host. Rolled back at 06:38:50 with `up.sh d2dbot:devp30t` under the lock: healthy, restarts 0, shim `07553152`, d2d `4be8fb23`, `boot.pid` `7 22570107`, release `0.0.261129060606` unchanged, clvl 11 xp 85310, 0 ERROR since, save check valid, savebackup 06:38:53 |
| d2play-20261128-necro, -pal2, -pal19, d2play-20261108, d2play-20261125q | devp30t | not recreated | none | untouched (stop at the first regression) |

The bot never ran a game on devp30u (d2d did not start), so the save was not written by it; one ERROR line before the recreate (`failsafe: paused`, quest board step at clvl 11, 06:37:28) is the devp30t bot's, not the image's.

What the image needs: the same d2d source built with the linux build container (the `-linuxbuild` route of `tools/build-fork.sh` in the ops repo), a new tag (not `devp30u` again), and the image rebuilt with that file; then this procedure from the first follower. Note for step 0 next time: the real-d2d suite and the Proving Ground rows ran the binary on the host, where glibc 2.44 exists, so they could not catch this; a `docker run --rm --entrypoint /opt/d2d/d2d <image> --version` of the new image would have.

## Round 2: the linux-build binary and `d2dbot:devp30v` (agent imgroll3c, 2026-11-29)

### Build (V)

| Item | Value |
|---|---|
| d2d | `bin/d2d.integrate-20261129-1475e482-linuxbuild` under the fork directory, sha256 `eaba5280edd892c0...`, 18781680 bytes, provenance `.txt` next to it. Built by `tools/ops.sh run build-fork.sh integrate-20261129` (the ops script, in the linux build container, 306 s, rc 0) from a local alias branch `integrate-20261129` at `1475e4828` (the script names files after the branch, and a `/` in `didle/integrate-20261129` would make a directory); the alias was deleted after the build. `build-fork.sh` takes 8 hash characters, so the name says `1475e482`. Highest symbol versions `GLIBC_2.38` (V `objdump -T`), below the image's 2.43 |
| Source | bot-repo `origin/main` `3ce3a181e`, tree from `git archive` |
| Command | `tools/dev-update-host.sh --url http://127.0.0.1:18899 --image d2dbot:devp30v --d2d <that d2d> --src <tree> --stamp 3ce3a18` (nice 19, legacy builder, 22 s) |
| Image | `d2dbot:devp30v`, id `89dc2dfa5b36`; `/opt/d2d/d2d` `eaba5280...`, `/opt/didle/boot` `07553152...` (the same shim as devp30t and devp30u) (V `docker run --rm --entrypoint sha256sum`) |
| Kept | `d2dbot:devp30u` (the failed one), `devp30t` (rollback), `devp30s`, `devp30` untouched |

### Step 0 on the image (V)

| Check | How | Result |
|---|---|---|
| d2d starts in the image | `docker run --rm --entrypoint /opt/d2d/d2d d2dbot:devp30v --version`; `ldd /opt/d2d/d2d` in the image | PASS: version banner printed (built 06:43:14Z), no `not found` from `ldd`. The exit code is 109 with `--version` not an accepted flag: the devp30t d2d prints the same line, so the banner is the test, not the code |
| 60 s headless run | throwaway `docker run --rm --network none --cpus 1 --memory 2g` of the image, `/game` read-only, tmp HOME and XDG dirs, `--headless --no-video --no-save --start-screen ingame --item-verbs --vault-verbs --vault-pay`, `timeout 60`, under `tools/agentrun.sh` | PASS: d2d ran the whole 60 s (exit 124 from `timeout`), 72 log lines, 0 lines matching glibc, not found, error, fatal or segfault, `alive: 299 frames/5s` to the end |
| `caps` | `capsq caps` on that run's control socket | PASS: lists `cube.make`, `item.vault`, `vault.stats`, `vault.paygold`, `vault.creditgold` |
| Bot real-d2d suite | `D2D_AGENT=imgroll3c tools/d2dslot.sh run -- realtest.sh`, the new binary headless in slot 0 on the host, `go test -c` binaries of `internal/d2dctl`, `d2dinput`, `d2dsrc`, `d2dworld` built from main `3ce3a181e` | PASS: all four rc 0 (`TestRealD2D` x 3, `TestLive`) |

### Per container (round 2)

Same method as above (`check.sh`, `prep.sh` safety copy to `~/d2play-rescue4-<name>-<ts>/`, recreate under `flock ~/.cache/d2-mergeq/autodeploy.lock`, checks at about 2, 10, 20 and 30 minutes). The autodeploy timer ran back to back this night (a run of about 45 minutes, then about 10 minutes idle), so each recreate waited for the lock, and the follower deploys of those runs landed inside some watches (a new release, same image; `rel` changes in the rows below). From necro on, `roll4.sh` takes the safety copy inside the lock, right before the recreate.

| Container | Recreated (UTC) | Rescue copy | Result |
|---|---|---|---|
| d2play-20261128-sorc | 07:25:04 (`~/play-20261128-sorc/up.sh d2dbot:devp30v`, after 34 min waiting for the lock) | `~/d2play-rescue4-sorc-20261129T065042Z` (taken at 06:50, before the wait; save check valid) | CLEAN at 30 min (V `check.sh` at 07:26, 07:34, 07:44, 07:55): shim `07553152`, d2d `eaba5280`, restarts 0, `boot.pid` `6 22847541`, 0 SAVE FAILED, 0 docker ERROR, save check valid, savebackups 07:26, 07:32, 07:39, 07:50, status answering; release `0.0.261129065824`, then `0.0.261129075023` from the autodeploy follower deploy at about 07:50. clvl 12, xp 90715 -> 91221: slow, because the hero is broke (gold 20 in the 06:50 rescue copy, 22 now, stash 0) and farms gold in the Blood Moor (`needs_gold_farm`, zombies at 1 xp). One `bot.log` ERROR, `failsafe: paused` (quest board step, no eligible leveling area for level 12) at 07:40: the same failsafe the devp30t bot hit at 06:37 (clvl 11) before any recreate, so it is the bot's economy state, not the image; it resumed and kept fighting |
| d2play-20261128-necro | 08:17:09 (`~/play-20261128-necro/up.sh d2dbot:devp30v`, lock taken 08:17:01) | `~/d2play-rescue4-necro-20261129T081703Z` (save check valid) | CLEAN at 30 min (V `check.sh` at 08:19, 08:27, 08:37, 08:47): shim `07553152`, d2d `eaba5280`, restarts 0, `boot.pid` `7 23160097`, release `0.0.261129075540` unchanged, clvl 12, xp 92591 -> 95252, 0 ERROR, 0 SAVE FAILED, save check valid, savebackups 08:17, 08:27, 08:47 (none between 08:27 and 08:47: no town visit; the bot's `minute` lines show it fighting in area 3 with xp rising), status answering |
| d2play-20261128-pal2 | 09:09:24 (`~/play-20261128-pal2/up.sh d2dbot:devp30v`) | `~/d2play-rescue4-pal2-20261129T090915Z` (taken inside the lock, save check valid) | CLEAN at 30 min (V `check.sh` at 09:11, 09:19, 09:29, 09:39): shim `07553152`, d2d `eaba5280`, restarts 0, `boot.pid` `7 23473517`, release `0.0.261129085313` unchanged, clvl 13, xp 119550 -> 120010 in the save (120753 in the bot's 09:39 `minute` line, 30 `minute` lines in the window, area 4), 0 ERROR, 0 SAVE FAILED, save check valid, savebackups 09:09, 09:24, status answering |
| d2play-20261128-pal19 | 10:01:39 (`~/play-20261128-pal19/up.sh d2dbot:devp30v`) | `~/d2play-rescue4-pal19-20261129T100128Z` (save check valid) | CLEAN at 30 min (V `check.sh` at 10:03, 10:11, 10:21, 10:31): shim `07553152`, d2d `eaba5280`, restarts 0, `boot.pid` `7 23787009`, release `0.0.261129095047` unchanged, clvl 20, xp 578281 -> 579587, 0 ERROR, 0 SAVE FAILED, save check valid (its current release has the verb), savebackups 10:01, 10:17, 10:24, `.bak` rotating, status answering |
| d2play-20261108 (canary) | 10:53:23 (`~/play-build-20261108/recreate-current.sh d2dbot:devp30v`) | `~/d2play-rescue4-canary-20261129T105313Z` (save check valid) | CLEAN at 30 min (V `check.sh` at 10:55, 11:03, 11:13, 11:23): shim `07553152`, d2d `eaba5280`, restarts 0, `boot.pid` `7 24097427`, clvl 20, xp 577218 -> 578636, 0 ERROR, 0 SAVE FAILED, save check valid, savebackups 10:53, 11:12, 11:13, status answering. Release `0.0.261129101130`, then the autodeploy deploy at 11:13:36 (`UPDATED ... -> 0.0.261129111316 in 20s`, V `deploys.log`) on the new image |
| d2play-20261125q (Questy) | 11:55:22 (`~/play-q-20261125/up.sh d2dbot:devp30v`) | `~/d2play-rescue4-questy-20261129T115514Z` (save check valid) | CLEAN at 30 min (V `check.sh` at 11:57, 12:05, 12:15, 12:25): shim `07553152`, d2d `eaba5280`, restarts 0, `boot.pid` `7 24469320`, release `0.0.261129114952` unchanged, clvl 17, xp 286146 -> 295307, 0 ERROR, 0 SAVE FAILED, save check valid, savebackups 11:55, 12:17 (none from 11:55 to 12:15: one long run in area 10; its `minute` lines show xp rising from 287794 to 295689 in that span), status answering |

After all six: `capsbox.sh d2play-20261128-sorc` (a second headless d2d of the container's own `/opt/d2d/d2d`, throwaway HOME, `--no-save`, 30 s) lists `cube.make`, `item.vault`, `vault.stats`, `vault.paygold`, `vault.creditgold` (V, 10:55 UTC; nothing left in the container afterwards). Ops branch `agent/imgroll3b` sets the `tools/play-sandbox/new.sh` default image to `d2dbot:devp30v`.

Rollback for round 2: `<dir>/up.sh d2dbot:devp30t` (canary: `~/play-build-20261108/recreate-current.sh d2dbot:devp30t`); `~/d2play-rescue4-*` hold the pre-recreate saves.

## Rollback (per container)

`<dir>/up.sh d2dbot:devp30t` (canary: `~/play-build-20261108/recreate-current.sh d2dbot:devp30t`). The hero is in the named volume; `~/d2play-rescue3-*` hold the pre-recreate saves.
