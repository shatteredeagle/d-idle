# Stand-alone release workflow and the user's setup steps

> status: DRAFT, inert (card upd7ci). Workflow `.github/workflows/didle-release.yml` has never run on GitHub (U). Design: [standalone-selfupdate-2026-12-01.md](design/standalone-selfupdate-2026-12-01.md) sections 4 and 12. The container line is separate ([self-update-release.md](self-update-release.md)). Tags: V = checked offline here, U = needs GitHub.

## What the workflow does

Trigger: push of a tag `didle-vX.Y.Z`, or manual dispatch with `tag` and `dry_run` (default true). Every job needs the repository variable `DIDLE_RELEASE_ENABLED=true`.

1. `build` (no secrets, read-only token): checks `release/release.json` (`version` equals the tag), reads `release/fork-pins.json`, downloads the fork CI artifacts `d2d-Linux` and `d2d-Windows` of the pinned run, refuses unless that run is at the pinned commit, for the pinned tag and green. Builds `didle`, `d2bot`, `d2dview` for both systems (`-trimpath`, `CGO_ENABLED=0`, `-X main.bundleVersion=<ver> -X main.botCommit=<sha>`), assembles both bundles with `cmd/didlepack`, builds the unsigned `MANIFEST.json` with `cmd/didlemanifest`, writes `SHA256SUMS` and `SOURCE.txt`. Then verifies: `sha256sum -c`, `didlemanifest summary` (strict parse), `didle --version` of the Linux bundle, the Windows zip holds `didle.exe`, and a sign/verify round trip with a THROWAWAY key generated in the job (the real key is not used here).
2. `sign` (environment `app-release`, required reviewer; skipped on a dry run): prints the manifest summary and checksums into the job summary, refuses when `internal/didleupdate/pubkeys/` holds no `.pub`, signs with `release/didlesign` from the secret `D2SIGN_PRIVATE_KEY` (only that one step sees it), verifies against the committed `.pub` files.
3. `draft` (skipped on a dry run): uploads exactly six top-level files from `didle-out/` (two bundles, `SOURCE.txt`, `MANIFEST.json`, `MANIFEST.json.sig`, `SHA256SUMS`); `gh release create <tag> --draft` (and `--prerelease` for channel `rc`) when no release exists, `gh release upload --clobber` when a DRAFT exists, a hard failure when the tag's release is already published. It never publishes; a person reads the asset list and presses Publish.

`release/didlesign` exists because `cmd/d2sign sign` only accepts the container's schema-1 manifest and refuses the schema-2 one (V: it answers "neither a valid manifest nor a REVOKED document"). Same key files and signature format; tests in `release/didlesign/main_test.go`. Slice 1 or the coordinator may fold it into `d2sign` later.

## What the launcher does with a staged update

A verified staged update (`ReadReady`) is applied at the next start. While the launcher runs, its dashboard probe notices the staged update, sets `update: ready` in `data/state.json` (so `didle status` shows level `update-ready`) and shows one desktop notification, `update-ready`, on by default (`didle notify`, docs/standalone-bundle.md "Background start, autostart, notifications"). Nothing is downloaded or applied by the probe. A hidden start (`--background`) applies the update the same way as a console start.

## Your steps (in this order; the variable last)

Already done (since 2026-11-08): the environment `app-release` has a required reviewer and the secret `D2SIGN_PRIVATE_KEY`. This line reuses that updater key (user decision 2026-12-01); its public half is committed as `internal/didleupdate/pubkeys/container-current.pub`, a byte copy of `deploy/d2d-container/pubkeys/current.pub` (a test pins this). No keygen, environment or secret step is needed. Tradeoff: schema 1 and schema 2 manifests differ so a signature of one line is not valid for the other, but a leak of the key affects both lines.

1. Tag protection (a ruleset) for `didle-v*`: only you may create, none may update or delete.
2. Put the licence texts in `release/licenses/` (`GPL-3.0.txt` plus one file per shipped library, owner review per the licence checklist). The workflow refuses an empty folder.
3. Set the repository variable `DIDLE_RELEASE_ENABLED` to `true`.
4. Dry run first: Actions, `didle-release`, Run workflow, an existing tag, `dry_run` ticked. Read the summary and the `didle-assets` artifact.
5. A real release: bump `release/release.json` (`version`, `seq` up by one, `channel`), commit, tag `didle-vX.Y.Z`, push the tag, approve the `sign` job after reading its summary, then open the draft release and decide whether to publish.

## Linux runtime requirements (found 2026-12-01 in the didle-v0.1.0 draft; fixed in the 0.1.2 re-cut, see Fork pins)

V (readelf, objdump on the draft tarball, nothing run): `d2d` has RPATH `$ORIGIN/lib` and NEEDED `libSDL3`, `libopenal`, `libz` (shipped in `d2d/lib`), `libstorm.so.9` and `libcurl.so.4` (NOT shipped), plus libstdc++, libm, libgcc_s, libc. Highest versions: GLIBC_2.43 (the C23 `sqrtf`, `atan2f`, `remainderf` symbols; `libSDL3.so.0` also 2.43), GLIBCXX_3.4.34, built by GCC 15.2 on Ubuntu 26.04. So v0.1.0 starts only on glibc 2.43 or newer (Ubuntu 26.04, current Arch/Fedora), not on Ubuntu 24.04 (2.39) or Debian 13 (2.41), and nowhere without libstorm9. `libcurl` is a ubiquitous system library and stays a system dependency. `didle`, `d2bot`, `d2dview` are static Go binaries (no dependency).

What this repo now does:
- The release workflow step "Check the Linux ABI of the bundle" fails the build when any ELF in `d2d/` imports a glibc or libstdc++ version above the pins in `release/fork-pins.json` (`linux_abi`, baseline Debian 13: glibc 2.41, GLIBCXX 3.4.33) or when `d2d` needs a library that is neither in `d2d/lib` nor on `linux_abi.system_libs`. V: the same checks run by hand on the v0.1.0 contents fail with exactly the four findings above.
- The launcher (`didle`, also with `--check`) reads the ELF files with `debug/elf` (nothing is executed), and before starting says which system library is missing, with the package name, or that the system glibc is older than d2d needs. V: unit tests, and against the real 0.1.0 `d2d` on a current Arch box it reports `libstorm.so.9`.

What the fork must change (not done here; the fork is private and was not touched), then re-run the fork CI on a new tag and update `release/fork-pins.json` (`tag`, `commit`, `run_id`, and `libs` if the library list changes):
1. Build the Linux package in a `debian:13` container as its AppImage job already does (glibc 2.41, GCC 14), not on `ubuntu-26.04`. SDL3 and OpenAL are then Debian 13's, which is the baseline the gate pins.
2. Link StormLib statically: configure with `-DD2D_BUNDLED_STORMLIB=ON` (the Flatpak default; `components/mpq/CMakeLists.txt` builds tag v9.30, MIT, `release/licenses/StormLib-MIT.txt` already ships). Then no `libstorm.so.9` is needed and no unpinned system `.so` has to match an ABI. Fallback if the user prefers a shared one: copy Debian 13's `libstorm.so.9` into the package `lib/` and list `lib/libstorm.so.9` in `libs`.

Minimum distribution once both are done: glibc 2.41 (Debian 13, Ubuntu 25.04 and newer, Fedora 41 and newer), libcurl4 and the X11 or Wayland and audio libraries SDL3 uses. U: a Ubuntu 24.04 floor (glibc 2.39) would need SDL3 and the C++ code built there; the `isoc23` scanf symbols already force glibc 2.38.

## Fork pins

`release/fork-pins.json` names the fork tag `didle-line-20261203` (tag object `d57fe9c645bcb96647ecf9e0ba2c33ab3149411e`), commit `cbd04ef7bb9bc14400d8d9b84071ace69a046f6b` (branch `didle/line-ci-nosndio`), and the fork CI run 46873038160 whose artifacts are used (re-cut for 0.1.3: SDL3 built without sndio; earlier pins: `didle-line-20261202` at `708d1213` for 0.1.2, whose libSDL3 needed libsndio, and `didle-line-20261201`, which produced the broken 0.1.0 Linux bundle). V (2026-12-01, `gh api`): the tag object points at that commit, the run is green and for it, artifacts `d2d-Linux` and `d2d-Windows` exist and each holds one archive with one folder. V (downloaded into an empty directory, nothing run): the Linux `d2d` has RPATH `$ORIGIN/lib`, NEEDED only `libSDL3`, `libopenal`, `libz`, `libbz2` (all in `lib/`) plus libstdc++, libm, libgcc_s, libc; highest GLIBC_2.38, so the ABI step's script passes by hand against the pins (no `libstorm`, no `libcurl` need left; `libcurl` stays on the allow-list, harmless); all four Linux and all 13 Windows `libs` entries exist in the artifacts. Fork artifacts expire after 90 days: re-run the fork CI on the tag and update `run_id`. To move to a new fork line, change tag, commit and run id together in one commit.

Lesson (run 46749960094, V): the output directory must not be called `assets/`: the repo tracks `assets/branding/`, the `sign` job's checkout put it next to the downloaded artifact, and `gh release create assets/*` then failed on a directory. The jobs now use `didle-out/`, and the draft job names its six files.

The first candidate `didle-v0.1.0` has a broken Linux bundle and its tag is ruleset-protected, so the re-cut is `0.1.2` (seq 3, channel rc, `min_updatable_from` 0.1.0, admitted by `Manifest.Admit`: newer, installed 0.1.0 is not below the floor). Re-run after a failed draft job without moving the tag: Actions, `didle-release`, Run workflow from `main` with `tag=didle-v0.1.2` and `dry_run=false`. It rebuilds, asks for the `sign` approval again, and refills the existing draft. U until run. 0.1.2 is published but has two bugs (VERSION first line, libsndio), so the next candidate is `0.1.3` (seq 4, rc, `min_updatable_from` 0.1.0; tag `didle-v0.1.3`). Versions 0.1.1 and 0.1.0 are skipped: the 0.1.0 bundle was broken, and the 0.1.1 build was refused by the pin check because its pinned fork run was a branch run, not the tag-push run; the pinned fork run must be the tag-push run (its `head_branch` equals the pinned tag).

## Not checked without GitHub (U)

- The workflow has been linted only as YAML and with `bash -n` on every run block (no actionlint offline); expression syntax, the `if:` conditions and the permissions are untested.
- Whether the default `GITHUB_TOKEN` may download another repository's artifacts with `gh run download` (public repo, `actions: read`).
- The Linux library list in `fork-pins.json` (from the artifact's `lib/` listing, not `ldd`), the pinned Windows list follows the drill.
- `didlepack` and `didlemanifest` on the real fork archives, archive sizes against `MaxAssetSize`, the Windows runner check of `didle --check`.
- Environment approval flow, tag ruleset behaviour, draft creation, `--verify-tag`.


## VERSION file and the Linux library gate (card vfix, after the 0.1.2 drill)

V (drill `docs/probes/bundle-drill-0.1.2.md`): the 0.1.2 bundles wrote `bundle 0.1.2` on line 1 of `VERSION` while the design (section 7 step 4) and every reader want the bare version, so `didle --update --check` called the release a development build and `--selftest-update` failed on both systems.

- Contract: `VERSION` line 1 is the bare semver, then `d2d-commit` and `bot-commit` lines. One writer, `didleupdate.VersionFileText` (used by `didlepack`), and one reader, `didleupdate.ParseVersionFile` (used by the launcher's `installed()`, the adapter, the swap's `versionOf` and the staged-file check). The reader also strips a leading `bundle ` so the published 0.1.2 bundles are still recognised (they cannot update themselves: their own launcher has the old reader; install the next release by hand once). Round-trip tests: `cmd/didlepack` `TestVersionFileRoundTrip`, `internal/didleupdate` `TestVersionFile`, `cmd/didlebundle` `TestInstalledToleratesBundlePrefix`.
- A failed update never leaves a broken `VERSION`: the staged `VERSION` is compared with the manifest version before the swap (stage.go) and again in the swap (swap.go); a mismatch aborts before any rename, and a failed self-test rolls the old tree back.

Linux library gate. The workflow step checks the NEEDED list of `d2d` and of every real `.so` in `d2d/lib` against: shipped in `d2d/lib`, or `linux_abi.system_libs`. 0.1.2 (fork artifact of run 46804173999, readelf only): `libSDL3.so.0` NEEDED libsndio.so.7 and the X11/Wayland/audio stack, so d2d died with a loader error (drill `docs/probes/bundle-drill-0.1.2.md`, B2). 0.1.3 (V, 2026-12-02, readelf and objdump only, nothing executed, fork artifact `d2d-Linux` of run 46873038160): `d2d` NEEDS libSDL3, libopenal, libz, libbz2, libcurl, libstdc++, libm, libgcc_s, libc, ld-linux, RPATH as before, highest GLIBC_2.38, GLIBCXX_3.4.32. `libSDL3.so.0` (string `SDL-release-3.4.16-0-gfa2c02bb6`) NEEDS only libm and libc (it loads X11, Wayland and audio backends with dlopen at run time). `libopenal` NEEDS libstdc++, libm, libgcc_s, libc, ld-linux; `libz` and `libbz2` only libc. So `linux_abi.system_libs` is cut to libc, libm, libgcc_s, libstdc++, ld-linux, libcurl; the X11/Wayland/audio entries are gone. The release gate therefore passes by hand on this artifact (V, workflow loop re-run). The launcher (`libcheck.go`) still names packages for libsndio and libdecor; harmless.

Update path (V by reading `Manifest.Admit`, `internal/didleupdate/admit.go`): 0.1.3 (seq 4, rc, `min_updatable_from` 0.1.0) is admitted for an installed 0.1.2 on the rc channel (newer, not below the floor). But a published 0.1.2 install cannot use it by itself: its launcher has the old VERSION reader and reports a development build, so `--update` does not work there; install 0.1.3 by hand once, after that self-update works. The release notes say so.
