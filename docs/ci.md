# CI (GitHub Actions)

> status: current, rewritten 2026-12-27 (card cidocsrefresh, TASK-76018) against `.github/workflows/` on main at `7cb055303e` (after the cifast patch and the hosted macos-15 `ui-mac`). Tags: V = read in the named file and line of that commit, or read from a named doc; U = not verified. The earlier self-hosted forge workflow and its runner are gone from this repo (they live in the private ops repo); the old failure history is in [ci-failures-2026-12-05](process/ci-failures-2026-12-05.md) and the timing and failure data in [ci-timing-breakdown-2026-12-27](process/ci-timing-breakdown-2026-12-27.md). Run times below are the medians measured BEFORE cifast (V, that doc); the cifast expectations are U until measured (see the last section of [cifast](process/cifast-2026-12-27.md)).

## Where it runs
- Public repo, GitHub-hosted runners only (`ubuntu-latest`, `windows-latest`, `macos-15`); no secret beyond `GITHUB_TOKEN`, plus `DISCORD_PROGRESS_WEBHOOK` in `notify-failure` only (V: `ci.yml:1,241-265`).
- CI is NOT on the merge critical path: the merge queue gates on the worker host and pushes to main directly; CI judges main after the push, and the queue reads main's `ci` workflow result (see "How a red is handled"; V: [queuespeed.md](process/queuespeed.md) point 2). No GitHub required status check exists on main (V: [ci-timing-breakdown section 5](process/ci-timing-breakdown-2026-12-27.md)); none should be added while the queue pushes directly (U, Fable review L2).

## The workflows
| file | trigger | what it is |
|---|---|---|
| `ci.yml` | push to `main`, tags `v*`, every pull request, `workflow_dispatch` (V: `ci.yml:8-18`) | the CI below; other branch pushes do not trigger it |
| `ci-nightly.yml` | cron `37 7 * * *` and manual (V: `ci-nightly.yml:5-8`) | one full hygiene run (below) |
| `hygiene-baseline.yml` | push to main, cron `17 6 * * *`, manual (V: `hygiene-baseline.yml:6-11`) | warn-only compare with the committed backlog hygiene baseline; not a gate, never holds the queue (V: header lines 1-4) |
| `pr-review.yml` | pull request (V: `pr-review.yml:5-6`) | advisory review comment for owner PRs from this repo; needs `ANTHROPIC_API_KEY`; never blocks (V: header) |
| `didle-release.yml` | tags `didle-v*`, manual (V: `didle-release.yml:16-19`) | the stand-alone release line ("Release builds") |
| `app-release.yml`, `tester-image.yml`, `desktop-app.yml`, `didle-mac-bundle.yml` | manual only (V: header comments) | inert or hand-run; not part of CI |

## ci.yml: concurrency
- `concurrency.group` is `ci-<sha>` on main and `ci-<ref>` elsewhere; `cancel-in-progress` is true only off main (V: `ci.yml:20-23`, cifast H1). A push to main never waits for or cancels another main run, so every head gets a verdict. Before H1 a serialising group made a main run wait a median 5.2 min (max 16.8) and 12 of 30 heads were cancelled unseen (V: breakdown doc section 1). A burst of pushes now runs in parallel (U: the plan's runner concurrency limit). A PR or branch push still cancels its own older run.

## Jobs: what each guards, and how long it took
Times are the pre-cifast medians from the breakdown doc (V there) unless marked U.

| job | guards | runs when | time |
|---|---|---|---|
| `checks` | the leak scan (`go run ./cmd/leakcheck -mode fail`), `tools/ci/check.sh --hygiene-only` (ownscheck, contracts, backlog, docs hygiene, forbidden and big files; the checker self-tests and generators env matrix when their paths change), the ui job wiring test, gofmt of every Go file, `go vet ./cmd/leakcheck` (V: `ci.yml:29-55`) | always | median 404 s, hygiene 281 s of it; job timeout 10 min (V: `ci.yml:31`) |
| `test` | `tools/ci/check.sh --go-only` (gofmt and `go vet ./...`), `PAR=2 tools/ci/test.sh` (`go test -short -p 2 ./...` minus `tools/ci/flaky.txt`, each quarantined test retried once; no game data, tests that need tables skip), `tools/ci/scripts.sh` (`bash -n` on every tracked `.sh`, `winereap_test.sh`, `container-checklist.sh`, `packaging/release.sh --dry-run`) (V: `ci.yml:90-125`) | the three heavy steps only when the diff has a path outside `docs/`, `backlog/`, `ui/`, `experiments/`, top-level `*.md`, `.github/ISSUE*`, `tools/{emu,spec,backlog,shims,floors}/`; dispatch or an unknown base counts as code (V: `ci.yml:102-116`) | code runs: Gate 339 s before H2 (U now: about the vet time), Tests 443 s, Scripts 109 s; docs-only runs about 27 s; timeout 30 min |
| `changes` | scope outputs `ui` (does the diff touch a ui-lane path of `tools/lanes/lanes.tsv`, via `tools/ci/ui-gates.sh --touches-ui`) and `go` (any `.go`, `go.mod`, `go.sum`, `.github/`, `tools/ci/`, `packaging/`); unsure is true (V: `ci.yml:151-189`) | always | median 20 s |
| `crossbuild` | `tools/ci/crossbuild.sh`: vet and build matrix, CGO off (V: `ci.yml:57-69`) | only when `changes.go` is true (H7, V: `ci.yml:58-59`) | median 205 s; timeout 15 min |
| `test-windows` | unit tests of `internal/didleupdate` and `cmd/didlebundle` on Windows (V: `ci.yml:73-88`) | only when `changes.go` is true (V: `ci.yml:74-75`) | median 156 s; timeout 20 min |
| `area-tests` | per closed area of `tools/areas/rules.tsv` that the diff touches: the area's `go vet` and short tests without game tables (`tools/areas/ci.sh`); NON-BLOCKING (`continue-on-error`, nothing needs it, `notify-failure` does not watch it) (V: `ci.yml:127-147`) | always | median 30 s; timeout 10 min |
| `ui` | Flutter gates (`tools/ci/ui-gates.sh`: `pub get --enforce-lockfile`, format, analyze, test with the Linux goldens, `GOLDEN_STRICT=1`) on the SDK cloned at the tag in `ui/.flutter-version`; NON-BLOCKING (`continue-on-error`) (V: `ci.yml:193-208`) | only when `changes.ui` is true (job-level `if`, never an `on.paths` filter: a skipped workflow leaves a required check pending) | 139 s, ran once in 30 runs |
| `release` | on a `v*` tag, after `checks` and `test`: `packaging/release.sh`, `gh release create` with the tarball and sha256, and a workflow artifact (V: `ci.yml:210-236`) | tag `v*` only | n/a |
| `notify-failure` | posts a failed non-PR run (or the `feed_test` dispatch) to the progress feed; needs `checks` and `test` only (V: `ci.yml:241-265`) | on failure | seconds |

Notes
- A skipped job counts as success. `release` and `notify-failure` need only `checks` and `test`, so nothing waits on `crossbuild`, `test-windows`, `ui` or `area-tests` (V: `ci.yml:211,242`). Promotion rule for `ui` (owner note 2026-12-14): required after 20 consecutive green `ui` runs on main over at least 7 days with no red or cancelled run between; that is card `uici-required` (TASK-74504), not done.
- Every checkout step has `timeout-minutes: 3` except `release` and `ui` (V: `ci.yml:34,63,82,95,136,159` against `200,217`); `fetch-depth: 0` checkouts use `filter: blob:none` except in `release` (H5, V: `ci.yml:37,98,139,162,219`). Two hung checkouts (650 s and 858 s) cost 15 min each and ended `cancelled` on 12-27 (V: breakdown section 2).
- Hygiene scope on main (H3): `checks` passes `PG_BASE`, the head before the push (V: `ci.yml:46`). `tools/ci/checkscope.py` then judges a main push by its diff like a branch: light (no self-tests, no env matrix) unless a changed path is under `tools/`, `data/seeds/`, `data/heroes/`, `data/darklaunch`, `internal/plandata/`, `ui/tools/`, `.github/` or `lanes/`; main with no base, or `FULL_CHECKS=1`, stays full (V: `checkscope.py:10-12,21,63-65`). `PG_BASE` also feeds the Proving Ground smoke in the hygiene body (V: `ci.yml:46` comment, `check.sh:178-179`). The `drift.py` report is out of `check.sh` by default; `DRIFT=1` turns it on (V: `check.sh:83-84`).
- `ci-nightly.yml` covers what the light scope skips: job `full-hygiene`, `FULL_CHECKS=1 DRIFT=1 tools/ci/check.sh --hygiene-only`, timeout 20 min (V: `ci-nightly.yml:14-30`). A red there shows only on the Actions page; nothing reads it (V: its header). U: not yet seen green on its schedule.
- Leakcheck (card leakimpl, TASK-76025; the workflow side waits for the owner to apply two patches, `docs/process/leakimpl-2026-12-27.md`): after both patches, push and PR CI scan only the files changed against the base (`tools/ci/leakscope.sh`, then `leakcheck -base`) and scan FULL when a rule input changed (`cmd/leakcheck/`, the allow list, the manifest, `release/*.json`, `.github/`, `go.mod`) or the base is unknown; `ci-nightly.yml` runs the full scan every day; the queue must run the full scan on every merge, which needs `MERGE_FULL_EVERY=1` in the worker settings (V: today the queue is incremental with every 10th merge full, `merge_scan.sh` in the ops repo; see the doc). Until the patches are applied `checks` still scans everything (V: `ci.yml`).
- Hygiene now runs once per run, in `checks`: `test` runs `--go-only` (H2, V: `ci.yml:117-119`, `check.sh:3-5,18`).

## What the merge-queue gate repeats and what only CI does
Full table: [ci-timing-breakdown section 4](process/ci-timing-breakdown-2026-12-27.md) (V there, from the queue scripts; the queue lives in the private ops repo).
- Repeated by the queue gate on the worker host: leakcheck (incremental), hygiene on the merged tree plus `final-hygiene`, the Windows build gate, gofmt, `go vet` and `go test -short` (whole or scoped), `go-race` for touched packages, and `go-build`. An agent runs the earlier set through `tools/preflight-local.sh`.
- Only CI: the full leakcheck on every run, the Windows unit tests, the cross-build matrix, `scripts.sh` (shell tests, release dry run), the area tests and the ui gates.
- Hygiene could run up to five times per change (preflight, gate, `final-hygiene`, `checks`, the `test` Gate before H2). The merge-side runs are skipped for a tree that preflight marked, `MERGE_PF_CACHE=1`, which is set in the worker settings (V: Fable review, 2026-12-27; the breakdown doc's "skip is off" is stale).
- Where the gate-equivalent env lives: the ops script `tools/gate-ci-env.sh`, sourced by `merge.sh` (card mergeqtables), runs the Go test gates the way CI does, without game tables. A test that panics without tables now fails at the gate, not only in CI (V: Fable review; the last such red on main was 2026-12-26, none in 300 runs since). The breakdown doc's "the queue cannot see group A" is stale for the same reason.

## How a red is handled
- The queue holds ALL items while the newest `ci` run of origin/main is red; a fix is itself queued, so it is held too. A red expires when a later green head of main contains the red head. Only the `ci` workflow counts (`MERGEQ_CI_WORKFLOWS`); another workflow red is a warning line, no hold (V: [queuespeed.md](process/queuespeed.md) points 1 and 2; the hold and its deadlocks: [red-main-prevention-2026-12-11](process/red-main-prevention-2026-12-11.md)). With H1 every head has its own run, so a red names its own commit (V: `ci.yml:21-23`).
- The queue's own rerun covers `failure` and `timed_out` only (S: cifast H5). A run `cancelled` by a hung checkout is not re-run by it: use `tools/ci/rerun-cancelled.sh [--apply] [--limit N]`, which lists (default) or re-runs cancelled main runs that had jobs and have no newer success, and leaves jobless supersession cancels alone (V: `rerun-cancelled.sh:1-8`). It is not wired into any workflow (V: same header).
- Known flake classes: tests that need game tables and do not skip (closed at the gate, above); the wall-clock `TestHeartbeatAdvances` in `cmd/didlebundle` (V: cifast, last section; fix card hbflake, TASK-75997). Rerun the failed job first (`gh run rerun <id> --failed`), then read the log.
- A failed main or tag run posts to the progress feed through `notify-failure` (V: `ci.yml:238-265`).

## Release builds
- `ci.yml` `release` is the `v*` tag path above. The Windows and Mac bundle line is `didle-release.yml` on tags `didle-v*`; inert until the repository variable `DIDLE_RELEASE_ENABLED=true` (V: `didle-release.yml:3-5,982`).
- The Mac window job `ui-mac` builds on the hosted `macos-15` runner like `mac`, `mac-sign` and `ffmpeg-mac` (V: `didle-release.yml:99,312,985,1059`; card ghmac, [ghmac doc](process/ghmac-ui-mac-2026-12-27.md)). It is `continue-on-error`, timeout 45 min, and runs when `DIDLE_RELEASE_ENABLED` is true and either `DIDLE_UI_MAC` is true or (`DIDLE_UI_PACK` and (`DIDLE_MAC_ENABLED` or the manual `mac` input)) (V: `didle-release.yml:982-986`). It no longer needs the self-hosted lab runner; U: the 0.1.11 checklist text may still say it does, trust the workflow.
- Cut procedure and owner steps: [cut-0.1.11-checklist](process/cut-0.1.11-checklist.md).
- U: a hosted `ui-mac` run has not happened yet (cold pub cache, time unknown).

## Run the same locally
```sh
go run ./cmd/leakcheck -mode fail && gofmt -l $(git ls-files '*.go') && go vet ./cmd/leakcheck && tools/ci/check.sh --hygiene-only   # checks
tools/ci/check.sh --go-only && PAR=2 tools/ci/test.sh && tools/ci/scripts.sh                                                     # test
FULL_CHECKS=1 DRIFT=1 tools/ci/check.sh --hygiene-only                                                                          # nightly
```
On the small box do not run the `test` commands; use `labrun` to the worker host from inside the worktree. `tools/preflight-local.sh` is the queue's own preflight set. Game tables are absent in CI: tests that need them must skip (V: `ci.yml:120`).

## Read results
`gh run list --workflow ci.yml --branch main --limit 10`; per job times `gh run view <id> --json jobs --jq '.jobs[]|[.name,.startedAt,.completedAt]'`; a failure log `gh run view <id> --log-failed`. A red `checks` is a leak, hygiene or format problem; a red `test` shows its failing step.
