# CI rollout: one script for the workflow patches, one ordered ops-repo deploy list (TASK-76028)

> status: point-in-time (banner added 2027-01-02, dated-name triage): a dated record, not kept up to date; today's rules are in docs/decisions.md; the script tools/ci/ci-apply-patches.sh still points here.

> status: tooling and runbook, 2026-12-27. Nothing is applied or deployed by this card. Tags: V = read or run just now, U = unverified. Placeholders: `$REPO` is read at run time (`gh repo view`), `$OPS` is the primary ops checkout (stays on master).

## Part 1: the workflow patch chain (`tools/ci/ci-apply-patches.sh`)

`.github/` is owner-applied, so one script applies the whole chain in ONE PR. Run it by hand from inside a clone of the repo (or pass `--repo OWNER/NAME`).

Chain, in this order (all read with `git show origin/main:docs/process/<name>.patch`, so they come from GitHub main):
1. `leakimpl-nightly-workflow` (ci-nightly.yml, needs nothing)
2. `leakimpl-checks-workflow` (ci.yml, needs `tools/ci/leakscope.sh` on main)
3. `citestsplit-workflow` (ci.yml, needs `tools/ci/shard.py`, `shard-weights.tsv` and a `test.sh` that knows `SHARD`)
4. `ciscope-workflow` (ci.yml, needs `tools/ci/ciscope.py` and a `check.sh` that knows `PKGS`; written on top of citestsplit)
5. `ciscope-nightly-workflow` (ci-nightly.yml, adds a job after the leakimpl nightly step)

State of origin/main when this was written (V, `git cat-file -e origin/main:<path>`): patches 1 to 3 and `leakscope.sh`, `shard.py` are on main. Patches 4 and 5 and `ciscope.py` are NOT (they sit on branch `agent/ciscope`, commit 8881a5e1db). Until `agent/ciscope` is merged the script refuses the full chain with `REFUSED: docs/process/ciscope-workflow.patch is not on origin/main yet`. Either wait for that merge, or run the first three now with `--only leakimpl-nightly-workflow,leakimpl-checks-workflow,citestsplit-workflow` and the other two in a second run later (the script skips what is already applied).

Usage:
```
tools/ci/ci-apply-patches.sh                          # the whole chain; asks before the merge
tools/ci/ci-apply-patches.sh --yes                    # no merge question
tools/ci/ci-apply-patches.sh --only a,b               # a subset, chain order kept
tools/ci/ci-apply-patches.sh --until 2                # stop after step N (clean exit); 1 apply, 2 verify, 3 PR, 4 merge, 5 watch, 6 nightly
tools/ci/ci-apply-patches.sh --check-only --from DIR  # no network, no PR: plan in a temp clone of the local repo DIR
```
Steps (each stops at the first failure, `set -euo pipefail`):
1. Clone to a temp dir, branch from origin/main. Pass 1 classifies each patch against the untouched tree and refuses before any change if a patch file or a tool it needs is missing from origin/main; a patch whose reverse applies is reported `already applied` and skipped. Pass 2 applies the rest in order, each after `git apply --check`. `git status --porcelain` must list exactly the files the applied patches name (ci.yml, ci-nightly.yml).
2. Verify: YAML parses, `tools/ci/ui-gates.sh --check-workflow` when present, `git diff --stat`. `--check-only` ends here with the plan (exit 0 ok, 1 refused).
3. Commit, push, `gh pr create`.
4. `gh pr merge --squash --admin --delete-branch` (asks first unless `--yes`).
5. Find the `ci.yml` run for the merged commit (up to 12 tries, 10 s apart), `gh run watch --exit-status`, print `name, conclusion, seconds` per job.
6. `gh workflow run ci-nightly.yml`.

Test: `bash tools/ci/ci-apply-patches_test.sh` (fixture repo from `git archive`, fake `gh` on PATH, no GitHub; V: passes). Undo: `git revert` of the merge commit (workflow files only; the tools stay harmless).

### What each patch proves on the first main run (times to read, from `gh run view --json jobs`)
- leakimpl nightly: dispatch `ci-nightly` (step 6): green, last step `leakcheck (FULL scan)` 1.5 to 7 min (U). Source: `leakimpl-2026-12-27.md`.
- leakimpl checks: the `checks` log of a prose-only push shows `leakcheck plan: diff <sha>` and a scan of a few files in about 1 s; a push that touches a workflow shows `plan: full rule input changed (...)`. The first run of THIS PR is itself a workflow change, so it plans `full`; the `diff` line appears on the next prose-only push.
- citestsplit: jobs `test-vet`, `test-go (1/2)`, `test-go (2/2)`, `test-scripts` run in parallel, `test` ends last and green. Targets: vet under 120 s, each shard under 300 s (the two within 60 s of each other, else refresh `shard-weights.tsv`), scripts about 130 s, whole run at most 6 min (U). A docs-only push: the four parts `skipped`, `test` green in under 30 s. Source: `citestsplit-2026-12-27.md`.
- ciscope (needs `agent/ciscope` on main): `changes` log shows `go=none|pkgs|full`; a docs-only push skips `test-vet`, `test-go`, `test-windows`; a leaf-package change runs only its scope; a `.github/` touch (this PR) is `full` with both shards. Nightly: new job `full-tests` green. Source: `ciscope.md` (on `agent/ciscope` until merged).
- The first run of this PR touches `.github/`, so every scoped part is `full`: that run proves the shards and the nightly, not the savings. Savings show on the next docs-only and leaf-package pushes.

## Part 2: ONE ordered ops-repo deploy list

Two branches in the ops repo, in this order. `git merge-tree --write-tree` of the two exits 0 (no conflict; V, `merge-queue-red-class-hold.md`, hunks do not overlap). Both are code in `tools/mergeq.py`, so each needs a worker restart; do ONE restart after BOTH are merged, when the queue is idle.

Worker env, already set (nothing to add): `MERGE_FOLD_DONE=1` (also the code default, V: `tools/merge.sh` line 367 `${MERGE_FOLD_DONE:-1}`) and `MERGE_FULL_EVERY=1` (code default is 10, `tools/merge_scan.sh` line 17; set in the worker env, so every merge plans `full scheduled`). Defaults that need nothing: `MERGEQ_RED_CLASS` (on) and `MERGEQ_PF_HOLD_MAX` (3). The worker re-reads code and its env file only at start.

```
OPS=<the primary ops checkout>      # on master, clean tree, never switched
```

### Step 1: `agent/pfbudget-ops` (tip f9ae1c440)
Command:
```
git -C $OPS diff master..agent/pfbudget-ops --stat
(cd $OPS && python3 -m unittest tools.tests.test_mergeq_watchdog tools.tests.test_mergeq)
git -C $OPS merge --ff-only agent/pfbudget-ops
```
Verify (after the restart in step 3, on the next loaded merge): `grep preflight-hold $MERGEQ_HOME/events.jsonl` (id, branch, hold, of, budget, load1). A held item shows `queued` with "held for load, retry N of M" and spends no attempt; the 4th over-budget run fails as before.
Rollback: set `MERGEQ_PF_HOLD_MAX=0` in the worker env and restart (today's behaviour), or `git -C $OPS revert <merge commit>`.

### Step 2: `agent/redimpl-ops` (tip bbcdf9d53)
Command (after step 1; if `--ff-only` refuses because master moved, rebase the branch in its own worktree first, do not switch `$OPS`):
```
git -C $OPS diff master..agent/redimpl-ops --stat
(cd $OPS/tools/tests && python3 -m unittest test_mergeq_redclass test_mergeq test_procq)
git -C $OPS merge --ff-only agent/redimpl-ops
```
Verify: `grep red-class-pass ~/.cache/d2-mergeq/events.jsonl | tail` (id, branch, heads, jobs; expect only docs-only items, jobs `["test"]` or crossbuild/test-windows), `grep RED-CLASS <the worker log>`, and the per-head failed jobs in `~/.cache/d2-mergeq/red-jobs.json`. Expect no `red-class-pass` for a non-docs item. U: not run against real GitHub data; first real red is the test.
Rollback: `MERGEQ_RED_CLASS=0` in the worker env and restart; full: `git -C $OPS revert <merge commit>`.

### Step 3: ONE worker restart, when idle
```
$OPS/tools/mergeq.sh status          # no running item
$OPS/tools/mergeq.sh daemon stop
$OPS/tools/mergeq.sh daemon start    # two separate commands; the watchdog timer also restarts a stopped worker within 5 minutes
```
Verify the env switches the worker now runs with, on the NEXT merge through the queue:
- No follow-up status commit: the merge log has `auto-done: ... folded` lines and `git log origin/main` shows the branch's own `<name>: shared files (generated)` commit with the card set Done, and no `status sync (auto)` commit after it (`MERGE_FOLD_DONE=1`).
- Leakcheck full on every merge: the merge log line `leakcheck + gamecode_guard full (scheduled ...)` (printed from `merge_scan.sh describe`, `merge.sh`); also `$HOME/.cache/d2-mergeq/leak-count` stays `0` and `leak-anchor` moves to the new HEAD after every real merge (V: `merge_scan.sh record full` writes both). A line saying `incremental` means `MERGE_FULL_EVERY` is not reaching the worker: check the env file and restart again.
Rollback of the restart itself: none needed; to undo a step, roll that step back and restart once more.

Order note: step 1 and 2 are independent of Part 1 (CI workflows). Part 1 step 6 and the queue's own CI wait are separate; apply Part 1 when the queue is idle or expect one CI run on the PR merge commit that the queue did not start.
