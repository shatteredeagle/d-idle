# 0.1.7 stable cut: rehearsal (2026-12-10)

> status: record of a dry run; nothing was tagged, pushed or dispatched. Plan: [didle-cut-0.1.7-from-rc.md](didle-cut-0.1.7-from-rc.md). Tags: V = run this session in a scratch clone (since deleted), S = derived, U = not run.

## Result

Option A works, with one docs-only conflict. Branch `release/0.1.7-rehearsal` off tag `didle-v0.1.6` (`1767faa24`), local only.

1. `git cherry-pick 18b1eaf42` (gatelaunch): clean (V). Adds the workflow step, `release/gates.json`, `tools/didle-gate-check.sh` and its test, one card.
2. `git cherry-pick a2032d8cd` (gateglobs, narrows G2 and G5 globs; the newest successor, V `git log 1767faa24..origin/main` on those paths): CONFLICT only in `docs/process/didle-promote-rc-to-stable.md`, which the rc tree does not have. Resolved with `git rm` of that file, `cherry-pick --continue` (V). The real cut must cherry-pick BOTH commits, or gates.json keeps the broad globs.
3. Metadata commit: `release/release.json` (0.1.7, seq 8, stable, new notes), `CHANGELOG.md` 0.1.7 section, `docs/releases/0.1.7.md` (from `0.1.7-draft.md`, title and status line changed). V.

## Checks (all V)

- Shipped code and data: `go run ./cmd/effcfg --digest-diff` and the #2715 ship digest tool do not exist on main (V grep), so I used `git diff --stat didle-v0.1.6..HEAD -- ':!docs' ':!CHANGELOG.md' ':!backlog'`: only `.github/workflows/didle-release.yml`, `release/gates.json`, `release/release.json`, `tools/didle-gate-check.sh`, `tools/didle-gate-check_test.sh`. No Go, no overlay, no features.json, no fork-pins. Metadata and gate tooling only.
- `tools/didle-release-meta.sh didle-v0.1.7 --dry-run`: version=0.1.7 seq=8 channel=stable prerelease=false min_from=0.1.0 data_schema=1; would run `gh release create didle-v0.1.7 <files> --verify-tag --draft --title "d.idle 0.1.7"`.
- `go run ./cmd/effcfg --app --check`: `effcfg: 12 features and 2 off items hold (config bfaf8094fdc6)`, equals gates.json `config_hash`.
- `tools/didle-gate-check_test.sh`: ok.
- `tools/didle-gate-check.sh didle-v0.1.7`, exit 1 "STABLE release blocked, 6 gate(s) MISSING":

```
G1  MISSING  Andariel kill, 8 of 10 seeds per class, shipping engine
G2  MISSING  8 h soak, Linux, shipped config
G3  MISSING  8 h soak, Mac, final bundle
G4  MISSING  Windows run of the exact bundle
G5  MISSING  Update path drill on a real client
G6  MET      Release files and manifest sanity (offline tests)
G7  MISSING  Baal-kill unlock detection verified
G8  MET      Release notes for this version
```

## Must exist before the real cut

Evidence files with the marker line, matching gates.json (marker only where the owner judged the gate met):
- G1 `docs/probes/andariel-table-*.md` with `GATE G1: MET`.
- G2 `docs/probes/linux-soak-0.1.6-rc-bound-*.md` or `linux-soak-0.1.6-standin-*.md` with `GATE G2: MET` (only `linux-soak-0.1.6-2026-12-09.md` exists today, no match).
- G3 `docs/probes/mac-soak-0.1.6-*.md` (only 0.1.5 files exist).
- G4 `docs/probes/windows-soak-0.1.6-*.md` (only `windows-smoke-2026-12-09.md`, no match).
- G5 `docs/probes/update-drill-real-*.md`.
- G7 `docs/probes/baal-unlock-*.md`.
- Or the owner waives gates by editing gates.json (decision quoted), per the plan section 2. Also: review the TBD lines in 0.1.7.md, and bump main's release.json in a normal PR.

## Workflow inputs (V workflow file)

Triggers: push of tag `didle-v*`, or `workflow_dispatch` with `tag` (existing tag, required) and `dry_run` (boolean, default true: build and verify only, no real-key signing, no release; sign and draft jobs are skipped).

## Owner commands (not run)

```
git fetch origin
git worktree add ~/code/d2lod-wt/rel017 -b release/0.1.7 didle-v0.1.6
cd ~/code/d2lod-wt/rel017
git cherry-pick 18b1eaf42 a2032d8cd     # drop docs/process/didle-promote-rc-to-stable.md on conflict
# metadata commit as above, plus gate evidence or waiver
git tag didle-v0.1.7 <sha> && git push origin release/0.1.7 didle-v0.1.7
# optional first: Actions, didle-release, run with tag=didle-v0.1.7, dry_run=true
# Mac run, approve the sign environment, read the draft, Publish
```
Order choice: a dry-run dispatch needs the tag to exist, so tag first.
