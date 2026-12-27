# Path-scoped CI (ciscope, Fable item M1), 2026-12-27

> status: proposal plus tooling, 2026-12-27. The script and its tests are in the tree; the workflow change is a patch the owner applies (`.github/` is protected). Tags: V = run just now, S = secondary (a doc or card says so), U = unverified.

## Design
- Lanes are ownership, not dependency. A change in `internal/bot` reaches nearly every `cmd/*` binary through imports, whatever lane the file is in. So Go test packages are scoped by the import graph; `tools/lanes/lanes.tsv` is used only to recognise the non-Go classes (lanes ui, board, decomp) next to a path rule for prose (docs, markdown, backlog, changelog, the tools dirs the old test job already skipped).
- `tools/ci/ciscope.py` (stdlib Python, port of the ops repo's `gate_scope.py` and `go_reads.py`, read only): a changed Go file selects its package and every package that imports it, directly or through others, test files included (V on a synthetic module, `tools/ci/test_ciscope.py`, 11 tests). A non-Go file inside a package selects that package. A non-Go file that a package reads by a literal relative path (`"../x.json"`, `filepath.Join("..", ...)`) selects the reader, not its importers. Build tags are ignored (over-approximation).
- Output (and `$GITHUB_OUTPUT` with `--github-output`): `go=none|pkgs|full`, `go_pkgs=./a ./b`, `windows`, `scripts`, `code`, `reason`.
- `full` whenever unsure: no base (dispatch, tag, first push, unreadable diff), empty diff, `FULL_CHECKS=1` or `CISCOPE_FULL=1`, `go.mod/go.sum/go.work`, anything under `.github/`, `tools/ci/`, `tools/lanes/`, `packaging/`, a root-level `.go` file, and a non-Go file that sits outside every Go package, is read by none by a literal path and is not Go-free (data/, release/, deploy/ ...).
- `tools/ci/check.sh --go-only` and `tools/ci/test.sh` take the scope through `PKGS` (test.sh already did; check.sh vets `${PKGS:-./...}`). A scoped run retries only quarantined tests whose package is in the scope (`tools/ci/test_testsh_scope.sh`, stub `go`).

## What is scoped, what stays always on
| job | after M1 |
|---|---|
| checks (leakcheck, hygiene content checks, gofmt, vet of leakcheck) | always, unchanged; leakimpl and cifast patches own their scoping |
| test-vet, test-go (`go vet` / `go test` of the scope) | skipped for `go=none`; `PKGS` for `go=pkgs`; whole repo and 2 shards for `full` |
| test-scripts | runs when `code=true` (go != none, or any file that is not prose, ui, board or decomp) |
| test-windows | only when `windows=true`: full, or the scope holds `internal/didleupdate` or `cmd/didlebundle` (their imports are in the reverse closure) |
| crossbuild | unchanged (still the old `go` output: any Go file, go.mod, `.github/`, `tools/ci/`, `packaging/`); it builds every target and a per-package split is a later step |
| ui | unchanged (lanes.tsv ui paths) |
| area-tests, release, notify-failure, `test` aggregator | unchanged; `release` still needs `[checks, test]` |
| nightly (`ci-nightly.yml`) | new `full-tests` job: `check.sh --go-only`, `test.sh` with no `PKGS` and `-count=1`, `scripts.sh` |

Job-level `if` only; no workflow-level `on.paths` (a skipped workflow leaves a required status pending). No hunk touches `didle-release.yml`.

## Measured and expected saving
- V (script over the last 150 non-merge commits of origin/main, current import graph of 297 packages, per commit, not per queue item): 132 `none`, 8 `pkgs` (median 1 package, p75 4), 10 `full`. Most commits are cards, docs and generated shared files. Caveat: a commit that edits `internal/bot` is `pkgs` with roughly 100 packages (every cmd binary), so hot-package changes save little.
- U expected: a `none` push drops the heavy part of `test` (median 921 s of the code-run critical path, `docs/process/ci-timing-breakdown-2026-12-27.md`) and `test-windows`/`crossbuild` are already skipped by H7 for non-Go diffs. A `pkgs` diff of a few packages runs in tens of seconds instead of the 2 shards. Docs-only runs are already cheap after H3 and H6; the saving is mostly code runs on leaf packages and ui-only or cards-plus-script runs. Measure after apply from run times of `test-go`.

## Risks
- A test that reads a file by a path built from a variable, or that finds the repo root by walking up to `go.mod`, is not seen by the literal-path rule (U). Net: the nightly full run (`-count=1`, whole repo) finds it within a day; `full` is chosen for any unclassified non-Go file outside packages.
- A push to main is judged against `github.event.before`; if an earlier head was red or cancelled, its unscoped checks were not rerun on the next push. Main CI per commit (H1) and the nightly cover this; the merge queue still runs whole-repo gates before the push (S: ops repo `merge.sh`).
- Over-approximation by ignoring build tags (more packages than needed, safe). Under-approximation: `go:embed` of a file in another directory is not allowed by Go, so embeds are inside the package (V by language rule).
- Quarantined tests (`flaky.txt`, empty today) are retried only if their package is in the scope.
- `actionlint` is not installed on the box, so the patched workflows were checked only for `git apply --check` and YAML parse (V); run `tools/ci/actionlint.sh` after applying.

## Owner apply order (all in `.github/workflows/`, none touches `didle-release.yml`)
State checked 2026-12-27 against origin/main: the citestsplit and leakimpl scripts (`shard.py`, `shard-weights.tsv`, `leakscope.sh`) and their patch files are merged, but the workflow patches are NOT applied to `ci.yml` yet (no `test-vet` job in it). So the order is:
1. `docs/process/citestsplit-workflow.patch` (brings `test-vet`, `test-go` matrix, `test-scripts`, the aggregator `test`, the `code` output). ciscope's ci.yml patch is written on top of it and does not apply without it.
2. `docs/process/leakimpl-checks-workflow.patch` (ci.yml, one hunk in `checks`) and `docs/process/leakimpl-nightly-workflow.patch` (ci-nightly.yml). Independent of ciscope in ci.yml; the ciscope nightly patch adds a job after the leakimpl step, so it needs the leakimpl nightly patch first.
3. `docs/process/ciscope-workflow.patch` (ci.yml), then `docs/process/ciscope-nightly-workflow.patch` (ci-nightly.yml).
If the owner applies citestsplit before this branch merges, nothing changes; if citestsplit is applied later than ciscope's script, the script is harmless (no job calls it before step 3).
Proof, V: in a scratch repo holding the current ci.yml and ci-nightly.yml of origin/main, `git apply --check` then `git apply` of the five patches in this order all succeeded; both files parse as YAML. The ci.yml patch also applies on main plus citestsplit alone.
Proof after apply (not run): push a docs-only commit (expect `test-vet`, `test-go`, `test-windows` skipped, `test` green); push a change to a leaf package under `internal/` (expect `go_scope=pkgs` in the `changes` log and a small `go test` line); push a `go.mod` or `.github/` touch (expect full and both shards); dispatch `ci-nightly` once.

## Interface notes for others
- Precedence in `tools/ci/test.sh`: scope first (`PKGS` from `ciscope.py`), then shard the in-scope packages: `shard.py I N --only <PKGS>` splits only those, weighted as before. A shard that gets no package exits 0 (without `PKGS` an empty shard is still an error). Whole-repo runs are unchanged. Tests: `bash tools/ci/test_testsh_scope.sh` (scope with stub `go`, scope plus shard on a tiny module) and `bash tools/ci/shard_test.sh`.
- Owns widened by the card: `docs/process/ciscope-nightly-workflow.patch`; `tools/ci/shard.py` and `test.sh` (citestsplit's files) are edited under the existing `tools/ci/` owns.
