# Stand-alone d.idle: release process, update path, Windows packaging (2026-12-01)

> status: proposal (card standaloneupd). Nothing here is built or decided. Builds on [standalone-bundle.md](../standalone-bundle.md), [standalone-windows.md](../standalone-windows.md), [the licence checklist](standalone-licence-checklist-2026-11-30.md), [the fork publish audit](fork-publish-audit-2026-11-30.md) and [self-update-release.md](../self-update-release.md). Tags: V = read in this repo (file named), U = unverified or from memory. Classic 1.14d only. The fork checkout was not readable from this worktree: what is said about the fork's workflows comes from the publish audit, which read them (V of the audit, U here).

## 0. What exists today

- V `didlepack` assembles one folder or zip per OS from prebuilt binaries and writes `SOURCE.txt` (GPL source offer, tags optional) and `VERSION` (three lines: bundle, d2d commit, bot commit; no tags) (`cmd/didlepack/pack.go`). Zips are deterministic. It builds nothing; `--version` takes letters, digits, dot, dash, underscore.
- V `didle` has no `--version` flag (no match in `cmd/didlebundle`). `d2bot` has `--version`, stamped by `-ldflags "-X main.version=<tag>"`, else `dev` plus VCS info (`cmd/d2bot/main.go`).
- V A second, older release design exists: signed `MANIFEST.json` (Ed25519), per-part tarballs, revocation, boot shim with rollback (`docs/self-update-release.md`, `cmd/didleboot`, `internal/selfupdate`), Linux amd64 only, workflow `app-release.yml` inert, tags `app-v*`, never run on GitHub. It targets the container image, not the portable folder.
- V Versioned data: `internal/store` writes `{"version": N, "data": ...}`; a file NEWER than the code is refused and never overwritten (`ErrFutureVersion`); an older file is migrated through a registered chain or refused (`ErrNoMigration`) (`internal/store/file.go`). `data/didle.json` has no version field (no match in `settings.go`).
- V Hero saves: Windows `Documents\My Games\d2d\save`, outside the bundle; Linux inside `data/` because the launcher sets `XDG_CONFIG_HOME` there (`standalone-windows.md` section 8). A wrong-version `Patch_D2.mpq` is covered by `data/patch/LODPatch_114d.exe` (pinned SHA-256).
- V No network call exists in the launcher except the explicit patch download. User decision D4 (bundle docs): nothing automatic, opt-in only. The research doc `standalone-app-2026-11-30.md` numbers its own D4 as "engine window", so cite the decision by its text.

## 1. Release process

A release is: one annotated tag in the public fork (`shatteredeagle/d2d-didle`: d2d source and build recipe) and one in the bot repo, same name; one GitHub Release holding `didle-<ver>-linux-x86_64` and `didle-<ver>-windows-x86_64.zip` (Linux as tar.gz or zip), `SHA256SUMS`, `SOURCE.txt` and release notes. Licence notices are inside each archive (`licenses/`; the launcher refuses a folder without them, V `standalone-bundle.md`). GPL order (checklist sections 3 and 9): the fork's source branch and tag are public BEFORE any binary link exists; Release and tags stay up as long as the binary is offered, plus three years (the wording in `SourceText`; lawyer questions open, U).

| Rank | Option | For | Against |
|---|---|---|---|
| 1 | B. Bot-repo CI assembles, a human publishes: a workflow downloads the fork's per-OS d2d artifacts for the tag, checks them against a pinned commit, builds the three Go programs with `-trimpath -ldflags "-X main.version=<ver>"`, runs `didlepack --zip`, writes `SHA256SUMS`, creates a DRAFT Release; the coordinator reads the asset list and presses Publish | repeatable, auditable; reuses the build/publish split of `app-release.yml`; no secrets while unsigned | a workflow to write and drill (the existing one is inert and shaped for the container); needs the fork's three-OS release job first (audit 5.2: a new `fork-release.yml`, not written, U) |
| 2 | A. Coordinator's machine: fork CI builds d2d per OS on the tag; the coordinator runs `didlepack` for both OSes on the downloaded artifacts and uploads by hand | works the day the fork CI is green; no new workflow; fine for rc1 | manual steps; one machine is the build (Go version, local state); reproducibility rests on discipline |
| 3 | C. Everything in the fork's repo (it checks out the bot repo) | one Release next to the source | the fork would carry bot build logic and a cross-repo token; against the "upstream merges stay conflict-free" rule (audit 5.2) |

Recommendation: A for `0.1.0-rc1` (one drill of the whole path), then B from `0.1.0`; keep every Release a draft until a person has read the asset list. Do not reuse `app-v*`: use `didle-v<semver>` (rc: `didle-v0.1.0-rc1`) in both repos so the portable line and the container line never share a tag namespace.

Version stamping (none done): (1) `didle --version` prints the embedded `VERSION` text; (2) `VersionText` gains the two tags (commits only today); (3) `didle`, `d2bot`, `d2dview` are built with the same `-X main.version`; (4) the dashboard footer and the first line of each log print it; (5) d2d reports its own tag in `--help` or a version flag (U, fork not read). Scheme: semver, `0.x` during the beta, one number for the whole bundle, the two components pinned by commit inside it.

Release checklist = licence checklist section 9, plus `didle --check` and `--dry-run` from the unpacked archive on both OSes, the Windows drill rows 1 to 12 (`standalone-windows.md` section 5), and the zip SHA-256 equal on a re-run (V `TestWriteZip` shows determinism on one machine; across machines U).

## 2. Update path

Facts that shape it (V): the bundle folder holds no user state except `data/`; on Windows the hero is outside it; a running `.exe` cannot be overwritten on Windows (`standalone-windows.md` section 6); older code refuses newer store files, so a downgrade is safe only if `data/` was copied before the update.

| Rank | Option | For | Against |
|---|---|---|---|
| 1 | Manual: download, stop `didle` (Ctrl+C, wait for the save), unzip into a NEW folder, then move `data/` in or start with `--data <old data>` (or `DIDLE_DATA`); keep the old folder until the new one has played a session | no code, no network, fits D4; a new folder avoids stale files (a renamed DLL) | the user does the steps; needs a clear README block |
| 2 | Opt-in check-only notice: `didle --check-update` (explicit) and a setting `update_check`, default OFF, last wizard question defaulting to No. One HTTPS GET of the public Release list, compare semver, print "0.2.0 is available" with the link. Never downloads or installs | small (one function, a test with a fake server); gives a reason to update; honours D4 | first real network behaviour in the launcher: no identifier sent, silent on failure, the README names the one URL (U: nothing written yet) |
| 3 | One-click self-update: reuse the signed manifest, verify Ed25519, replace on restart (Windows: stage, then swap at next start) | best UX | key ceremony (`self-update-release.md` steps), per-OS asset names, Windows replace logic, a drill on a real PC, and a launcher that downloads and runs binaries; the design targets the container; defer until the portable line has shipped twice |

Recommendation: 1 now; add 2 in the first rc if the user accepts the D4 reading below; 3 later.

Preserve on update (V unless marked): `data/didle.json` (game folder, hero, class, goals, access), `data/watch.token`, `data/patch/LODPatch_114d.exe`, bot stores and logs under `data/`, the hero `.d2s` and `d2d.cfg` in the Windows Documents folder (Linux: `data/`). The user's Diablo II folder is read in place and never touched. What an update replaces: `didle`, `bin/`, `d2d/`, `licenses/`, `SOURCE.txt`, `VERSION`.

Compatibility: bot stores are versioned and migrate forward; a newer file stops an older bot (safe and loud). `didle.json` is not versioned: add a `schema` field before the first public release (small, U). The hero `.d2s` is d2d's format; whether a newer fork build ever changes it is U, so each release note says "hero save format unchanged" or what to back up. The self-update design keeps a `compat.d2d_ctl` gate for bot-to-engine; the bundle ships both together, so a mismatch needs a user mixing folders (U).

Rollback: keep the previous folder and restore the `data/` copy taken before the update. Proposed, not written: `didle --backup` copying `data/` and, on Windows, the d2d save folder into a dated zip (U). Dependency worth asking from the fork: honour a user-dir variable on Windows too (`standalone-windows.md` section 8, S), so the hero lives in `data/` and update, backup and rollback become "copy one folder".

## 3. Windows: zip, Inno Setup or MSIX

| Rank | Option | Notes |
|---|---|---|
| 1 | Zip only (today's `didlepack --zip`) | portable, no admin, nothing to uninstall, data where the user puts it; fits the unsigned beta (D7). Costs: a SmartScreen warning on the downloaded zip and its files (README "More info, Run anyway"), and the long-path limit (fails around 245 characters, V drill 2, `standalone-windows.md` section 8) as a README line |
| 2 | Inno Setup per-user installer, later | start-menu shortcut, uninstall entry, install under `%LOCALAPPDATA%` (short path), `data/` kept out of the uninstall. Free tool; an unsigned installer still gets the SmartScreen warning (U). Worth it once non-friends install it |
| 3 | MSIX | needs a trusted signature to install (U) and its file-system virtualisation may interfere with reading the game folder and the Documents save folder (U); worst fit |

Recommendation: zip for the beta and the first public release; revisit Inno when signing exists or users complain.

Signing and SmartScreen, all U (nothing verified, no Windows machine asked): an unsigned download gets a SmartScreen warning that eases with reputation, which a new file lacks; a code-signing certificate costs money and an identity check, and whether an ordinary certificate removes the warning at once should not be assumed; Microsoft offers a hosted signing service worth looking up. Antivirus false positives are expected for a launcher that drives another process (V `standalone-windows.md` section 4 says so). Plan: publish SHA-256 of every asset, submit each release to the main vendors' false-positive forms (U), decide on signing before a wide announcement, not before the beta.

## 4. Decisions needed from the user

1. Publish go: may the fork's source branch and tag go public (new branch, no force-push) before any binary? Recommended: yes, as in the fork audit. Nothing is pushed until you say so.
2. Release home: one GitHub Release per version on the public bot repo, tags `didle-v<semver>` in both repos? Recommended: yes.
3. First release builder: coordinator's machine for rc1 and a bot-repo CI draft job from 0.1.0 (human publishes)? Options: coordinator only / CI only / both in that order. Recommended: both in that order.
4. Update path: manual (new folder, keep `data/`) plus an opt-in "new version available" check, default off, no download? Options: manual only / manual plus notice / self-update. Recommended: manual plus notice.
5. Is `didle --check-update` plus an off-by-default setting (one request to the public Release list, only on request) a valid reading of D4 "opt-in only"? Recommended: yes.
6. Windows packaging: zip only for now? Options: zip / zip plus Inno later / MSIX. Recommended: zip.
7. Signing before the first public release? Options: no, friends beta only / look into signing first. Recommended: no for the beta, revisit before a wide announcement.
8. May we ask the fork for a Windows user-dir variable so the hero lives in `data/`? Recommended: yes.
