# CI timing, failure and queue breakdown, 2026-12-27

> status: point-in-time (marked "current" when written; banner 2027-01-02, dated-name triage; not kept up to date, today's rules are in docs/decisions.md). Original:, 2026-12-27. Data base for one independent review of the CI (speed and resilience). No workflow or script was changed. Tags: V = read or computed just now (the command or run id is named), S = secondary (a doc or a card says so), U = unverified. Times are seconds or minutes as labelled. Repo and workflow: public repo, `.github/workflows/ci.yml`, branch `main`.

## Method (V)
- Runs: `gh run list --workflow ci.yml --branch main --limit 60 --json ...`, the newest 30 completed runs (ids 52121545829 to 52145492189, 2026-12-27 14:17Z to 17:31Z, about 3.2 h). Per job: `gh run view <id> --json jobs` (startedAt, completedAt), per step the same. The wider failure history: `--limit 500` (2026-12-23 06:04Z to 2026-12-27 18:17Z, about 4.5 days).
- "run" = job completedAt minus startedAt. "queued" = job startedAt minus the run's createdAt (see "Where the wait comes from"). Percentiles are over successful jobs only (a cancelled job has no honest run time).
- Of the 30 runs: 18 success, 12 cancelled, 0 failure (V). 2 of the 12 are real executions cut off by the checks timeout (section 2); 9 are runs with no jobs that ended in 12 to 24 s (never started); 1 (52121545829, 3.0 min) is not examined (U).

## 1. Per-job wall times (V)

Successful jobs of the 30 runs, seconds.

| job | n | run min | run median | run p90 | run max | queued median | queued p90 | queued max |
|---|---|---|---|---|---|---|---|---|
| checks | 18 | 321 | 404 | 484 | 489 | 321 | 625 | 1012 |
| test (all) | 20 | 23 | 31 | 921 | 1024 | 320 | 624 | 1016 |
| test (code runs only, n=5/20 started the heavy steps) | 5 | 793 | 921 | 1024 | 1024 | | | |
| test (docs/cards-only, steps skipped, n=15) | 15 | 23 | 27 | 39 | 39 | | | |
| changes | 20 | 16 | 20 | 24 | 28 | 318 | 636 | 1013 |
| crossbuild | 20 | 147 | 205 | 227 | 233 | 318 | 623 | 1011 |
| test-windows | 20 | 112 | 156 | 167 | 180 | 314 | 621 | 1007 |
| area-tests (continue-on-error) | 20 | 23 | 30 | 32 | 34 | 318 | 623 | 1024 |
| ui (non-blocking) | 1 ran, 19 skipped | 139 | 139 | 139 | 139 | 34 | | |

Note: the 20 vs 18 job counts differ because two cancelled runs (below) still completed their other jobs. `ui` ran once in 30 runs (V, run 52136578739), because `changes` finds a ui-lane path rarely.

Whole run, successful runs only (n=18):

| measure | min | median | p90 | max |
|---|---|---|---|---|
| wall, created to updated | 8.1 min | 15.2 | 19.1 | 23.4 |
| execution, first job start to last job end | 5.4 | 7.9 | 15.4 | 17.1 |
| waiting before the first job starts | 0.1 | 5.2 | 10.3 | 16.8 |
| execution, docs/cards-only runs (n=13) | 5.4 | 7.0 | 8.0 | 8.2 |
| execution, code runs (n=5) | 13.3 | 15.4 | 17.1 | 17.1 |

- V: the critical path of a docs-only run is `checks` (median 404 s). The critical path of a code run is `test` (median 921 s of heavy steps).
- V: median gap between two pushes to main in this window is 5.7 min (p90 16.7, min 0.2), shorter than a code run's execution (15.4 min).

### Step breakdown of the long jobs (V, successful runs, seconds)

| job | step | n | min | median | max |
|---|---|---|---|---|---|
| checks | actions/checkout (fetch-depth 0) | 18 | 12 | 18 | 21 |
| checks | setup-go | 18 | 5 | 8 | 10 |
| checks | leakcheck (full) | 18 | 61 | 90 | 113 |
| checks | hygiene (`tools/ci/check.sh --hygiene-only`) | 18 | 228 | 281 | 340 |
| checks | ui wiring, gofmt, go vet (leakcheck) | 18 | under 5 each | | |
| test | Gate (`tools/ci/check.sh`: gofmt + vet ./...) | 5 | 275 | 339 | 400 |
| test | Tests (`tools/ci/test.sh`, PAR=2, short) | 5 | 392 | 443 | 474 |
| test | Scripts (`tools/ci/scripts.sh`) | 5 | 98 | 109 | 119 |
| crossbuild | `tools/ci/crossbuild.sh` | 18 | 130 | 186 | 215 |
| test-windows | didleupdate + didlebundle tests | 18 | 75 | 111 | 130 |
| test-windows | setup-go | 18 | 13 | 20 | 41 |

- V: `hygiene` is 70 percent of `checks`. The `test` job's "Gate" step runs `tools/ci/check.sh` without `--hygiene-only`, so the hygiene body runs a second time in `test` on code runs (V: workflow lines of `test` and `checks`; the second run's cost is inside the 339 s median, not separately timed).
- V: Go caching is off in `checks` (`cache: false`); in `test` setup-go's default cache logs "Restore cache failed: Dependencies file is not found ... go.sum" (run 51866806576 log), so no module or build cache is used there either (U: whether a cache would help; the module is stdlib-only).

### Where the wait comes from (U for the mechanism, V for the numbers)
- V: 9 of the 12 cancelled runs lasted 12 to 24 s and have no jobs. In one window (17:30:11Z to 17:31:05Z) five pushes arrived while run 52145341921 was executing and four of them were cancelled within 14 s; the fifth (52145492189) ran afterwards and waited 859 s for its first job.
- S/U: `concurrency: group: ci-${{ github.ref }}` with `cancel-in-progress: false` on main (V: workflow lines) serialises runs of main. GitHub keeps at most one pending run per group and cancels the older pending ones when a newer one arrives. The numbers fit this; I did not read GitHub documentation in this session, so the mechanism is U. The consequence if true: intermediate heads of main are never CI-tested when pushes bunch up (the cancelled runs are 12 of 30).
- V: the "queued" column above (median 5 min, max 17 min per run) is therefore mostly waiting for the previous run of the same group, not for a GitHub runner (jobs inside one run start within seconds of each other once the run is released: queued medians of all jobs differ by 6 s).

## 2. Failure and flake history (V unless marked)

Window: 500 newest runs of ci.yml on main, 2026-12-23 06:04Z to 2026-12-27 (V: `gh run list --limit 500`). Conclusions by day:

| day (UTC) | success | failure | cancelled |
|---|---|---|---|
| 12-23 (from 06:04Z) | 70 | 3 | 66 |
| 12-24 | 90 | 0 | 12 |
| 12-25 | 67 | 1 | 5 |
| 12-26 | 64 | 4 | 48 |
| 12-27 (to 18:17Z) | 51 | 0 | 18 |

8 failed runs, all in the `test` job step "Tests". Grouped by cause (log lines from `gh run view <id> --log-failed`):

| group | runs | log evidence | class |
|---|---|---|---|
| A. test needs extracted game tables, CI has none | 51271552122, 51283389258, 51313620367 (12-23); 51866806576, 51869987073 (12-25/26); 51875368793, 51881859287 (12-26) | `panic: gear: tables not extracted: run go run ./cmd/d2tables --data <MPQ dir> first (or set D2_DATA_DIR)`; failing tests `TestGearStateUnknownClass` (internal/leveler), `TestWeaponStateOf` (internal/combat), `TestMinuteLineWeaponAmmo` (internal/bot) | a new test that does not skip without tables; deterministic, not a flake |
| B. unrelated test flake | 51872508552 | `--- FAIL: TestHeartbeatAdvances (2.43s)` in `cmd/didlebundle` (54 s), the same run also hit A in `internal/bot` | time-based test under load (U: not re-run in isolation) |

- V: group A is 7 of 8 failures. Each is a package that passes on the worker host (game data present) and fails on the hosted runner. The queue's gates run `go test -short` on the worker host, where the tables exist, so the queue cannot see group A (S: `docs/probes/mergeq-ci-pending-2026-12-22.md` says the gate and the CI differ; V: CI step says "no game data, tests that need tables skip").
- V: matching reds in the queue's own ledger: `events.jsonl` has 31 `red` events (26 on 12-22, 1 on 12-23, 4 on 12-25) and 34 `cleared`; 12-22 reds fall before the 500-run window and are not analysed here (U: causes).
- V, hung job, not a test failure: run 52145341921 (12-27) `checks` was cancelled at 915 s: step `actions/checkout@v4` took 650 s (17:30:19Z to 17:41:09Z), then leakcheck 86 s and hygiene was cut off by the 15 min `timeout-minutes`. Run 52129639895 (12-27) `checks` cancelled at 915 s: checkout 858 s (15:29:45Z to 15:44:03Z), then the timeout. Both are slow `git fetch --depth=0` on the hosted runner (U: GitHub-side; the same step takes 12 to 21 s in the 18 good runs). Both show as `cancelled` on the run and the run is then not green.
- V: no job ever failed on `checks`, `crossbuild`, `test-windows`, `changes` or `area-tests` in the 30-run window; the only red in the 500-run window is `test`.
- V: the step "hygiene-baseline" noted in the 12-22 probe is not a job of `ci.yml` today (grep of the workflow); U whether it is a separate workflow, not looked at.
- U: how often a rerun fixes a red. No rerun attempts are in the data (`gh run list` shows one attempt per run id).

## 3. Queue pile-up (V unless marked)

Sources: ops checkout `tools/mergeq.py`, `~/.config/d2-mergeq/env`, `~/.cache/d2-mergeq/events.jsonl` (1228 events, 12-21 15:11 EST to 12-27 13:17 EST), `~/.cache/d2-mergeq/worker.log` (times only, no dates).

| fact | value | tag |
|---|---|---|
| `MERGEQ_NOWAIT_MAX` code default | 3 | V (mergeq.py line 160) |
| value in the worker env now | 10 (was 6 until 2026-12-22; `env.bak-20261222-nowaitmax` vs `env` differ in that line) | V |
| what the cap counts | pushed heads whose CI is unresolved, minus auto-Done follow-up heads | V (`nowait_decision`) |
| items queued / merged / failed / red events, 12-21 to 12-27 | 569 / 540 / 54 / 31 | V (events.jsonl counts) |
| merged per day (12-22 .. 12-27) | 163, 124, 59, 57, 80, 28 (to 13:17) | V |
| time from `queued` to `merged`, 540 items | median 13.0 min, p90 112.6 min, max 231.7 min | V |
| worker.log lines "CI of main is pending" holds | 191 total in the retained log | V (`grep -c`) |
| holds by log day (days split by clock rollback, heuristic) | last 8 log-days: 1, 0, 5, 5, 0, 0, 0, 0 | U (the split is by a clock going backwards; a hold line repeats each poll, so these are lines, not distinct holds) |
| why the hold fired on 12-22 | 6 distinct pending heads at the cap of 6, merges about 2 min each, main CI 14+ min | S (probe 2026-12-22, and its figures were V then) |

- V: the 12-27 sample of CI execution (7.9 min median, 15.4 min for a code run, plus a median 5.2 min wait for the previous run) against a merge of about 2 min (S: probe) still makes a pile-up possible: the median push gap (5.7 min) is shorter than a code run.
- V: of the 540 merges the failures by reason (events `failed`): 14 "phase preflight exceeded its budget", 12 "gate go-whole failed", 9 "backlog hygiene FAILED ... a metric worse than its fork point", 3 "docs hygiene FAILED", 3 "gate go-race failed", the rest single worktree or branch problems. Preflight over budget (`MERGEQ_PHASE_BUDGETS=preflight=600`) is the largest single cause.
- U: how many merges were delayed by the `NOWAIT_MAX` hold since the cap went to 10. The log lines are few after 12-23 (see the table), which fits a cap that is no longer reached, but a distinct-hold count was not computed.
- V: `MERGE_TIMINGS=1` is set in the env file; the per-phase timings of merges are in the queue's `result.timings`. I did not aggregate them (U).

## 4. What the merge-queue preflight and gate repeat of CI (V by reading the scripts)

Sources: `tools/preflight-local.sh` (agent, before queueing), ops `tools/mergeq.py` `PREFLIGHT_CHECKS` (at queue add), ops `tools/merge.sh` (the gate on the merged tree), `.github/workflows/ci.yml`.

| check | agent preflight | queue add | merge.sh gate | CI job |
|---|---|---|---|---|
| leakcheck | changed files vs base | changed files (`-staged -range`) | `merge_scan.sh leak` (incremental, full every 10th merge) unless the tree is `pf_marked` | `checks`: full scan, every run (median 90 s) |
| hygiene (`check.sh --hygiene-only`) | yes (`step hygiene`) | scoped checks only (ownscheck, contracts, backlog, merge-lines); full hygiene only with `MERGEQ_ADD_HYGIENE=1` | `merge_scan.sh hygiene` on the merged tree, plus `final-hygiene` (`final_hygiene.py`: "the CI checks on the FINAL tree") | `checks` (median 281 s) and again inside `test` "Gate" step on code runs |
| ownscheck, contracts, backlog check | yes | yes | inside hygiene | inside hygiene |
| gofmt | changed Go files | no | in the gate scope (S) | `checks`: all Go files; `test` Gate |
| go vet | no (the brief says run per package) | no | `go-whole`: vet + short tests, whole repo or scoped (`MERGE_SCOPED`) on the worker host | `test`: `go vet ./...`; `checks`: vet of cmd/leakcheck |
| go test -short | no | no | `go-whole`; plus `go-race` for touched packages | `test`: whole repo, PAR=2, no game data |
| go build | no | no | `go-build` (local, parallel chain) | `crossbuild` (vet + build matrix, CGO off) |
| Windows build gate | `windows-check.sh` when `.go` changed | `wingate.py` | in hygiene (`check.sh` includes `windows-check.sh`) | `test-windows` (tests on Windows) + `crossbuild` |
| sentinel packages | when the diff touches Go, data or knobs | no | no | no (they are a subset of go-whole) |
| release dry run, shell tests | on matching paths | no | no | `test` Scripts step (`scripts.sh`) |
| area tests | no | no | no | `area-tests` (non-blocking) |
| Flutter gates | no | no | no | `changes` + `ui` (non-blocking) |

- V: hygiene body runs up to five times per change: agent preflight, merge.sh `hygiene`, `final-hygiene`, CI `checks`, CI `test` Gate (code runs). Both merge-side runs can be skipped when the tree was preflight-marked (`MERGE_PF_CACHE=1`, `pf_marked`) (V: merge.sh line 788). U: how often the flag is on (not read from the env: `MERGE_PF_CACHE` is not in the env file, so default 0 means the skip is off; V: grep of the env file shows no such line).
- V: merge.sh line 784 says "skipped (no Go or data change; CI runs it after the push)": the queue relies on CI as the backstop for non-Go changes.
- V: the gap that group A exposes: the gate runs where game data exists, CI runs without it. A test that panics without tables passes every queue gate and fails CI only.
- U: wall time of each gate on the worker host (needs `result.timings`).

## 5. Could docs-only paths skip `checks`? (V for what exists, U for the effect)

What exists (V, workflow and `docs/ci.md`):
- `test` already decides inside the job with a file regex (`^(docs/|backlog/|ui/|experiments/|[^/]*\.md$|\.github/ISSUE|tools/(emu|spec|backlog|shims|floors)/)`): a diff made only of such paths skips the heavy steps. `changes` filters only the ui lane (`tools/ui-gates.sh --touches-ui`). `checks` has no filter and always runs (workflow header: "`checks` is light and always runs").
- V: 13 of 18 successful runs in the window were docs-only for `test`. Their critical path is `checks` (median 404 s). Skipping `checks` would make such a run end after `changes`, `crossbuild`, `test-windows` (median 205 s and 156 s), i.e. execution median from 7.0 min to about 3.5 min (U: arithmetic on the medians; `crossbuild` and `test-windows` also have no filter and would then be the critical path).

What `checks` guards on a docs-only diff (V: step list):
- leakcheck full scan: private hosts, addresses, home paths, names in docs. This is the one that docs can break (docs are where prose goes). Not a candidate to skip for prose paths.
- hygiene: forbidden file types and big files anywhere, docs hygiene (dead links, banner targets, stale generated blocks), contracts and backlog checks, ownscheck. A card or doc edit can fail these (V: 9 queue failures "backlog hygiene" and 3 "docs hygiene" in section 3 are exactly these).
- gofmt, go vet of leakcheck: Go only.

What would break if `checks` were skipped (V for the first two, U for the rest):
1. V: no GitHub required status check exists on main (`gh api repos/.../branches/main/protection` has no `required_status_checks`; rulesets cover tags only). Skipping a job breaks no GitHub merge rule.
2. V: `release` and `notify-failure` list `needs: [checks, test]`. A skipped need makes `release` skip (it only runs on `v*` tags, whose diff is not docs-only in practice) and `notify-failure` evaluates `failure()` of its needs only.
3. V: the queue judges main by the workflow conclusion (`MERGEQ_CI_WORKFLOWS=ci`, queuespeed.md); a skipped job is a success, so a skipped `checks` would not turn the queue red.
4. U: the `ui job wiring` step of `checks` (`ui-gates.sh --check-workflow`) guards the workflow file itself; a branch that edits `.github/workflows/ci.yml` must keep running `checks` (a workflow-file path is not docs).
5. U: the hygiene baseline (a docs edit can raise "orphan docs" or dead-link counts) would then first be seen on the next code push, and be blamed on that push, not on the docs commit that introduced it. The `final-hygiene` gate on the queue side runs the same check on the final tree, so the queue would still catch it before the push (S: merge.sh comments; V that the code exists).
6. U: path filters at the workflow level (`on.paths`) must NOT be used: the file's own comment says a skipped workflow leaves a required check pending (applies once a status check is required; today none is).

## 6. State of ops branch `agent/nowaitload` (V)

Commands run in the ops checkout: `git log`, `git rev-list --left-right --count master...agent/nowaitload` (22 ahead on master, 2 on the branch), `git merge-base --is-ancestor agent/nowaitload master` (false: not merged), `git diff --stat master...agent/nowaitload`.
- Branch tip `b9a28455a`, 2 commits (2026-12-22 14:19 EST): "docs-only heads count 0 against MERGEQ_NOWAIT_MAX; merge_batch drops preflight parallelism at high load" and "test_merge_wt pins the cap with DOCS_FREE=0". Worktree exists at the ops-wt path, branch not merged, never deleted.
- What it changes: 6 files, +99/-5. `tools/mergeq.py` adds `MERGEQ_NOWAIT_DOCS_FREE` (default 1): a pushed head whose items were all docs-only (`docs_head` stored on the item at merge) counts 0 against the cap, like an auto-Done follow-up head; red still holds everything. `tools/merge_batch.sh` lowers preflight parallelism at high load. Tests in `test_ops3.py`, `test_merge_batch.py`, `test_merge_wt.py`; text in `docs/mergefast.md`.
- This is option 2 of the 12-22 probe ("count only code heads against the cap").
- V: the live worker env already has `MERGEQ_NOWAIT_MAX=10` (option 1 of the same probe), so the branch is not what removed the holds. U: whether the branch is still wanted at cap 10; whether it merges cleanly onto the 22 newer master commits (not tried).

## Candidates (U, not decisions, nothing applied)
These are only inputs for the reviewer.
1. Give `checks` a hard `timeout-minutes` nearer 5 and `actions/checkout` a retry or a shallow fetch (the two hangs cost 15 min each; the good runs use 12 to 21 s).
2. Make the new tables-needing tests skip without game data, or run them in a gate that has data, to close group A (7 of 8 reds).
3. Run the hygiene body once per CI run instead of in both `checks` and `test` Gate on code runs.
4. Run `crossbuild` and `test-windows` only when Go or the Windows-relevant packages change.
5. Let main pushes that are queued behind a running run be tested (merge queue style batching) so the cancelled 12 of 30 heads get a verdict, or stop counting them as red-risk.
6. Merge or retire `agent/nowaitload`.

## Open questions for the reviewer
1. Is the serialising concurrency group on main (cancelled pending runs, up to 17 min wait) worth keeping, given that untested intermediate heads are the price (12 of 30 runs)?
2. Which of the gate's checks should the queue own and which should CI own, so each runs once (section 4: hygiene runs up to 5 times)?
3. Should CI run on the worker host with game data (self-hosted runner policy forbids it for a public repo, S: `tools/ci/runner_labels.py`) or should tests that need tables be tagged so neither side can disagree?
4. Is a docs-only fast path worth a second job layout (`checks` light for prose) or is the 15-minute critical path of a code run the thing to cut?
5. What failure rate is acceptable for hosted-runner infrastructure (2 checkout hangs in 4.5 days)? Does the review want an auto-rerun policy for `cancelled`-by-timeout?
