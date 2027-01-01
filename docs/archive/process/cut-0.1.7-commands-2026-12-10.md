# 0.1.7 stable cut: owner command list (2026-12-10)

> status: command list, nothing in it was run by the agent beyond the checks marked V. Plan: [didle-cut-0.1.7-from-rc.md](../../process/didle-cut-0.1.7-from-rc.md), rehearsal: [cut-0.1.7-rehearsal-2026-12-10.md](../../process/cut-0.1.7-rehearsal-2026-12-10.md). Tags: V = run on the local branch, U = not run.

## State of the release branch

Local branch `release/0.1.7-prep` in `~/code/d2lod-wt/cut017`, off tag `didle-v0.1.6` (`1767faa24`), never pushed. Commits on top: gate wiring (`18b1eaf42`, `a2032d8cd`, `5eac29141` for the G4 smoke glob; the promote doc dropped because the rc tree lacks it), the gate evidence docs copied from main (docs only), and one metadata commit (release.json 0.1.7 seq 8 stable, CHANGELOG, `docs/releases/0.1.7.md`). `shipdigest` (`20007b447`) is NOT included: it changes Go in `cmd/effcfg` and `internal/effcfg`.

Gate table now (V `tools/didle-gate-check.sh didle-v0.1.7`, exit 1, stable blocked):

| gate | state | closes with |
|---|---|---|
| G1 Andariel table | MISSING | `docs/probes/andariel-table-*.md` containing `GATE G1: MET` |
| G2 Linux soak | PARTIAL | `gates.json` lists two globs and the script wants a file for each: the rc-bound file is MET, `docs/probes/linux-soak-0.1.6-standin-*.md` does not exist. Either write that file with `GATE G2: MET` or the owner reduces the G2 `files` list to the rc-bound glob |
| G3 Mac soak | MISSING | `docs/probes/mac-soak-0.1.6-*.md` containing `GATE G3: MET` |
| G4 Windows smoke | MET | `windows-smoke-0.1.6-2026-12-10.md` |
| G5 update drill | MISSING | `docs/probes/update-drill-real-*.md` containing `GATE G5: MET` (the stand-in drill is PARTIAL by its header) |
| G6, G7, G8 | MET | offline tests, `baal-unlock-faithful-2026-12-10.md` (synthetic save), `docs/releases/0.1.7.md` |

Evidence is read from the TAG's own tree (the script reads files in the checkout), so every evidence file must be committed on the release branch before the tag. Main is not consulted. The only commit binding is the config hash `bfaf8094fdc6` (V: `go run ./cmd/effcfg --app --check` prints it on the branch).

## Commands

```
cd ~/code/d2lod-wt/cut017
git status --short                    # empty
# 1. close the gates: add evidence files on this branch (marker line only where the verdict is real), commit them
#    G1, G3, G5 as in the table; G2 per the table
git add docs/probes && git commit -m "0.1.7: gate evidence"
# 2. checks
git diff --stat didle-v0.1.6..HEAD -- . ':!docs' ':!backlog' ':!CHANGELOG.md'   # only workflow, gates.json, release.json, gate-check scripts
go run ./cmd/effcfg --app --check                      # config bfaf8094fdc6
tools/didle-release-meta.sh didle-v0.1.7 --dry-run     # channel=stable prerelease=false seq=8
tools/didle-gate-check.sh didle-v0.1.7                 # must exit 0 (no MISSING)
# 3. tag and push (owner only; admin bypass of the tag rule)
git tag didle-v0.1.7 HEAD
git push origin release/0.1.7-prep didle-v0.1.7        # the tag push starts the didle-release workflow
# 4. optional dry run: Actions, didle-release, Run workflow, tag=didle-v0.1.7, dry_run=true
# 5. Mac job runs; approve the `sign` environment; read the draft release; check SHA256SUMS and MANIFEST.json.sig
# 6. Publish the draft (owner)
# 7. a normal PR bumping main's release.json to 0.1.7 seq 8 stable and adding docs/releases/0.1.7.md
```

If the owner instead waives a gate: edit `release/gates.json` on the branch, quote the decision in the commit message and in `docs/releases/0.1.7.md` (Release gates section).

The release branch is never queued for the merge queue.
