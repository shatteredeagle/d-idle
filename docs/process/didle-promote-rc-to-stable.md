# Promoting d.idle from preview (rc) to stable (checklist, 2026-12-10)

> status: mechanics reference. Note 2027-01-02: there is no tester channel, only the owner tests; the night window is superseded 2027-01-01; the rc channel is dropped (one stable channel). 0.1.7 stable was cut; the current cut list is cut-0.1.11-checklist.md. Historical plan, docs only, nothing run. Tags: V = read in the named file or script this session, S = derived from V lines, U = not shown. Target: classic 1.14d (no D2R facts). Owner decisions this rests on: `docs/self-update-didle.md` "Stable and rc" (D1, reversed for 0.1.6 on 2026-12-09), `docs/design/update-path-2026-12-08.md`.

> Q23 (owner 2027-01-02): DROP the rc channel; there is one stable channel. Release pages should say rc is being dropped; the plan card is with lane-ops, workflow changes are owner patch files. Until that lands, the rc text below describes today's release flow (decisions.md late-recorded 2026-12-27 line: option B, label "preview", wire value rc).
> Window text superseded 2027-01-01 (owner): the worker host is open all day (docs/decisions.md section 2027-01-01).

## 0. The key fact: 0.1.6 cannot be flipped, cut 0.1.7

- V (`docs/self-update-didle.md` line 74, "Tag"): the signed `MANIFEST.json` carries `channel: rc`, and `Admit` refuses an rc manifest for a stable install "even if the flag was wrong". Un-ticking "pre-release" on the 0.1.6 GitHub release therefore does not make it stable; stable installs would see the release and reject it.
- V (`docs/self-update-didle.md` line 53): release tags are ruleset-protected (no update, no delete), so the tag cannot move either.
- V (same doc, line 76): order is `(version, seq)`; `seq` must rise by one per release, rc and stable alike. Today `release/release.json` is version 0.1.6, seq 7, channel rc, `min_updatable_from` 0.1.0.
- So "promote" means: ship the same engine and bot as a NEW version, `0.1.7`, seq 8, channel `stable`, after the gates below. rc to stable of an unchanged build is not possible without a new manifest. (S: if the owner insists on the 0.1.6 number, only a new signed manifest on a new tag could do it, and tags are frozen; not recommended.)
- If the stable build needs no code change, the 0.1.7 commit differs from 0.1.6 only in `release/release.json` and release notes. The soak evidence then binds by bot commit: record in the notes that the diff since the soaked commit is release.json plus docs (`git diff --stat <soaked>..<tag>`).

## 1. Gate evidence needed (the ladder)

Evidence naming (release/gates.json, narrowed 2026-12-10 so older or stand-in files cannot satisfy a gate): G2 is MET only when BOTH `docs/probes/linux-soak-{soaked}-rc-bound-*.md` (the shipped-config soak of the rc bundle) and `docs/probes/linux-soak-{soaked}-standin-*.md` (the stand-in 8 h soak write-up) exist and carry `GATE G2: MET`; G5 matches only `docs/probes/update-drill-real-*.md` (a drill on a real client against a real release). The pre-rc soak `linux-soak-0.1.6-2026-12-09.md` and the stand-in drill `update-drill-standin-2026-12-10.md` stay as supporting docs and are not matched.

Sources of the rule: `docs/contracts/soak-gates.md` (line 149: Gate 0 drills, Gate 1 2 h soak, Gate 2 8 h soak; cheated gold or levels never count), `docs/process/run-labels.md`, owner rule on the Linux soak (shipped config parks cleanly, the stand-in judges progression), and `docs/releases/0.1.6.md` "About this release" (the rc reasons: Windows never run, Baal unlock unverified, no long soak of the exact final bundle on all three systems).

| # | gate item | state today | evidence |
|---|---|---|---|
| G1 | Andariel kill, 8 of 10 seeds per class on the shipping engine | PARTIAL: Paladin 7 of 10 at clvl 18 T18 (does NOT meet 8 of 10; clvl 20 proposed); Sorceress, Amazon, Barbarian cells exist but none documented at 8 of 10 on the current engine; not rerun for 0.1.6 | `docs/probes/paladin-gate-confirm-2026-12-05.md` (V line 6), `barbarian-andariel-2026-12-05.md` (0 to 2 of 8 from town), `amazon-andariel-2026-12-06.md`, `andariel-heldout-sorceress-2026-12-03.md`. Needs one fresh per-class run on the shipping engine commit (U for a final table) |
| G2 | 8 h soak, Linux, shipped config | PARTIAL: 0.1.6-soak 8 h 04 min PASS on stability (no crash, 0 deaths, RSS 915 MB max, clvl 13) | `docs/probes/linux-soak-0.1.6-2026-12-09.md` (V). Final draft bundle (sha 997cf512, commit 1767faa24): `~/.cache/linuxsoak4/` run-C (shipped config, 8 h, verdict line: no-stall FAIL, clean-stop FAIL, others PASS; deaths 0, RSS 826 MB) and run-D (stand-in, stopped after 4 h at 03:54: tripwire h4 FAIL clvl 9 < 10, clean-stop FAIL). Owner rule: the shipped config only has to park cleanly, the stand-in judges progression, so run-C no-stall FAIL is read as "parked" only if its logs show a clean park (U: not yet written up in docs; the write-up is a step below). Clean-stop FAIL is the known script artifact (`linux-soak-0.1.6` row 5), settle it with the 30 s `ps` poll |
| G3 | 8 h soak, Mac, final bundle | PARTIAL: 8 h soak of signed 0.1.5, not 0.1.6. Plateau at clvl 10, 49 life | `docs/probes/mac-soak-0.1.5-final-2026-12-08.md` (V). A 0.1.6 Mac bundle soak is MISSING (`tools/macsoak.sh`, the M4) |
| G4 | Windows smoke run (30 min) of the exact bundle; the 8 h Windows soak is NOT a gate (owner 2026-12-10) | MISSING: the 0.1.6 smoke was not run, PC unreachable. Last Windows evidence is 0.1.4 | `docs/probes/windows-smoke-2026-12-09.md` (V), `bundle-windows-soak-0.1.4-2026-12-03.md`. Evidence file pattern `docs/probes/windows-smoke-{soaked}-*.md` with a `GATE G4: MET` line. Command: `tools/agentrun.sh winsmoke --ttl 5400 -- tools/winsoak.sh smoke` |
| G5 | Update path from the previous release, on a real client | MISSING live: offline tests only (httptest fake GitHub, `ParseLegacy014`). The throwaway-release drill and the real 0.1.4 path were never run | `docs/design/update-path-2026-12-08.md` section 9. Linux and Windows 0.1.5 to 0.1.6 and 0.1.6 (rc channel) to 0.1.7 need `didle --update` run once each (U) |
| G6 | Release files and manifest sanity | MET offline for the flow (tests of `tools/didle-release-meta_test.sh`, `tools/didle-release-files_test.sh`); the 0.1.6 draft assets exist (V `gh release view`, windows-smoke doc) | `tools/didle-release-meta.sh`, `tools/didle-release-files.sh` |
| G7 | Baal-kill unlock detection | MISSING (stated unverified in the 0.1.6 notes) | `docs/releases/0.1.6.md`; decide: verify live, or leave out of the notes' claims |
| G8 | Release notes | PARTIAL: 0.1.6 notes exist; 0.1.7 notes to write; they must keep the "0.1.4 needs one manual reinstall" line (D2) | `docs/releases/0.1.6.md`, `docs/releases/next-draft.md` |

Reading: no gate is fully MET with evidence on the final bytes today except G6. The cheapest path to stable: G1 rerun, finish the write-up of linuxsoak4 (G2), one 0.1.7 Mac soak (G3), one Windows smoke (G4, 30 min; no 8 h Windows soak), and the update drill (G5).

## 2. Who does what

| step | agent | owner (user) |
|---|---|---|
| run Andariel per-class sets, write the table | yes (lab, d2-live, night window) | reads |
| write up linuxsoak4 runs, the `ps` stop poll | yes | |
| Mac soak on the M4, Windows smoke and soak | yes, when the machines answer | wakes or fixes the Windows PC |
| bump `release/release.json`, notes, card | yes (branch, preflight, merge queue) | approves the merge to main |
| create and push the tag `didle-v0.1.7` | no | YES: tag ruleset, only the owner creates tags |
| approve the `sign` job (environment `app-release`) | no | YES, after reading the job summary |
| read the draft asset list, press Publish | no | YES |
| Mac notarization and signing step (`mac-sign`) | no | YES (Apple credentials) |
| post to testers | no | YES |

Agents never push, never tag, never sign, never publish (AGENTS.md; `docs/self-update-didle.md` steps).

## 3. Commands, in order

1. Gates G1 to G5 green, written up, merged to main.
2. Edit `release/release.json` (one commit on a branch, merged through the queue):
   `{"version":"0.1.7","seq":8,"channel":"stable","min_updatable_from":"0.1.0","data_schema":1,"notes":"..."}`. `prerelease` stays unset (stable defaults to false; rc with false is refused). Add `docs/releases/0.1.7.md`.
3. Offline check of the metadata, from the repo root at the commit to be tagged:
   `tools/didle-release-meta.sh didle-v0.1.7 --dry-run`
   Expected: `channel=stable`, `prerelease=false`, `seq=8`, and a `gh release create didle-v0.1.7 <files> --verify-tag --draft --title "d.idle 0.1.7"` line with no `--prerelease`. (V script text; not run.)
4. `tools/didle-release-files.sh` set check is run by the workflow; with the Mac job on, the draft has seven files (eight with `mac-sign`). Pin check first: `release/fork-pins.json` run ids expire after 90 days (V release/README.md); re-pin the fork run if needed, and the mac block's `run_id` must be set or the `mac` job fails.
5. Dry run (builds everything, throwaway key, no release): Actions, `didle-release`, Run workflow, `tag=didle-v0.1.7`, `dry_run` ticked, `mac` ticked if the Mac bundle ships. Needs the repository variable `DIDLE_RELEASE_ENABLED=true` (already set for earlier releases, U for today). A dry run needs an existing tag, so tag first (step 6) or run the dry run against the pushed tag; owner decides the order. Read the summary and the `didle-assets` artifact.
6. OWNER: `git tag didle-v0.1.7 <commit> && git push origin didle-v0.1.7`. The tag push starts the real run (not a dry run). Do this only when the commit holds the release.json of step 2.
7. OWNER: approve `sign` after reading the manifest summary. The `draft` job then creates a DRAFT release (non-prerelease for stable).
8. OWNER: read the asset list (6 files, plus the darwin tarball and the dmg as enabled), check `SHA256SUMS`, then press Publish.
9. Post-publish checks (agent or owner): `gh release view didle-v0.1.7 --json isPrerelease,isDraft` shows both false; a lab 0.1.6 and 0.1.5 install on the STABLE channel runs `didle --update` (G5, drill 2 of the update-path doc); a 0.1.6 rc-channel install also sees it (stable is visible to rc clients, S from `pick`, U live).
10. Re-run after a failed `draft` job without moving the tag: Run workflow from main with `tag=didle-v0.1.7`, `dry_run` false (V `docs/self-update-didle.md` line 53).

## 4. Channel semantics to keep in mind

- V (`docs/self-update-didle.md` lines 74 to 82): a stable install sees only non-prerelease releases whose manifest says stable; an rc install may take both (S, `pick`). The workflow sets `--prerelease` from `release.json` via `didle-release-meta.sh`.
- Shared `MANIFEST.json` (D2): 0.1.4 Linux and Windows cannot parse the darwin entry and need one manual reinstall; the notes must say so (V 0.1.6 notes do).
- Update checks are off by default (D3); testers press Check now.

## 5. Rollback

- Before Publish: delete the draft release (the tag stays, it is protected); fix and cut the next number (0.1.8, seq 9). Never reuse a version.
- After Publish, the update clients are the risk: edit the GitHub release back to "pre-release" (V update-path doc section 9, drill 2: clients then see nothing; for a stable manifest `Admit` still accepts it on rc installs, so this only hides it from the stable feed; S). Installed users keep their bundle; `data/` is outside the swap and the launcher keeps the previous program items for rollback (update-path doc section 7, S).
- A bad stable that already updated users: ship 0.1.8 with a higher seq (no downgrade: `ErrDowngrade` blocks lower seq; V line 76), notes say "install by hand" if the updater itself is broken.
- A revoked signing key or a tampered release: the REVOKED document path in `cmd/d2sign` (U, not read for this doc); owner only.

## 6. Open questions

- Decided by the owner 2026-12-10: the Windows 8 h soak is not a hard gate for stable; the Windows smoke (G4) stays required.
- Does the owner want the shipped-config no-stall FAIL of linuxsoak4 run-C accepted under the parking rule? A written verdict is needed before G2 is MET.
- Andariel 8 of 10: per class, on which classes ship in the stable notes (Sorceress and Paladin only, or all)?
