# citestsplit: H6 split the `test` job into parallel jobs (2026-12-27)

> status: point-in-time (banner added 2027-01-02, dated-name triage): a dated record, not kept up to date; today's rules are in docs/decisions.md.

> status: proposal plus a patch for the owner to apply. Card TASK-76017. Source: the Fable CI review H6 and `docs/process/ci-timing-breakdown-2026-12-27.md`. Tags: V = measured or read just now, S = GitHub behaviour from memory, U = estimate. Builds on the applied cifast patch (`cifast-2026-12-27.md`); `git diff origin/main -- .github` was empty against the branch base, so the patch is made on the current main.

## Measured serial time (V from the breakdown doc, 5 code runs)
`test` job median 921 s (min 793, max 1024): Gate 339 s (gofmt, vet and, until cifast H2, the hygiene body), Tests 443 s (`PAR=2 tools/ci/test.sh`), Scripts 109 s (`tools/ci/scripts.sh`), plus checkout and setup-go. After cifast H2 the Gate step is vet only, about 60 s (U, cifast doc), so the serial test job is about 640 s (U) once cifast is applied: 60 + 443 + 109 + setup.

## The split
| job | runs | before |
|---|---|---|
| `changes` (existing) | gains output `code`: the "do code files differ from the base" scope that sat inside `test` | scope step in `test` |
| `test-vet` | `tools/ci/check.sh --go-only` (gofmt, `go vet ./...`) | Gate step |
| `test-go` (matrix `shard: ["1/2","2/2"]`, `fail-fast: false`) | `SHARD=I/2 PAR=2 tools/ci/test.sh` | Tests step |
| `test-scripts` | `tools/ci/scripts.sh` | Scripts step |
| `test` (aggregator, `if: always()`) | needs the four above, fails on any `failure` or `cancelled` result, skipped counts as green | the old job; the name is kept |

Docs, cards and ui-only diffs: `code=false`, the three parts are skipped, `test` goes green in a few seconds (same outcome as the old scope step).

### Shard selector (on the branch, tested)
- `tools/ci/shard.py I N` prints the import paths of shard I, `--check N` proves the N shards are disjoint and cover `go list ./...` (V: 2 shards, 288 packages, equal weight). Largest first onto the lightest shard (LPT), ties by name: deterministic for a tree.
- Weights: `tools/ci/shard-weights.tsv` (72 packages of at least 1 s, measured here, V) and, for the rest, the bytes of the package's `*_test.go` files as a proxy (U). A new heavy package falls back to the proxy until someone refreshes the file.
- Measured here: `go test -short -count=1 -p 2 -json ./...` with `D2_TABLES_DIR=/nonexistent` on the worker host at load about 40, nice 19, 205 packages with results, 1683 package-seconds summed (loaded, so about twice the hosted-runner time; only the ratios are used). Heaviest: internal/bot 294 s, tools/friendpack 265, internal/nav 225, internal/questboard 129, internal/watch 101, internal/task 93, cmd/d2bot 92. No package dominates, so two LPT shards come out equal (1426 / 1426 loaded seconds, V from `shard.py --check 2`).
- `tools/ci/test.sh` takes `SHARD=I/N`; the quarantine retry loop runs in shard 1 only (the list is empty today, V `tools/ci/flaky.txt`). Test: `bash tools/ci/shard_test.sh` (V passes; also covers bad SHARD, coverage and determinism).
- Observed in that run, not caused by this card: `internal/leveler` and `internal/town` failed with no tables (the group-A class of the breakdown doc, section 3); CI sets its own env, so this is not a CI reading.

## Expected saving (U)
Per part on a hosted runner: setup (checkout 12 to 21 s V, setup-go 5 to 10 s V, cold std compile maybe 20 to 40 s U) plus the work. Vet about 60 s, each test shard about 443 / 2 = 220 s (U: the sum is balanced, per-package overhead is not), scripts 109 s.
- Critical path after: `changes` about 25 s, then the slowest part (test shard, about 250 to 290 s with setup), then the aggregator about 10 s: about 300 to 330 s.
- Before: 921 s (V), about 640 s once cifast H2 is applied (U).
- Saving: about 600 s against today, about 320 s against the cifast-applied serial job (U). Fable's estimate was about 5 min; this agrees with the second figure.
- The docs-only path is unchanged (about `checks`, 404 s before cifast).

## Risks
- Cache sharing: none today. `test` already runs without a Go cache (V: "Restore cache failed ... go.sum", breakdown doc), so four jobs do not lose a cache. Each job compiles its own copy of the std library and the packages it needs (U: 20 to 40 s each). Do not add `actions/cache` for `GOCACHE` yet; if one is added, key it by `go.mod` hash plus the shard, not shared across shards.
- Extra runner minutes: before about 15 min of one job, after about 4 + 4 + 4.5 + 2 min of four, plus about 0.3 min for the aggregator and four checkouts and setups (U: roughly 20 to 25 min total, +40 percent). Free for a public repository on hosted Linux runners (S); the Windows job is untouched.
- Concurrency: five more jobs per code run on top of `checks`, `crossbuild`, `test-windows`, `changes`, `area-tests`, `ui` (cifast H1 lets runs overlap). About 11 concurrent jobs per code run; with bursts the free-plan limit of 20 concurrent jobs (S) can queue jobs, not cancel them.
- Required-check names: none is required on main (docs/ci.md and the queue push directly, S: the Fable review L2). The name `test` stays as the aggregator, so a future required check on `test` keeps working; new names `test-vet`, `test-go (1/2)`, `test-go (2/2)`, `test-scripts` appear in the checks list and would be needed if anyone requires per-part checks.
- `needs:` chain: `release` and `notify-failure` stay `needs: [checks, test]` (V: untouched). `test` has `if: always()`, so it runs and reports when a part fails; a failed `changes` makes the parts skip and the aggregator red (the `join(needs.*.result)` string holds `failure`). A cancelled run holds `cancelled` and is red, as before. A tag run: the parts run (`code=true` on tags, unknown base), the tarball waits for the aggregator, as it waited for `test`.
- Job-name dependants (V, grep and run on the patched copy): `tools/ci/ui-gates.sh --check-workflow` (looks at `ui`, `changes`, the scope regex string `^(docs/|backlog/|ui/|experiments/|` which moved into `changes`, and `release`/`notify-failure` not needing `ui`): ok. `tools/ci/runner_labels.py` and its 23 tests: ok. `tools/ci/windows-check.sh`: ok. `tools/ci/rerun-cancelled.sh` and the queue's `mergeq.py` look at run-level `conclusion` and `workflowName`, never at job names (V grep). Docs that name the `test` job (`docs/ci.md`, lines on the job's steps) become stale in detail but not in name: a follow-up docs card should list the four parts. actionlint is not installed here, so run `tools/ci/actionlint.sh` where it is.
- Scope moved: the old scope step ran inside `test`; now `changes` computes it (same regexp, same unknown-base rule). `changes` has a 5 min timeout and 3 min checkout timeout; it was a leaf job before, now on the path of every `test` (an added 20 to 30 s of checkout when the previous serial job did the same checkout itself, so the net is about zero).
- Fetch depth: every part keeps `fetch-depth: 0` with `filter: blob:none`, as the old job had; some tests and `scripts.sh` call git. A shallow clone is a later saving of a few seconds, not worth the risk now.
- Flake: sharding changes which packages share a runner, so a package that depends on another test's side effect would show; Go test packages are separate processes, so this is unlikely (U).
- Rollback: `git revert` of the one workflow commit; `tools/ci/test.sh` and `shard.py` stay harmless (SHARD unset runs everything as before).
- didle-release.yml: not touched (V: the patch has one hunk file, `.github/workflows/ci.yml`).

## Owner: apply and watch
Merge the branch first (the patch calls `SHARD`, which test.sh must know), then:
```
cd <public clone>  &&  git pull
git apply --check docs/process/citestsplit-workflow.patch && git apply docs/process/citestsplit-workflow.patch
python3 -c "import yaml;yaml.safe_load(open('.github/workflows/ci.yml'))" && tools/ci/ui-gates.sh --check-workflow
git add .github && git commit -m "ci: H6 split the test job (docs/process/citestsplit-2026-12-27.md)" && git push
gh run list --workflow ci.yml --branch main --limit 3
gh run view <id> --json jobs --jq '.jobs[]|[.name,.conclusion,.startedAt,.completedAt]|@tsv'
```

## Proof to collect from the first main run with Go changes
1. Jobs `test-vet`, `test-go (1/2)`, `test-go (2/2)`, `test-scripts` run in parallel and `test` ends last and green.
2. Per-job times: vet under 120 s, each shard under 300 s, scripts about 130 s. Compare the two shard times: a gap above 60 s means the weights need a refresh (re-run the measuring command above on a quiet host and replace `tools/ci/shard-weights.tsv`).
3. Run time from first job start to `test` end: at most 6 min (U target).
4. A docs-only push: the four parts show `skipped`, `test` is green in under 30 s.
5. A failing test in one shard: `test` is red, the other shard still finishes (`fail-fast: false`), `notify-failure` posts.

## Refreshing the weights
`go test -short -count=1 -p 2 -json ./... > t.json` on a quiet host, keep `Action` pass or fail lines with no `Test` field and take `Package` and `Elapsed`, write `package<TAB>seconds` for those of at least 1 s into `tools/ci/shard-weights.tsv`. Check with `python3 -I tools/ci/shard.py --check 2`.
