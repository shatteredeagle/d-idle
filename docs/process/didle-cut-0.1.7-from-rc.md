# Cutting d.idle 0.1.7 from the 0.1.6 rc code (2026-12-10)

> status: history. 0.1.7 and 0.1.8 were cut; the current cut list is cut-0.1.11-checklist.md. Original: analysis, docs only, nothing tagged, pushed or run. Tags: V = read or run this session (file, script or read-only `gh api`), S = derived from V lines, U = not shown. Target: classic 1.14d (no D2R facts). Owner decision 2026-12-10: stable 0.1.7 = the 0.1.6 rc contents (bot commit `1767faa24`, d2d `e882f88bd`, config hash `bfaf8094fdc6`) with only version 0.1.7, seq 8, channel stable and the notes changed. Companion: `docs/process/didle-promote-rc-to-stable.md`.

## Short answer

Cut from a release branch off `1767faa24` (option A). One metadata commit on top changes `release/release.json`, `docs/releases/0.1.7.md`, `CHANGELOG.md` and, to get the gate step into the workflow, brings in the already merged gate wiring (`18b1eaf42`, tooling only). Main cannot be tagged as is: it ships 6 changed Go files and one embedded JSON that the rc does not have (section 3).

## 1. Does the workflow need main or CI-green main?

No (V `.github/workflows/didle-release.yml`, read in full; V `gh api repos/shatteredeagle/d-idle/rulesets`).

- Triggers: `push` of a tag `didle-v*`, or `workflow_dispatch` with an existing tag. Every job checks out `refs/tags/<tag>` (V lines `ref: refs/tags/...` in `mac`, `mac-sign`, `build`, `sign`); the `draft` job checks out `needs.build.outputs.bot_commit`, which is `git rev-parse HEAD` of that tag checkout. No step runs `merge-base`, `branch --contains` or reads `main` or a CI status (V: grep for main, branch, ancestor found only the fork-run checks). The `sign` job refuses only when the tag now points elsewhere than the build (`git rev-parse HEAD` vs `BUILT`).
- Which workflow file runs: on a tag push, the file AT the tagged commit; on `workflow_dispatch`, the file on the branch you select (S, GitHub semantics; the docs say "Run workflow from main"). The rc commit does NOT contain the gate step (section 2), so a tag off the bare rc commit runs without gates (V: `git log 1767faa24..origin/main -- .github/workflows/didle-release.yml` is only `18b1eaf42`).
- Tag rulesets (V): ruleset "didle release tags" targets `refs/tags/didle-v*`, rules creation, update, deletion, non_fast_forward, bypass only repository role 5 (admin). No branch condition: the tagged commit may be on any branch or on none. Ruleset "releases" covers `tester-v*` and `release-*` (not ours). Only the owner creates the tag (already the rule).
- `tools/didle-release-meta.sh` (V) checks only that the tag equals `release.json` version, channel is stable or rc, and that rc has prerelease true. It derives `channel=stable`, `prerelease=false`, `seq=8` from the JSON.
- The binary is "the rc code" in the sense of the Go sources, not byte-identical: the ldflags embed `bundleVersion`, `version` and `botCommit=$(git rev-parse HEAD)` (V lines 58 and 112), so version strings and the bot commit hash differ by design. Anything printing the bot commit will show the 0.1.7 commit, not `1767faa24`; say so in the notes.
- Inputs that must be the same as the rc and are: `release/fork-pins.json` (fork tag `didle-line-20261209`, commit `e882f88bd`, run 48359079011, mac run 48359102245; V), `data/overlay/didle-v1`, `release/features.json`, `release/licenses` (V `git diff 1767faa24 origin/main` shows no change in any of these, nor `go.mod`/`go.sum`). Fork run artifacts expire after 90 days (V fork-pins doc); the run is from 2026-12-09, fine.

## 2. What "bound to the commit" means in the gate scripts

It does not mean the commit (V `tools/didle-gate-check.sh`, `release/gates.json`, workflow step "Release gates").

- The gate check reads files only. Evidence is matched by FILE NAME pattern (`docs/probes/linux-soak-{soaked}-*.md` and so on, `{soaked}` = `soaked_version` = `0.1.6`, `{version}` = the tag version) and, for G1 to G5 and G7, a marker line such as `^GATE G2: MET` inside each matching file. No script compares a commit hash with the tag commit.
- The one binding is the effective app config hash: the workflow runs `go run ./cmd/effcfg --app --check` and compares `.hash` with `release/gates.json` `config_hash` (V). I ran it (V, read-only) at `1767faa24` and at current main: both print `bfaf8094fdc6`, equal to gates.json. So that gate passes for the rc code with no edit.
- Consequence: evidence soaked on `1767faa24` is accepted for a tag that differs by a metadata commit as long as `gates.json` keeps `"soaked_version": "0.1.6"` (it does; leave it) and the files hold the marker. `{soaked}` is why `linux-soak-0.1.6-*.md` still matches when the tag is 0.1.7. The commit identity is documented by the evidence files themselves (e.g. the binding section of `docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md`: tag commit `1767faa24`, sha256 of the bundle).
- Current table for a stable 0.1.7 (V, I ran `tools/didle-gate-check.sh didle-v0.1.7` on main with a copy of release.json set to 0.1.7 stable, in a temp file only): G1 MISSING, G2 PARTIAL, G3 MISSING, G4 MISSING, G5 PARTIAL, G6 MET, G7 MISSING, G8 MISSING (no `docs/releases/0.1.7.md` yet); exit 1, "STABLE release blocked". No file in `docs/probes/` contains any `^GATE Gn: MET` line today (V grep). So with the gate step in the workflow, 0.1.7 stable cannot build until the owner's decision is recorded as evidence the script accepts. Ways, in order of honesty:
  1. Write one evidence file per gate that the owner decided carries over, each with the marker line AND the real verdict text (for example `docs/probes/andariel-table-carryover-2026-12-10.md` with a line `GATE G1: MET` only if the owner states it is met; otherwise it would be a false marker). Markers must not be added for gates that were not judged met: that is a fabricated pass (AGENTS.md honesty rule).
  2. If the owner instead waives gates for this cut, edit `release/gates.json` in the metadata commit (remove or re-scope the waived gates) with the owner's decision quoted in the commit message and in `docs/releases/0.1.7.md`.
  3. Leave the gate step out (cut from the bare rc commit plus metadata). This works mechanically but silently bypasses the check on stable; not recommended, and the owner should choose it explicitly.
  Which of the three is an owner decision; the doc cannot make it.

## 3. What differs between the rc and main (shipped paths only)

Method (V, run this session): `go list -deps` of the programs the workflow builds and packs (`cmd/didlebundle`, `cmd/d2bot`, `cmd/d2dview`, `cmd/didlepack`, `cmd/didlemanifest`, `cmd/d2sign`, `release/didlesign`, `cmd/effcfg`; 153 non-stdlib packages and 403 embedded files at main), then `git diff 1767faa24 origin/main` restricted to non-test `.go` files of those packages, their embedded files, `data/overlay/didle-v1`, `release/features.json`, `release/licenses`, `go.mod`, `go.sum`. (origin/main was `cf7282d0d`, 128 commits after the rc; it moves.)

Shipped code that differs (7 files, 59 insertions, 19 deletions):

| file | commit | change |
|---|---|---|
| `cmd/d2bot/glancewire_reset.go` | `2cfc31dda` placerwire | 17 lines |
| `cmd/d2bot/vaulttidy.go` | `2cfc31dda` placerwire | 4 lines |
| `internal/vaultkeep/keep.go` | `2cfc31dda` placerwire | Keeper.Placer and Footprint wiring |
| `internal/data/statdesc.go` | `741397dc6` stat35 | 28 lines, descfunc 17 and 18 wording |
| `internal/questboard/readiness.go` | resistown (`dde1ecd47`) | 20 lines, board resist floor from the code gate |
| `data/questboard/readiness.json` (embedded) | resistown | 5 lines |
| `internal/scenario/pgpage.go` | pgnight/parkstuck merges | 2 lines |

Everything else that moved since the rc is tests, docs, backlog cards, `tools/` and the workflow (gatelaunch). `tools/macsoak.sh`, `tools/updatedrill.sh`, `soakh4` and the harness changes are not in the bundle. S: placerwire and resistown change play behaviour (item placement, resist floor), so main is NOT the code the rc soaks covered; `git diff 1767faa24..main -- <those paths>` is not empty, which rules out option B as stated.

## 4. Options ranked

**A. Release branch off the rc commit (recommended).** Exactly the soaked sources, plus metadata. Cost: the workflow and gate files at that commit are the rc's; cherry-pick the gate wiring so the stable build is gated (V: `git cherry-pick --no-commit 18b1eaf42` applies cleanly on `1767faa24`, tried in a scratch worktree, then discarded; it adds the workflow step, `release/gates.json`, `tools/didle-gate-check.sh` and its test, one card file; no shipped code). Risk: the release branch is not in the merge queue, so main still says `0.1.6 rc` until a separate main commit bumps it (below); and the tag commit is on a branch that CI does not run on (preflight is not run on it; the workflow's own gates and tests run).

Commands (owner or an agent in a worktree; the tag push and everything after is the owner's):

```
git fetch origin
git worktree add ~/code/d2lod-wt/rel017 -b release/0.1.7 didle-v0.1.6      # = 1767faa24
cd ~/code/d2lod-wt/rel017
git cherry-pick 18b1eaf42                                                    # gate step, gates.json, gate-check (tooling only)
# metadata commit: edit these, nothing else
jq '.version="0.1.7"|.seq=8|.channel="stable"|.notes="<0.1.7 notes>"' release/release.json > /tmp/r.json && mv /tmp/r.json release/release.json
$EDITOR docs/releases/0.1.7.md CHANGELOG.md   # notes: same build as 0.1.6, stable; keep the "0.1.4 needs one manual reinstall" line
# gate evidence or waiver per section 2, option 1 or 2, then:
git add -A && git commit -m "d.idle 0.1.7: stable, same code as the 0.1.6 rc (version, seq, channel, notes)"
# prove the shipped code is the rc's: must print nothing
git diff --name-only 1767faa24..HEAD | grep -vE '^(release/(release|gates)\.json|docs/|backlog/|CHANGELOG\.md|\.github/workflows/didle-release\.yml|tools/didle-gate-check(_test)?\.sh)$'
go run ./cmd/effcfg --app --check --out /tmp/eff.json >/dev/null && jq -r .hash /tmp/eff.json    # bfaf8094fdc6
bash tools/didle-release-meta.sh didle-v0.1.7 --dry-run                      # channel=stable prerelease=false seq=8
bash tools/didle-gate-check.sh didle-v0.1.7                                  # must exit 0
# OWNER from here
git tag didle-v0.1.7 HEAD && git push origin release/0.1.7 didle-v0.1.7     # tag push starts the build (admin bypass of the tag rule)
```

Then the steps 7 to 10 of `didle-promote-rc-to-stable.md` (approve `sign`, read the draft, Publish). A dry run first: dispatch `didle-release` with `tag=didle-v0.1.7`, `dry_run` true (needs the tag to exist; the owner decides the order). Also put the same release.json bump on main in a normal PR (`release.json` version 0.1.7, seq 8, stable, notes; `docs/releases/0.1.7.md`) so main does not later build a lower seq; this does not change the tagged commit.

**B. Cut from main.** Only valid if section 3's diff is empty. It is not (7 shipped files). To use it anyway you would revert those 7 files on a branch, which is A with extra steps and a tree that matches neither main nor the rc. Not recommended; re-check with the section 3 method if main is quiet later (`git diff --stat 1767faa24 <main> -- cmd internal data/questboard data/overlay release`).

**C. Re-soak.** Tag main (or a branch with the 7 files) and rerun the soaks and drills (G1 to G5 live on Linux, Mac M4, Windows; `didle-promote-rc-to-stable.md` section 1). Correct if the owner wants placerwire and resistown in 0.1.7, otherwise it discards the carried-over evidence and costs days (Mac and Windows 8 h soaks). Pick this only if the owner reverses the 2026-12-10 decision.

## 5. Open questions

- Gates: option 1, 2 or 3 of section 2 (owner). G1, G3, G4 and G7 have no evidence in the repo; the decision "evidence carries over" does not create evidence for gates the rc never passed.
- Whether the release branch should be pushed (S: the tag push alone uploads the commit; a branch only keeps it reachable and diffable).
- U: that `workflow_dispatch` from main on the 0.1.7 tag (re-run after a failed draft) behaves: main's workflow then runs against the tag checkout; the gate step is the same in both, so it should.
