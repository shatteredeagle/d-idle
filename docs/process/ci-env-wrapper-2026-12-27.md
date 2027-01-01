# CI-equivalent env wrapper (card ciwrap, 2026-12-27)

> status: current. Fable CI review item M3 (docs/process/ci-timing-breakdown-2026-12-27.md).

Problem: the merge gate runs `go test` with no game tables. A test that needs tables and does not skip passes on a dev host that has them and fails at the gate about ten minutes into the queue (red main 2026-12-25, tslogweapon and tslogminute).

## What ships

`tools/ci-env.sh` runs a command in the gate's environment:

    tools/ci-env.sh go test -short -count=1 -p 1 ./internal/gear/...
    . tools/ci-env.sh; labrun HOST -- "${CI_ENV[@]}" nice -n 19 go test ...   # source mode, argv prefix

It sets (V: read from the private gate wrapper and tools/prequeue.sh): `D2_DATA_DIR` unset; `D2_MPQ_DIR` a nonexistent path (a real `/tmp/d2mpq` on a dev host would run table tests that CI skips); `D2_TABLES_DIR` an empty temp dir, removed afterwards; the exit code is passed through; `-skip=^TestFloorsReport$` is appended to `GOFLAGS`. Nothing host-specific or secret. `ci.yml` itself sets none of these (GitHub CI simply has no tables), so the wrapper reproduces the gate, not a workflow `env:`.

`tools/preflight-local.sh` runs the sentinel packages through it. `tools/ci-env_test.sh` checks the env, the temp dir cleanup, the exit code and that the snippet equals `GATE_CI_SNIP` in `tools/prequeue.sh`.

Agents: wrap per-package test runs with `tools/ci-env.sh` (rules-short.md is not in this card's owns; the coordinator can add the one line).

## Relation to the private gate-ci-env.sh

The ops repo's `gate-ci-env.sh` is the gate's own copy and stays the authority. The snippet text is the same in three places (that file, `tools/prequeue.sh`, `tools/ci-env.sh`); change all three together. `tools/prequeue_test.sh` already compares the first two when the ops checkout exists.

## Debt for the hero/bot lane (not fixed here)

`internal/power` `TestFloorsReport` skips only on an EMPTY `D2_MPQ_DIR` and fails on any other value, so the wrapper skips it by name. The test should stat `d2data.mpq` like the other table tests and skip when it is absent; then drop `-skip` from all three snippets. Owner: hero/bot lane, new card.
