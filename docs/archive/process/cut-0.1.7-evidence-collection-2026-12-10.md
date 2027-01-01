# 0.1.7 cut: evidence collection checklist (2026-12-10)

> status: checklist for the coordinator, 2026-12-11 morning; nothing in it was run by the author. Tags: V = read in the named file on origin/main this session, U = not shown or estimate. Target classic 1.14d (no D2R facts). Companions: `cut-0.1.7-commands-2026-12-10.md` (branch `agent/cutcmds`, not yet merged; owner commands), [gate-evidence-plan-2026-12-10.md](../../process/gate-evidence-plan-2026-12-10.md), [didle-promote-rc-to-stable.md](../../process/didle-promote-rc-to-stable.md), [ADR 0037](../../adr/0037-release-gates-and-night-window.md).

## 0. Rules that shape everything

- V (cutcmds doc): `tools/didle-gate-check.sh` reads evidence from the TAG's own tree. Every evidence doc must be committed on `release/0.1.7-prep` (local, worktree `~/code/d2lod-wt/cut017`, rooted at tag `didle-v0.1.6`) before the tag. Docs-only commits there.
- V: the tag-rooted branch does NOT contain the generators (`tools/linuxsoak-gate-evidence.sh`, `tools/macsoak-gate-evidence.sh`, `tools/provingground/andyrecert.py`, `tools/updatedrill.sh`). They exist on origin/main only (V `git cat-file` on origin/main; the local `main` ref of the main checkout was stale on 12-10, run `git fetch` first). Run the generators from a worktree on origin/main, then bring the produced file to the release branch (section 6). Local `main` and the tag lack them: do not run them from `cut017`.
- V (`release/gates.json`, marker `^GATE Gn: MET`): MET needs every glob to match a file and every matched file to hold the marker at column 0. A `GATE Gn: PARTIAL` line is allowed and keeps the gate PARTIAL. Never hand-edit PARTIAL into MET; the generator prints the verdict.
- V (ADR 0037 item 5, `release/gates.json`): evidence binds to bundle sha256 `997cf512...` (Linux) and `9860ced3...` (Mac darwin tarball), bot commit `1767faa24`, config hash `bfaf8094fdc6`. The generators check the binding lines of `samples.log` against those defaults (env `BIND_SHA`, `BIND_BOT`, `BIND_CFG` override); a run on other bytes prints PARTIAL.
- Fresh evidence worktree for the generated docs (one branch, queued so main also gets them): `cd ~/code/d2lod-bot && git fetch && git worktree add ~/code/d2lod-wt/evid017 -b agent/evid017 origin/main`.

## 1. Due times (EST, 2026-12-10 to 12-12; U unless noted)

| evidence | producer run | ends | doc can be written | gate file |
|---|---|---|---|---|
| G3 Mac | run F stand-in (and run C, shipped config) on the M4 | run F 01:37 on 12-11 (brief) | right after 01:37 (needs the fetch) | `docs/probes/mac-soak-0.1.6-*.md` |
| G2 stand-in | run E, Linux, `~/.cache/linuxsoak5/run-E` (launcher `linuxsoak5w`, armed about 22:00; V sheet `standin-soak-tonight-2026-12-10.md`: the launcher waits until 00:00 EST, `--hours 8`, ttl 29400 s) | about 06:00 to 08:10 (brief 06:00-08:00; sheet 08:10) | after the `stop exit` line in `samples.log` | `docs/probes/linux-soak-0.1.6-standin-*.md` |
| G1 Andariel | `andyrecert.sh drain`, window 00:00 to 08:15 (brief; V runbook default `ANDY_WIN_END` 08:30) | night 1 ends 08:15 | report any time, but see the night-count warning in 2. | `docs/probes/andariel-table-*.md` |
| G5 update drill | owner, on a real client, whenever | owner | after the owner pastes the output | `docs/probes/update-drill-real-*.md` |

## 2. G1 Andariel table

- Produced by: V `docs/probes/andyrecert-runbook.md`: `ANDY_SLOTS=4 tools/agentrun.sh andyrecert --ttl 86400 -- tools/provingground/andyrecert.sh drain` (with `PG_D2D_BIN`, `PG_DATA`, `PG_HERO_CORPUS` exported, engine pin `e882f88b`). Results land in `~/.cache/andyrecert/sum/<row>-<seed>/` (`RUN.txt` with an `rc` line = done).
- Warning (S from the runbook cost line): one Sorceress run costs 318 to 490 wall min, so night 1 yields about 4 of the 10 Sorceress runs; the table needs 10 valid runs per class. Expect `GATE G1: PARTIAL (... INCOMPLETE)` on 12-11 and MET no earlier than the morning of 12-12 (U, matches `gate-evidence-plan` section 1). A run alive at the window end is killed with no `rc` line (not a try).
- Command (V `andyrecert.py` header; run in the evid017 worktree on origin/main; reads files only):
  ```
  python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-e882f88b-$(date +%F).md
  ```
  Without `--ledger` no run reads Earned and the gate stays PARTIAL. `--out DIR` defaults to `~/.cache/andyrecert/sum`. `<ledger.jsonl>`: the Proving Ground ledger of the worker host (U where it lives; the runbook only says `<ledger.jsonl>`).
- Prints `Paladin: kills x of 10`, `Sorceress: kills x of 10` and the `GATE G1:` line; the written file carries the line at column 0.
- Pass rule (V `andyrecert.py` constants `NEED=10, KILLS=8`; V ADR 0037 item 2; V gates.json title): MET needs 10 valid runs per class and at least 8 counted kills in each. A kill counts only with `boss_killed` ok, ledger label Earned, writes after start 0 and engine = the shipped pin. VOID runs (no measured event, other engine) are skipped and replaced by spares in order (Paladin 6120-6123, Sorceress 6130-6133). The judge counts Earned only: a Verified-label kill is a miss (V `judge_run`).
- 7 of 10 fallback: NO recorded rule (V: ADR 0037 and the promote doc state only 8 of 10; the promote doc section 1 even lists Paladin 7 of 10 as "does NOT meet"). A 7-of-10 result writes PARTIAL; accepting it would be an owner waiver of G1, recorded in the commit message and in `docs/releases/0.1.7.md` (cutcmds doc, "If the owner instead waives a gate"). Flag, do not decide.
- Scope (V gate-evidence-plan, G1): only Paladin and Sorceress are judged; stable notes must not claim Amazon or Barbarian kills.

## 3. G2 Linux stand-in soak

- Produced by: run E (see the due table). Check it ended: `tail -40 ~/.cache/linuxsoak5/run-E/out/samples.log` shows `stop exit` and sample 48 of 48; `tools/agentreap.sh --list` must be empty afterwards.
- Command (V script exists on origin/main, `tools/linuxsoak-gate-evidence.sh`, 91 lines; reads files only; accepts RUN_DIR or its `out/`):
  ```
  RUN_DATE=2026-12-11 tools/linuxsoak-gate-evidence.sh ~/.cache/linuxsoak5/run-E > docs/probes/linux-soak-0.1.6-standin-2026-12-11.md
  ```
  The file name must match `linux-soak-0.1.6-standin-*.md` (gates.json); set `RUN_DATE` to the real date if later. The output starts with a `> status: DRAFT` line telling you to check numbers and add "Things to know": edit that line only, never the `GATE G2:` line.
- Pass rule (V script header and ADR 0037 item 1, 4): the stand-in must plan at least 8 h and 48 samples, take every sample, stop cleanly, show no `TRIPWIRE:` line, have verdict criteria 1-6, 8, 9 PASS and 7 not FAIL, final clvl at least 14 (`TRIP_H8_CLVL`; the h4 floor is record-only), and the binding lines must equal sha `997cf512...`, bot `1767faa24`, cfg `bfaf8094fdc6`. Otherwise `GATE G2: PARTIAL (reason)`. A final clvl under 14 fails it (U: the 12-09 run reached 13).
- The other G2 file `linux-soak-0.1.6-rc-bound-2026-12-10.md` already carries `GATE G2: MET` (V grep); the gate is MET only with both.
- Check the verdict yourself too: `tools/macsoak.sh --verdict-only ~/.cache/linuxsoak5/run-E/out` (the script uses `TRIP_SHIPPED=0`).

## 4. G3 Mac soak

- Produced by: the M4 runs of `~/macsoak-0.1.6/run-C` (shipped config) and `run-F` (stand-in, replaces the aborted run D). Per the brief run F ends 01:37 on 12-11.
- Fetch (V script header; copies both `out/` folders; read-only; needs the Mac worker's labrun name in `MAC_LABRUN_HOST`, no default):
  ```
  MAC_LABRUN_HOST=<mac worker> STANDIN_RUN=F tools/macsoak-gate-evidence.sh --fetch      # into ~/.cache/g3prep/final/run-C and run-F
  ```
- Evidence (V script; `STANDIN_RUN` affects only `--fetch`, the judge takes two directories):
  ```
  RUN_DATE=2026-12-11 tools/macsoak-gate-evidence.sh ~/.cache/g3prep/final/run-C ~/.cache/g3prep/final/run-F > docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md
  ```
  (name hint in the output: `mac-soak-0.1.6-rc-bound-<date>.md`, matches `mac-soak-0.1.6-*.md`). Edit only the DRAFT status line.
- Pass rule (V script header): C passes when the playcap line `parked=true` was seen, criteria 1, 3, 4, 5, 6, 9 PASS, 7 not FAIL, 8 PASS, no-stall PASS or UNKNOWN-with-park; D/F counts only as a full 8 h run (planned samples x interval at least 8 h, all samples, clean stop) with no `TRIPWIRE:` line and no FAIL in criteria 1-4, 8, 9; both runs bound to bundle sha `9860ced3...`, bot `1767faa24`, cfg `bfaf8094fdc6`. Else `GATE G3: PARTIAL (reason)`. If run F is not finished at the time, PARTIAL with "run not finished": wait, then rerun.
- Owner question (V gate-evidence-plan G3): the soaked darwin tarball must be the bytes that ship; a notarized dmg that differs makes G3 a re-soak.

## 5. G5 update drill on a real client

- Gap (V): `update-drill-0.1.5-to-0.1.6-2026-12-10.md` (PARTIAL, 0.1.5 has no `DIDLE_UPDATE_BASE`) and `update-drill-standin-2026-12-10.md` (PARTIAL, throwaway key) do not match the gates.json glob `update-drill-real-*.md`; none of the real file exists. `tools/updatedrill.sh` is a loopback harness; it refuses a 0.1.5 bundle (V line 49) and does not write an evidence doc. G5 evidence is hand-written from the owner's output.
- Circularity (V `gh release view didle-v0.1.6`: `isDraft: true, isPrerelease: true`): the real feed has no published 0.1.6 yet, and the 0.1.7 draft exists only after the tag, which needs the evidence. A real 0.1.5 to 0.1.6 drill therefore needs the owner to Publish the 0.1.6 rc first (Neo checklist item 15), or the owner waives or defers G5 to a post-publish check (promote doc section 3 step 9 lists the post-publish drill). Flag for the owner: choose one.
- The owner's drill (V `docs/releases/0.1.6-neo-checklist.md` item 14, macOS; the Linux form is the same): install 0.1.5, quit, set `"update_channel": "rc"` in `DATA/didle.json`, `shasum` `DATA/save`, `active-char`, `didle.json`, then `./didle --update --check`, `./didle --update` (answer y), restart, `./didle --version`, `shasum` again, `./didle --rollback`, `./didle --version`, `shasum` again.
- Paste for the doc (U which the author needs; this list is the minimum for the pass rule): (1) platform and OS version; (2) the sha256 of the 0.1.5 bundle used and `didle --version` before; (3) the full output of `--update --check` and `--update`; (4) `didle --version` after; (5) the three `shasum` lists before, after update, after rollback; (6) the `--rollback` output and version after; (7) which feed (published 0.1.6 pre-release, or the 0.1.7 draft) and the release URL.
- Doc to write: `docs/probes/update-drill-real-linux-2026-12-11.md` (or `-macos-`), shaped like the existing drill docs (V): title, a `GATE G5:` line at column 0 right under it, status banner, tags, inputs, per-assertion table (version old, check names new, update stages and applies on restart, data hashes equal, active-char equal, rollback returns old version and data equal). Line form (V gate-evidence-plan G5): `GATE G5: MET (real <old> client updated to <new> through <the real feed or the draft assets>, data/ hashes equal, rollback ok, platform <linux|macos|windows>)`. Write MET only if every assertion holds in the pasted output; any miss gives `GATE G5: PARTIAL (...)`.
- Agent aid: with real 0.1.6 assets of a draft, `tools/updatedrill.sh --old didle-0.1.6-linux-x86_64.tar.gz --assets <draft dir> --new-version 0.1.7 --channel rc` (V usage) exercises the shipped client; its exit 0 and "ALL PASS (writes after start: 0)" line may be quoted, but it is a loopback of the draft assets, not the real feed (U whether that is enough for "real client"; the owner decides).

## 6. Bringing a doc onto `release/0.1.7-prep`

For each produced file (commit it first in the evid017 worktree on branch `agent/evid017`, docs only, so the same text reaches main):
```
cd ~/code/d2lod-wt/evid017
git add docs/probes/<file> && git -c user.name=Claude -c user.email=noreply@anthropic.com commit -m "evid017: <gate> evidence"   # trailer as in AGENTS.md; run tools/preflight-local.sh before queueing
cd ~/code/d2lod-wt/cut017
git status --short                                   # empty
git checkout agent/evid017 -- docs/probes/<file>     # checkout the file from the branch tip; or: git cherry-pick <commit> (clean: docs-only, new files)
git -c user.name=Claude -c user.email=noreply@anthropic.com commit -m "0.1.7: G<n> gate evidence"
```
`git checkout <branch> -- <file>` is the safer form (the branch is rooted at the tag, main's other changes stay out; cherry-pick of a new file also applies cleanly but pulls the commit message). Check `git diff --stat didle-v0.1.6..HEAD -- . ':!docs' ':!backlog' ':!CHANGELOG.md'` still shows only workflow, gates.json, release.json and the gate scripts. Queue the evidence branch like any other (`cd ~/code/d2lod-ops && tools/mergeq.sh add agent/evid017 --card <card>` in the background).

## 7. Final check and the owner steps

```
cd ~/code/d2lod-wt/cut017
tools/didle-gate-check.sh didle-v0.1.7        # must exit 0: G1 G2 G3 G5 MET, G4 G6 G7 G8 already MET
go run ./cmd/effcfg --app --check             # config bfaf8094fdc6
tools/didle-release-meta.sh didle-v0.1.7 --dry-run   # channel=stable prerelease=false seq=8
```
Any gate not MET: show it to the owner; a waiver is the owner's (gates.json edit plus the quote, cutcmds doc). Then, owner only (V cutcmds doc and promote doc section 3):
1. `git tag didle-v0.1.7 HEAD && git push origin release/0.1.7-prep didle-v0.1.7` (the push starts the didle-release workflow; tags are ruleset-protected, admin bypass).
2. Optional dry run (Actions, `didle-release`, `tag=didle-v0.1.7`, `dry_run=true`).
3. The Mac job runs; the owner approves the `sign` environment after reading the job summary; Mac notarization and signing (`mac-sign`) is the owner's (Apple credentials).
4. Read the draft release: SHA256SUMS, `MANIFEST.json.sig`, the asset list; press Publish.
5. A normal PR bumping main's `release/release.json` to 0.1.7 seq 8 stable and adding `docs/releases/0.1.7.md`; post-publish drill (G5 follow-up if it was deferred); tell testers.
