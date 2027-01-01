# tools/prequeue.sh: what the queue and CI catch, before you report done

Run from your own worktree with the work committed: `tools/prequeue.sh` (card prequeue, TASK-75924). It supersedes the ad-hoc
"go test under the CI env" command; it calls `tools/preflight-local.sh` for the preflight set and adds what that does not cover.
Exit 0 and the last line `prequeue: clean`, or exit 1 and `prequeue: FAILED (steps ...)`. Every step prints its wall time. Everything
runs at nice 19. Go runs through `tools/agentrun.sh` only if you start prequeue through it (do that: `tools/agentrun.sh <you> -- tools/prequeue.sh`).

## Steps
| step | what | where |
|---|---|---|
| preflight | `tools/preflight-local.sh` (owns, cardstate, leakcheck, hygiene, windows-check, gofmt, setup golden, release dry run); its own sentinel and shell-test parts are skipped (`PREFLIGHT_SKIP`) because the next steps do them better. A warning names a run over 540 s (the queue's budget is 600 s; look at the load line) | this machine |
| go | `go vet` and `go test -short -count=1` of the packages the diff touches plus every package that imports one (transitively, tests included; one `go list`, no compile), then the sentinel tests | `--host` (default when `labrun` exists), `--cloud`, or `--local` |
| tooltests | the changed tool tests: a changed `*_test.sh`, `test_*.sh`, `test_*.py`, `*_test.py`, or the one next to a changed script (`tools/x.sh` -> `tools/x_test.sh`); `shellcheck` on PATH as in the preflight | this machine |
| prove | only with `--prove` (below) | like go |

All `go` commands run under the merge gate's CI-equivalent env: `D2_DATA_DIR` unset, `D2_MPQ_DIR` pointing nowhere, `D2_TABLES_DIR` an
empty temp dir, `GOFLAGS=-skip=^TestFloorsReport$` (drop it with the ops gate wrapper once card floorsskip lands). The snippet is an inline
copy of `GATE_CI_SNIP` in the ops repo's `tools/gate-ci-env.sh` (the ops file is not in the public tree and the snippet must be a
string that runs on the remote machine); `tools/prequeue_test.sh` fails when the two differ and the ops checkout is found (`D2_OPS_DIR`).

### Sentinel tests (chosen from the diff)
- Go, data or knobs changed: every row of `tools/preflight-sentinels.txt` whose package is not already tested above (the cross-package
  consistency tests that failed the queue's whole-repo run most often, incl. `TestTiersCoverEveryScenario`, `TestProductionTypesSatisfyTheRunnersOptionalInterfaces`, `TestPortalCopyInStep`). Unlike the preflight's own sentinel step these run under the CI env.
- Scenario, row or plan data (`tools/provingground/`, `data/seeds/`, `internal/scenario/`, `cmd/d2scenario/`, `internal/plandata/`, `internal/combat/classdata/`; a tiers.json row is the doorbarb miss): the `internal/scenario` and `cmd/d2scenario` tests, `d2scenario validate`, `setup-golden`, `smoke`, and the Proving Ground shell tests.
- Knobs or env files (`internal/env/`, `release/`, `cmd/effcfg/`, `docs/knobs.md`, `internal/resource/`, `data/darklaunch`): `tools/knobdump` (docs/knobs.md matches the tables) and `internal/effcfg` tests, `effcfg --app --check`. The gates.json pin (`cfgpin_check.sh`), the dark-launch cap and the knob budget are in the preflight's hygiene step.
- An interface added in the diff, or a change under `internal/bot/`, `internal/combat/`, `cmd/d2bot/`: the wiring slice of `tools/ci/gowhole-early.sh` (vet plus the Wiring, Satisf, Adapter and Production tests).

### Where Go runs, the cap, cost
- This box has 4 GB: `--local` refuses above `--cap` packages (default 30, `PREQUEUE_PKG_CAP`) and prints the way out. A whole-repo `go test ./...` is never built: the package list is explicit. If you ever add `./...` on the host, `BLDR_ALLOW_WHOLE=1` must sit INSIDE the `sh -c` string the host runs, not in front of `labrun`.
- `--host` is `labrun $D2_LABRUN_HOST -- ...` (go -p 4). `--cloud` is `labrun cloud --type c7i.4xlarge -- ...` (go -p 8; `PREQUEUE_CLOUD_TYPE`), about 4 cents per run against the owner's monthly cap of 20 USD, so it is explicit opt-in and never chosen for you; no fallback when the cloud refuses (read the `labrun: cloud:` line, then use `--host`).
- Independent steps run in parallel when Go runs remotely and one after the other with `--local`.

### Process-count guard (tool tests)
Each test runs with a unique `PREQUEUE_TOKEN` in its environment. Before and after, the user's process count is printed; the step FAILS when a live process still carries the token after the test ended (a leaked sidecar, a `sleep &`, a daemonised helper; found through `/proc/*/environ`, so other agents' processes never count), when the count grew over `PREQUEUE_PROC_SLACK` (default 20, catches a leaker that scrubs its env; the drain-test leak was 3,200 strays), or, without `/proc`, when the count grew at all. A plain "count grew" check would fail on every busy shared box, hence the token.
REFUSED without running: a test whose text starts sidecars (`agentrun ... &`, `setsid ... &`, `nohup`, `wire.sh`, `pprof_sidecar`) and shows no cleanup (`SIDECAR=0`, `agentreap`, a `trap` that kills or reaps, or a `wait`). It is a static text check, a heuristic: a test it refuses may be fine, add the cleanup or the `SIDECAR=0` line that makes the intent visible.

### --prove (behaviour cards)
For a card that changes behaviour, `tools/prequeue.sh --prove` checks that the test files the branch changed FAIL on the base and PASS on the branch. No `git stash`: a throwaway worktree of the merge base, only the branch's changed `*_test.go` (and test scripts) copied over it, only the Test functions the branch added run there (the whole package when it only edited bodies), the worktree is removed at the end. It prints `proof: fail-before/pass-after` only when every changed test file fails on the base and passes on the branch, else `proof: NOT PROVEN` with which side failed (a test that is already green on the base proves nothing). With no changed test file it prints `proof: n/a`. Put the line in the card's `result:`.

## Flags
`--base REF` (default origin/main), `--no-fetch`, `--local | --host | --cloud`, `--prove`, `--no-preflight` (only for a worktree without cards), `--plan` (print what would run), `--cap N`.

## What it does not cover
The merge queue's whole-repo race run and flake retries, the Windows and macOS CI jobs (the preflight only compiles for Windows), CodeRabbit, live games, tests that need the game tables (CI has none, so none run), anything outside `go list ./...` (the Dart UI). A package whose only link to your change is a data file outside `internal/`, `cmd/`, `tools/` is found only through the sentinels. Running clean here is not the queue's verdict; it removes the failures the queue has actually shown.
