# Proposal: incremental leakcheck in CI (Fable M2), owner decision

> Original status (before it was applied): proposal, no implementation. Tags: V = read in the tree or run (file:line / command), U = unverified.

> status: APPLIED (owner; origin/main, see leakimpl-2026-12-27.md). Kept as the record; the patch files are history.
> Source: Fable CI review item M2; timings in `docs/process/ci-timing-breakdown-2026-12-27.md`.

## What leakcheck scans (V)
- Every tracked file (`git ls-files`, `cmd/leakcheck/main.go` default case) except files the manifest classes private or the allow list skips; files over 1 MiB or binary are skipped (`main.go` run()). 20085 tracked files, 19228 scanned (run 12-27, below).
- Per line: blank the allow-list strings, `phrase` regexes and game phrases, then run 8 regex rules (domain, machine, person, ip, homepath, labpath, email, secret) plus a long-token test (`cmd/leakcheck/scan.go`). Files are independent: a hit depends only on the file text plus the rules, the allow list (`docs/process/leakcheck-allow.txt`) and the manifest (`docs/process/public-manifest.json`).
- Modes that already exist (V, `main.go` flags): `-base REF` (changed files vs REF, merge-base diff plus index and worktree), `-staged -range A..B`, full scan. Local use today: `tools/preflight-local.sh:71` runs `-base`; its label says "the queue runs the full scan". The CI `checks` job runs the full scan every run (`.github/workflows/ci.yml:42-43`); `ci-nightly.yml` has no leakcheck step (V, grep).

## Where the 90 s goes
- V: CI step median 90 s (timing doc, table row "leakcheck (full)": p25 61, p75 90, max 113; the hung-checkout runs are a different problem).
- V (measured once, `nice -n 19`, box loaded by other agents): prebuilt binary, full scan 6 m 51 s wall but 139 s user CPU; `-base origin/main` 0.14 s for 1 changed file. So the cost is the scan, linear in tracked files, not the compile; on CI `go run` adds a compile of an 834-line package (U: a few seconds, not separated in the timing doc).
- U: most CPU is `blank()` running every allow string and phrase against every line; a cheaper scan (skip blanking when no rule matches the raw line) could cut a full scan too, independent of this proposal.

## Option
1. PR and push CI: `leakcheck -mode fail -base <base sha>` (the `PG_BASE` value the hygiene step already computes, `ci.yml`), about 1 s.
2. Force a FULL scan when any rule input changed in the diff: `cmd/leakcheck/**`, `docs/process/leakcheck-allow.txt`, `docs/process/public-manifest.json`, `tools/leakcheck.sh`, `.github/` (a one-line `git diff --name-only | grep`), and when the base is unknown (new branch, force push, shallow history).
3. Full scan nightly: add the existing step to `ci-nightly.yml` (cron 07:37, V) so a miss is found within a day.
4. Full scan in the merge queue's preflight stays as today (timing doc line 118: ops `merge_scan.sh leak` is incremental with a full scan every 10th merge; U whether to make every merge full, see decision).
5. Full scan, fail-closed, as the last gate before any public tree cut or release tag (`public-split.md` section 5 step 8 already asks for one on a fresh clone).

## Risks
- A rule tightened later: caught by (2) in the same PR, since the rule change itself forces a full scan. Residual: a rule change that lands via a path not in the list (new rule file) leaves a leak until the nightly (U, at most 1 day).
- Rename or mode-only change: `--diff-filter=d` lists renamed files under the new name, so content is scanned; a pure rename of an old leaking file is only caught if it was already caught before (V: scanned at its old name earlier; U if that was ever incremental-only).
- History blind spot: leakcheck scans the tree, never history (V, `git ls-files`), full or incremental alike. A leak added and removed within one PR is invisible in both. No change from today.
- Base drift: if CI diffs against a stale base, files changed on main since are skipped; merge-base `...HEAD` diff (V in `changedSince`) avoids it, `PG_BASE` as a plain `before` sha does not on a squash-merge (U).
- A hand-edited allow-list entry is the real leak vector; (2) already forces a full scan on it.

## Always on, never incremental
Full scan: nightly; any rule/allow/manifest/workflow change; unknown base; before the public tree; before a release tag. Everything else in `checks` (hygiene content checks, gofmt, vet of leakcheck) keeps running per push.

## Expected saving
- U: about 85 s off each push/PR `checks` job (median 90 s to about 5 s); `checks` is on the critical path of a docs-only run (timing doc), so about 1.5 min of a roughly 2.5 min docs run. Rule-change PRs and nightly pay the full cost. Nothing saved in the merge queue unless step 4 changes.
- Cheaper alternative with no policy risk (U): speed up the full scan (blank only when needed, parallel files) and keep it always-on; likely 90 s to 30 s.

## Recommendation
Do the incremental option with 2 to 5, after making the nightly full scan real (step 3 first, so there is a safety net before the saving). Treat the scan speed-up as a separate, risk-free card.

## Owner decision needed
Accept that PR/push CI scans only changed files while the full scan runs nightly, on rule/allow/manifest changes, in the queue and before the public tree? Yes or no; and if yes, whether the queue's preflight becomes a full scan on every merge (safer, no saving there) or stays every 10th. The workflow edits (ci.yml, ci-nightly.yml) are protected paths: they would go out as an owner-applied patch.
