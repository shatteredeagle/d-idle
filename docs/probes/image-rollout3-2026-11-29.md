# Sandbox image rollout 3: the integrate-20261129 fork line, 2026-11-29

> status: IN PROGRESS (agent/imgroll3, card imgroll3, TASK-1213). Owner approval 2026-11-28 ("yes when you see fit") to switch the sandboxes' d2d to the new fork line. Template: [image-rollout2-2026-11-28.md](image-rollout2-2026-11-28.md). Binary: [fork-integration-2026-11-29.md](fork-integration-2026-11-29.md). Tags: V = verified by a command on the worker host (said which), S = read in a doc, U = unverified.

## Step 0: the rebase round's open checks on the binary (V)

Binary `~/d2d-lab/fork/bin/d2d.integrate-20261129-1475e4828` on the worker host, sha256 `761793e3c5dda3b1...` (V `sha256sum`), fork branch `didle/integrate-20261129` tip `1475e4828`.

| Check | How | Result |
|---|---|---|
| Upstream ctest | `ninja` (all 1392 targets, nice 19) then `ctest -j8 --timeout 600` in the integration build dir (`D2D_BUILD_TESTS=ON`, 657 tests), under `tools/agentrun.sh` | PENDING |
| Bot real-d2d suite | `D2D_AGENT=imgroll3 tools/d2dslot.sh run -- realtest.sh`: the binary headless in slot 0 (`--item-verbs --vault-verbs --vault-pay --no-save`, private XDG dirs), then the `go test -c` binaries of `internal/d2dctl`, `d2dinput`, `d2dsrc`, `d2dworld` from main `a1c727c55` with `D2D_SOCK` set | PASS: `d2dctl` TestRealD2D, `d2dinput` TestRealD2D, `d2dsrc` TestRealD2D, `d2dworld` TestLive (all rc 0) |
| Proving Ground fight row | `PG_D2D_BIN=<binary> tools/provingground/run.sh -id combat.point-spell-hits -class Sorceress -seed 11 -parallel 1` (lockstep, nice 19, hidden slot, main `a1c727c55`) | GREEN (`[CHEATED setup]`, mechanics only) |
| Proving Ground vendor row | same, `-id town.resupply -class Paladin -seed 11` | GREEN: three `shop: bought` lines (`path: verb`: 2 x Minor Healing Potion, Tome of Town Portal), asserts `3 x hp1`, `1 x tbk`, `writes after start: 0`, 0 ERROR lines |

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

PENDING

## Rollback (per container)

`<dir>/up.sh d2dbot:devp30t` (canary: `~/play-build-20261108/recreate-current.sh d2dbot:devp30t`). The hero is in the named volume; `~/d2play-rescue3-*` hold the pre-recreate saves.
