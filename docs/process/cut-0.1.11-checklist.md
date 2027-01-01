# Cutting d.idle 0.1.11: what it needs today and the owner-go checklist

> status: checklist, docs only (card rel0111prep, TASK-75967), written 2026-12-27 from origin/main `72405e3dbe`. Nothing here was tagged, pushed, published or dispatched; no workflow ran; the game was not touched. Tags: V = read or run in this session (source named), S = secondary (a doc or card), U = not checked. Last tag: `didle-v0.1.10` (2026-12-15, commit `adab1db810`). Method of the prior cuts: [cut-0.1.8-plan](cut-0.1.8-plan-2026-12-10.md), [cut-0.1.7-owner-checklist](cut-0.1.7-owner-checklist-2026-12-11.md); the mechanics are in [self-update-didle](../self-update-didle.md).

> Q23 (owner 2027-01-02): DROP the rc channel; there is one stable channel. Release pages should say rc is being dropped; the plan card is with lane-ops, workflow changes are owner patch files. Until that lands, the rc text below describes today's release flow (decisions.md late-recorded 2026-12-27 line: option B, label "preview", wire value rc).

> Superseded 2027-01-02 (rcdrop answers): 0.1.12 is the first stable release; waivers are per tag in `release.json`; a STALE or MISSING class blocks the release (no rc exemption); G6 and G8 are never waivable; only the owner tests. Rule 4's "does not block rc" and section 3's "rc only warns" are history for 0.1.11. ui-mac runs on the hosted macos-15 runner again since 2026-12-27, so the `labmac-1` and `DIDLE_UI_PACK` steps here are superseded (UNVERIFIED whether `DIDLE_UI_PACK` is still read).

## Owner steps, in order (the short list; the sections below carry the detail)

1. Choose the channel (rc chosen and published 2026-12-27, option B label 'preview'; rc is being dropped, Q23 banner above).
2. Decide the Andariel gate G1 (section 0b: 8 of 10 earned kills for each of the seven default-build classes; a waiver is the owner's call).
3. Start the `labmac-1` runner and set the repository variable `DIDLE_UI_PACK=true`.
4. Add a required reviewer on the environment `app-release` (none today: a `didle-v*` tag signs unattended).
5. Dispatch the dry run (`ref` = the merged release commit).
6. GO 1: read the dry-run result and the gate evidence; say go or no-go before the tag.
7. Create the tag `didle-v0.1.11` (admin only, per the tag ruleset).
8. GO 2: read the draft release's asset list; say go or no-go before Publish.
9. Press Publish (0.1.10 went out with the pre-release flag off: check the flag).
10. Bump `release/release.json` (0.1.11, seq 12) and the pins through a PR.

**Published 2026-12-27 (owner):** steps 7 (tag `didle-v0.1.11` on `e7d75780074b`) and 9 (Publish, as a pre-release) are done; the post-publish steps are in the section "Post-publish" at the end. Steps 1 to 6 and 8 and 10 are not re-checked here (U).

## 0. Read this first (the three things that can bite)

1. **Signing is unattended.** The environment `app-release` holds the secret `D2SIGN_PRIVATE_KEY` and has NO required reviewer (V: `gh api .../environments/app-release` today shows one protection rule, `branch_policy`, nothing else). So the `sign` job runs without a person the moment a tag `didle-v*` exists. What limits it: only a repository admin can create such a tag (V: ruleset "didle release tags", rules creation/update/deletion/non_fast_forward, only bypass actor is the Admin role). It is the owner's key and tag, but a stray tag still signs. Recommended before the real tag: Settings, Environments, app-release, Required reviewers (owner). The draft release is still only a draft: a person presses Publish.
2. **The Mac window runner is offline.** `DIDLE_UI_PACK` is `false` today (V: `gh variable list`, set 2026-12-16 after the 0.1.10 cut). With it on, the job `ui-mac` needs the self-hosted runner `labmac-1`, which GitHub reports `offline` right now (V: `gh api .../actions/runners`). With the pack on and the runner off the run FAILS ("DIDLE_UI_PACK is on but job ui-mac never appeared", workflow lines 174 to 196). With the pack off the tars have no app window.
3. **The earned Andariel gate is an owner decision, not a tooling step** (section 3, G1).

## 0b. G1 rule for 0.1.11 (FINAL owner rules, owner popup 2026-12-27)

These rules are final; the checklist below follows them.
1. **Per class, not aggregate.** All SEVEN classes that have a SoloLeveling default build need 8 of 10 earned Andariel kills EACH, on fresh seeds, runner-judged. It is not 5 of 10 (that was the 0.1.9 reading) and not a pooled count over classes. "Earned" is `docs/process/run-labels.md` section 1: a clean run (runner GREEN or RED, zero writes after the start observed, a registered seed, a clean tree, the commit on origin/main), a fresh hero, items from play, `gearDecisions` 1 and `gearScore` 1.
2. **The evidence pin.** The commit the evidence ran on (the pin) may differ from the tagged commit only by non-code files: docs, notes, the version bump, `release/release.json`, `ui/pubspec.yaml`. Nothing that changes the config hash or touches any Go or data path. The pin is main after the decision-log merges and is the release candidate commit.
3. **Principle.** A new version does not by default clear previous evidence; it does only when there are signs the class may be affected (the 2026-12-20 G1 line of docs/decisions.md, amended 2026-12-27; it was line 273 when this was written).

4. **Per-class state: MET, STALE or MISSING** (owner decision 2026-12-27). MET: earned evidence plus an impact note saying it stands. STALE: the class was cleared once on an older pin and its impact note (`docs/probes/g1-impact-<class>-<date>.md`) holds the line `verdict: must be re-run`. STALE does NOT block channel rc (the gate check and `data/seeds/check.py` print it and warn) and BLOCKS channel stable (`tools/didle-gate-check.sh` exits 1; `python3 -I data/seeds/check.py --channel stable` exits 1). MISSING: no evidence, unchanged. Every STALE class gets one low-priority re-run backlog card so it is not forgotten (the lead of the owning lane files it when the note is written; it closes when the re-run lands a new MET). The gate check reads the state from `release/gates.json` G1 `classes` (files, optional `marker`, optional `impact_note`); the entry that records Paladin STALE and the other six classes MISSING is `docs/process/g1-stale-gates.patch` (the owner or the coordinator applies it: `git apply docs/process/g1-stale-gates.patch`; `release/gates.json` is protected). Paladin today: 10 of 10 earned at pin `cf5d8010d9`, impact note verdict "must be re-run", so STALE.
Gate file: `release/gates.json` entry G1 and a probe doc line `GATE G1: MET` under `docs/probes/`. Both are protected paths: the owner or the coordinator applies them, an agent does not. The app version for the window (`ui/pubspec.yaml` to `0.1.11+1`) is card uipubver (TASK-75969, branch agent/uipubver).

### FINAL test for "signs it may be affected" (owner confirmed 2026-12-27, exactly as proposed)
A class's older earned evidence stays valid unless one of these holds:
- (i) a merge since that evidence's pin touched that class's behaviour paths: combat, town, nav or boss rows, the class profile, build or plan data, knobs that default on, or anything that moves the class's effective config (`go run ./cmd/effcfg --app`, and a per-class effective-config diff between the pin and the candidate);
- (ii) a lab run shows a regression signal: a drop in kill rate, a new stall class, or a red canary.

Who judges: the lead of the owning lane writes a per-class impact note (the diff of touched paths since the pin, and a verdict: stays valid or must be re-run); lane-lab confirms. Where to keep the notes (owner, 2026-12-27): `docs/probes/g1-impact-<class>-<date>.md`.

First note: `docs/probes/g1-impact-paladin-2026-12-27.md` (lane-lab writes it through its own card; not on main when this was written). The seed checker (`data/seeds/check.py`, card g1consist) accepts a carried-forward release result only when its `impact_note` is an existing file of this name form.

### Rule text elsewhere that still says "one attempt per code version" or "older kills never count"
NOT EDITED here; the owner or coordinator decides what to change. Line numbers read on origin/main (V, `git show origin/main:<path>`, 2026-12-27):
- `GLOSSARY.md` line 321 ("8 of 10 fresh seeds per class, one attempt per code version").
- `data/seeds/heldout.json` line 16 (`"attempts": "one attempt per code version"`), `data/seeds/check.py` line 81 (code that REJECTS a second attempt: "a release result is one attempt per code version (attempts: 1)") and `data/seeds/test_check.py` line 6 (the test fixture with that wording). A second attempt cannot be recorded until this code changes.
- `docs/process/variable-control.md` line 22 (first-release pass rule, one attempt per code version).
- `release/gates.json`: the `config_hash` note and the hash-bound evidence it implies; hash-bound evidence statements in `docs/probes/andariel-gate-readiness-2026-12-10.md` line 103 and `docs/process/barbarian-0.1.9-card-spec-2026-12-10.md` line 137 (a hash-moving change invalidates all earlier evidence). Also the 2026-12-20 G1 line of `docs/decisions.md` (amended 2026-12-27; it was line 273 when this was written; 2026-12-20, "one attempt per code version") is the line card g1decision amends.

## 1. State today (answers a to e)

### a) CI state of main (V, `gh run list --branch main`, 2026-12-27 about 15:30 UTC)
- Last 40 `ci` runs on main: no failure; the newest finished ones are green, one is in progress for the newest commit (a status-sync commit). `hygiene-baseline` is green on every recent push. Four runs show `cancelled` (superseded by a newer push; normal in the queue).
- Red main: none now. The last red `ci` runs on main were on 2026-12-26 (`mainred`, `builddrift3`, `tslogminute`); they are older than the 40-run window and were fixed.
- Branch protection lists no required status checks (V: the API returns no `required_status_checks`; U what the merge queue enforces beyond that). Before cutting, re-run `gh run list --branch main --workflow ci --limit 5` and wait for a green tip: the tag must sit on a commit whose `ci` is green.
- Offline gates run here: `go run ./cmd/effcfg --app --check` prints config `62af564c9e15`, equal to `release/gates.json` `config_hash` (V). If a card changes the shipped config before the cut, re-pin both in the same commit.

### b) Who builds what, and which hosts are up
- All release archives are built by GitHub Actions, not by the lab: Linux tar and Windows zip on `ubuntu-latest`; the Mac tar.gz and the notarized dmg on `macos-15` (jobs `mac`, `mac-sign`); the Flutter window for Linux on `ubuntu-24.04` (`ui-linux`); the Flutter window for Mac on the self-hosted runner `labmac-1` (`ui-mac`); ffmpeg for Mac on `macos-15` (`ffmpeg-mac`). V: `runs-on` lines of `.github/workflows/didle-release.yml`.
- Lab hosts matter only for gate evidence and the UI gate run (`labrun hosts`, V, read-only): the worker host (16 cores) is up but heavily loaded; the lab Mac mini is up (Xcode present); the Windows PC is up and was busy with a job; the cloud builder is stopped (opt-in, costs money, not needed; do not start it). The Mac runner process `labmac-1` is offline although the Mac mini is up (the runner service needs starting: U how, owner/lab).
- The fork pin is `didle-line-20261209` (commit `e882f88bd1`, run `48359079011`); the build job refuses unless that run is green and at the pin. Fork artifacts expire after 90 days (S: self-update-didle), so about 2027-03-08.

### c) Release notes: how they are produced
- There is no generator. The 0.1.10 notes were written by hand by an agent from `git log didle-v0.1.9..origin/main` and the dry-run facts of the coordinator brief (V: the comment at the bottom of `docs/releases/0.1.10.md`). The workflow's draft body is a fixed line ("Draft. Read the asset list and MANIFEST.json before publishing."); the published 0.1.10 body is the notes file pasted in by the person who published (V: `gh release view didle-v0.1.10`).
- Two texts carry notes: `docs/releases/<ver>.md` (the full text, pasted into the release body) and the one-paragraph `notes` string in `release/release.json` (shown in the manifest and the updater).
- For 0.1.11 the draft is [../releases/0.1.11.md](../releases/0.1.11.md), built from the 1046 branches merged since the tag and their cards' `result:` lines (filtered to ui, bot and hero cards). Its claims are mostly "merged, not verified live".
- The gate table: `tools/didle-gate-check.sh didle-v0.1.11` (reads `release/gates.json`; for the rc channel it only warns).

### d) Each signing and publishing step, and who
| Step | What | Who | Today |
|---|---|---|---|
| Version stamp, Go | `release/release.json` `version` equals the tag; `-X main.bundleVersion=<ver>` from it | agent (PR to main) | still 0.1.10 seq 11 rc (V) |
| Order key | `seq` must rise by one per release (rc or stable) | agent | next is 12 (V from self-update-didle "Order within one version") |
| Channel | `rc` plus `prerelease:true`, or `stable` | OWNER decides | see section 3 |
| Ruleset | tag `didle-v*` creatable only by an admin | OWNER | V active |
| Repo variables | `DIDLE_RELEASE_ENABLED=true`, `DIDLE_MAC_ENABLED=true`, `DIDLE_MAC_SIGN=true`, `DIDLE_UI_LINUX=true`, `DIDLE_UI_MAC=true`, `DIDLE_UI_PACK=false` (V) | OWNER (set `DIDLE_UI_PACK=true` for a window in the tars) | pack is false |
| Runner | `labmac-1` online | OWNER / lab | offline |
| Signing key | `D2SIGN_PRIVATE_KEY`, only the `sign` step sees it | OWNER holds it; workflow uses it | present (V: secret names listed) |
| Reviewer on `app-release` | none today | OWNER (recommended) | missing |
| Mac signing and notarization | secrets `MACSIGN_CERT_*`, `APPSTORE_API_*` in `app-release`; job `mac-sign` | workflow, OWNER owns the credentials | secrets present (V names only); a real notarized run happened for 0.1.10 (a dmg is in its assets, V) but nobody launched it from a download (S: 0.1.10 notes) |
| Tag | `git tag didle-v0.1.11 <sha>; git push origin didle-v0.1.11` starts the real run | OWNER (admin only) | not created |
| Dry run | Actions, didle-release, Run workflow | OWNER dispatches | not run |
| Draft | `draft` job makes a DRAFT release, never publishes | workflow | |
| Publish | read asset list, paste notes, un-draft | OWNER, the button | |
| Config pins | `release/gates.json` `config_hash`, `soaked_version`, G1 evidence file | agent | G1 file is the 0.1.10 waiver |

### e) The pubspec question (lane-ui): the app version is NOT stamped from the tag
Definite answer: `ui/pubspec.yaml` `version: 0.1.8+1` is stale and should be bumped (to `0.1.11+1`) in a ui-lane card before the cut. Evidence (V, read in this tree):
- `tools/macsign.sh --stamp-ui` writes `BUILD` with `version=`; when no `--version` is given it takes it from `ui/pubspec.yaml` (lines 61 to 65). The release workflow calls it as `bash tools/macsign.sh --stamp-ui --commit "$(git rev-parse HEAD)" "$app"` with NO `--version` (workflow line 226), and `ui/tools/mac.sh app|dmg` also reads `ver` from pubspec (line 44). The tag, `release/release.json` and any build define are not passed to the UI build (grep of workflows, `tools/release/*`, `ui/tools/*` found none).
- The app reads that BUILD file for its About line: `AboutInfo.line` gives `d.idle window <version> (<commit>)` (`ui/lib/data/connection.dart`). So the 0.1.10 Mac window says `0.1.8` (S: derived from the code; U: I did not open a 0.1.10 download). The Linux window has no BUILD stamp step (nothing in the workflow writes one), so it shows "development build" (U).
- `docs/ui-rc.md` row 9 already says the owner of this bump is unknown (U) and step 7 says "bump per release"; nobody did for 0.1.9 or 0.1.10.
- The Go launcher (`didle --version`) is stamped from the tag/`release.json` and is correct; only the window differs. Updates are not affected: the updater compares `release.json` versions, not the window's.
- The bump itself is card uipubver (TASK-75969, branch agent/uipubver, pubspec to `0.1.11+1`); check that it has merged before the release commit.
- Ask lane-ui to also give `tools/macsign.sh --stamp-ui` the release version in the workflow (a one-line `--version "$VERSION"`; workflow files are the owner's), so pubspec can never lag again. Not done here.

## 2. What the cut needs, in one line each
- A green tip of main with the release commit (release.json 0.1.11 seq 12, notes, gates, pubspec) merged first; the tag goes on that merged commit, never on a branch.
- An owner decision on channel and on G1 (section 3).
- Runner `labmac-1` online and `DIDLE_UI_PACK=true`, or an explicit decision to ship without the window.
- One lab-Mac UI gate run before the cut: `UI_GATES_MAC=1 tools/ci/ui-gates.sh` plus `ui/tools/gates.sh` (lane-ui runs it; V command text from the brief and `tools/ci/ui-gates.sh` line 88). Not run by this card.

## 3. The earned Andariel gate (G1), what it needs and where the evidence is
- Gate text: 8 of 10 earned Andariel kills for EACH of the seven classes with a SoloLeveling default build (section 0b; `release/gates.json` states the same 8 of 10 per class on the shipping engine). "Earned" = zero gameplay writes after the start, the run labeled Earned by the runner (AGENTS.md EARNED EVIDENCE; `docs/process/run-labels.md`). Cheated or setup-written heroes never count.
- The gate check is per class (section 0b rule 4): `release/gates.json` G1 lists the seven classes, each with its evidence file(s) and, for a carried-forward result, its impact note. Until the patch `docs/process/g1-stale-gates.patch` is applied, G1 still points at `docs/probes/waiver-G1-0.1.10-2026-12-15.md`, covers 0.1.10 only (its own text: "The waiver covers 0.1.10 only") and prints MET by waiver; the patch removes that. After the patch, `tools/didle-gate-check.sh didle-v0.1.11` prints Paladin STALE and the other six classes MISSING (V, run against the patched copy of the tree, card g1stale): channel rc warns and passes, channel stable exits 1.
- Evidence on main since the tag: single earned kills are documented (Paladin seed 6140, `docs/probes/earned-andariel-f6140-2026-12-18.md`; Sorceress seed 3007, `docs/probes/earned-andariel-sorc3007-2026-12-18.md`; earlier Paladin 6102 in `earned-andariel-treatment-2026-12-16.md`). I found NO document on main that shows 8 of 10 earned kills for every class on the shipping engine (U: more runs may sit in the lab cache; the run dirs live in the andyrecert cache on the worker host, runbook `docs/probes/andyrecert-runbook.md`). One kill is not a rate. A Paladin batch of 10 of 10 on ten fresh seeds on a pre-release build is reported by lane-bot (`docs/probes/g1-paladin-current-tip-2026-12.md`, on main; S: not read in this pass).
- To meet it: an earned batch of 10 fresh seeds per class on the evidence pin (section 0b rule 2; the lab lane's andyrecert run), summarised in a new `docs/probes/` file per class ending `GATE G1: MET` (or `GATE G1: WAIVED` with the owner's words), and, for an older carried-forward class, an impact note whose verdict is `stays valid`. Then point that class's `files` entry in `release/gates.json` G1 at the file. A STALE class is re-run by its low-priority backlog card; a class left STALE or MISSING is not met by 0.1.11.
- A waiver is the owner's decision: it needs the owner's own words recorded in a `waiver-G1-0.1.11-<date>.md` (form of the 0.1.10 one) and the notes must say plainly that the gate is not met. Do not write a waiver on the owner's behalf.
- The other gates for an rc only warn: G2 Linux 8 h soak, G3 Mac 8 h soak, G4 Windows 30 min smoke, G5 update drill (0.1.10 to 0.1.11, only possible after publish, so it stays open for the first publish). All four were MISSING for 0.1.10 and it shipped as an rc; a stable release needs them MET or waived.
- Recommendation (S, not a decision): 0.1.11 as another rc (seq 12, `prerelease:true`), because G2 to G5 are open and G1 has no earned rate. Stable is a different cut (docs/process/didle-promote-rc-to-stable.md).

## 4. The ordered checklist

Legend: A = an agent (branch, no publishing), O = the owner, W = the workflow (runs by itself once started).

**Phase 1: decisions (O)**
1. Channel: rc (recommended) or stable. G1: run the earned batch, or waive in writing (section 3). Window in the tars: yes (needs steps 6 and 7) or no.
2. Name the cut commit policy: tag the merged release commit on main, nothing from a side branch.

**Phase 2: preparation, all on main through the merge queue (A, lane cards; docs and data only for the release itself)**
3. A (ui lane): `ui/pubspec.yaml` to `0.1.11+1` (section 1e). Then lane-ui runs the lab-Mac gate: `UI_GATES_MAC=1 tools/ci/ui-gates.sh` and `ui/tools/gates.sh`; the result goes in the card.
4. A (release card): `release/release.json` to `"version": "0.1.11", "seq": 12, "channel": "rc"` (or stable), `"prerelease": true` for rc, the `notes` paragraph rewritten (the 0.1.10 one says the Mac app was never launched from a notarized download; keep what is still true); `docs/releases/0.1.11.md` finalised from the draft (status line to "release candidate, built from tag ..." as 0.1.10 did); `release/gates.json` `soaked_version` and the G1 entry per section 3; `release/gates.json` titles that say "0.1.9" updated; re-pin `config_hash` if the shipped config changed (`go run ./cmd/effcfg --app --check`).
5. A: checks from inside that worktree: `tools/didle-release-meta.sh didle-v0.1.11 --dry-run`, `tools/didle-gate-check.sh didle-v0.1.11` (read the MISSING list into the notes), `bash tools/didle-release-files_test.sh`, `bash tools/didle-release-meta_test.sh`, `tools/preflight-local.sh`; whole-repo `go vet`/`go test` through the worker host. Merge to main through the queue. Wait for `ci` green on that exact commit (`gh run list --branch main --workflow ci --limit 3`). Note its 40-hex commit as `$REL`.

**Phase 3: settings (O)**
6. Start the runner `labmac-1` on the lab Mac mini (only if the window ships); check `gh api repos/<repo>/actions/runners` shows `online`.
7. Settings, Secrets and variables, Variables: `DIDLE_UI_PACK` to `true` (only if the window ships). The other variables stay as listed in section 1d.
8. Recommended: add yourself as Required reviewer on the environment `app-release` so `sign` waits for you (section 0, item 1).

**Phase 4: dry run (O dispatches, never an agent)**
9. Actions, `didle-release`, Run workflow, branch main, inputs: `tag` = `didle-v0.1.11`, `dry_run` = true, `ref` = `$REL` (a dry run builds that commit with the tag only as the version label; the workflow checks it against `release/release.json` on that ref), `mac` = true is already implied by `DIDLE_MAC_ENABLED`. Build, verify and the throwaway-key round trip run; no real signing, no release. About 6 to 17 minutes (V: earlier runs 5m49s dry, 17m18s real, run list).
10. Read the run summary and the `didle-assets` artifact: file set (6 files; 7 with the Mac tar; 8 with the dmg is only in a real run because `mac-sign` is skipped on dry runs), the UI folders in the tars when the pack is on, no red job. A dry run that fails is a finding for the agent; fix on main and repeat step 9 with the new `$REL`.

**Phase 5: OWNER GO 1 (before anything is tagged)**
11. O: say go. Everything above is reversible; the next step is not (a pushed `didle-v*` tag cannot be updated or deleted by a rule; only an admin bypass can, and a re-cut then needs a new version, as for 0.1.0 and 0.1.1).

**Phase 6: tag and real run (O)**
12. O: `git fetch origin && git tag didle-v0.1.11 $REL && git push origin didle-v0.1.11` (the push starts `didle-release`). Check `git rev-parse didle-v0.1.11` equals `$REL`.
13. W: build, then `sign` (waits for the reviewer if step 8 was done; O reads the summary: the SHA256SUMS and `MANIFEST.json` version 0.1.11 seq 12), then `draft`. The `sign` job refuses if the tag no longer points at the built commit (V). `mac-sign` notarizes the dmg first (needs the Developer ID secrets; a failure here blocks the whole run because `build` needs it not to fail, V workflow line 419).

**Phase 7: check the draft (A may read, O decides)**
14. `gh release view didle-v0.1.11 --json isDraft,assets`: exactly the files of section 1c count (8: Linux tar.gz, Windows zip, Mac tar.gz, `d.idle-0.1.11.dmg`, `SOURCE.txt`, `MANIFEST.json`, `MANIFEST.json.sig`, `SHA256SUMS`); `sha256sum -c SHA256SUMS`; `go run ./release/didlesign verify -pub internal/didleupdate/pubkeys/container-current.pub -in MANIFEST.json`; unpack the Linux tar and run `./didle --version` (must print 0.1.11). Mac: open the dmg on the Neo and note the Gatekeeper result (open question since 0.1.10, U).
15. Notes: paste `docs/releases/0.1.11.md` as the body; fix its status line; remove anything not true after steps 9 to 14.

**Phase 8: OWNER GO 2 (publish)**
16. O: tick "pre-release" when the channel is rc (and check isPrerelease on the published release, the pubcheck publish-time check) (0.1.10 was published with the pre-release flag OFF on 2026-12-27, V `gh release view`; a later reading in the decisions.md rcdrop line says it is a prerelease: re-check with `gh release view` before relying, UNVERIFIED which is true now; the manifest still says rc and stable installs refuse it either way, S self-update-didle "Tag", but the flag is the visible signal), then press Publish. Nothing publishes itself.

**Phase 9: after publish (O and agents)**
17. O: on a real rc install of 0.1.10 run `didle --update --check` and the update (Settings, Updates, Check now); this is G5 (command block: cut-0.1.7-owner-checklist section 1, adapted to the 0.1.10 install). Write the result into `docs/probes/` as the gate evidence.
18. A: record the cut (card result), set `DIDLE_UI_PACK` back as the owner prefers, open the follow-up cards (workflow `--version` for the UI stamp; the Linux BUILD stamp).

## 5. Not checked (U)
- Whether `labmac-1` can be started remotely, and whether the Mac mini's Developer ID flow still works (the secrets exist; the last real run was 0.1.10).
- The size and time of a real run with the window in (0.1.10 run: 17m18s, V).
- Whether the update 0.1.10 to 0.1.11 works on a real machine (never run for any version since 0.1.6).
- Branch protection details beyond the API reply above.
- The aggregated count of earned Andariel kills in the lab cache (section 3).

## 6. Post-publish (open; nothing below has been run)
1. Publish check: run `tools/didle-publish-check.sh didle-v0.1.11` once it is on main (the script lands with card pubcheck). Paste its output into the card.
2. Update drill G5, on a real rc install of 0.1.10 (the owner's machine): run `didle --update --check`, then do the update itself (Settings, Updates, Check now, or `didle --update`). Write the result into `docs/probes/` as the G5 evidence (command block: cut-0.1.7-owner-checklist section 1, adapted to the 0.1.10 install).
3. dmg Gatekeeper test on the Neo (the owner's laptop, by hand): download `d.idle-0.1.11.dmg` from the release, open it, drag the app out and launch it; Gatekeeper must accept it without a "cannot be verified" warning. The notarization job passed, but nobody has launched the dmg from a download (U).
