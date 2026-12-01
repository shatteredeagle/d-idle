# Stand-alone portable folder, slice 2 (offline parts)

> status: current (card bundle2, TASK-1410, 2026-11-30). Continues [standalone-bundle.md](standalone-bundle.md) (slice 1, `cmd/didlebundle`). Decisions D1 to D10 of the [research doc](research/standalone-app-2026-11-30.md) section 8 apply. Tags: V = verified by a unit test named here, S = secondary (a repo doc, named), U = unverified, needs the game, the fork build or a clean machine. Nothing here ran a game, started d2d or touched the network.

## 1. Bundle assembly: `cmd/didlepack`

```
go run ./cmd/didlepack --out OUT/didle-0.1.0 --version 0.1.0 \
  --didle F --d2bot F --d2dview F --d2d F --lib libSDL3.so.0 --lib libopenal.so.1 ... \
  --licenses DIR_WITH_GPL-3.0.txt \
  --d2d-repo https://... --d2d-commit <40 hex> [--d2d-tag T] \
  --bot-repo https://... --bot-commit <40 hex> [--bot-tag T] --tar OUT/didle-0.1.0.tar.gz
```

It copies what somebody already built (no build step, no d2d source or patch is read or copied) into the slice 1 layout and adds:

- `d2d/lib/` for the shared libraries d2d links (the launcher puts it first on `LD_LIBRARY_PATH` for the bot and so for d2d, see section 4),
- `SOURCE.txt`: the GPLv3 section 6 network source offer from the licence checklist ([research/standalone-licence-checklist-2026-11-30.md](research/standalone-licence-checklist-2026-11-30.md) section 3), with the two commit hashes, optional tags and repo URLs,
- `VERSION`: bundle version and both commits (`didle --version` printing is not built yet).

| Behaviour | Proof |
|---|---|
| Layout, modes (programs 0755, the rest 0644 whatever the umask), contents of `SOURCE.txt` | V `TestAssemble` with fake inputs |
| Refuses: commit not 40 lowercase hex, non-https repo, missing input file, no `GPL-3.0.txt` in the licence folder, bad version string, duplicate library name, existing output folder; a failed run leaves no half-built folder | V `TestAssembleRefusals` |
| Tarball is deterministic (sorted names, time 0, uid 0, PAX), everything under `didle-<version>/` | V `TestTarDeterministic`, `TestRunFlags` |
| The real d2d binary, its real library list, real licence texts, the owner's wording of `SOURCE.txt` | U: needs the fork build (fork audit plans tag `didle-line-20261130`) and the owner's review of the offer text |

The libraries to pass are the ones `ldd` shows for the fork's d2d minus the system ones (libc, libstdc++, libgcc_s, libm): by the research doc that leaves SDL3, OpenAL, zlib, bzip2 (S standalone-app section 3, `ldd` on build `d7e6d7769`). Every shipped library needs a file in the licence folder (S licence checklist section 2, U per library).

## 2. First-run wizard (`didle`, files `wizard.go`, `classes.json`)

Runs when the launcher is started on a terminal with no game folder or hero remembered, or with `--setup` (also the way to "change game folder later"). A script or service never gets a prompt: without a terminal the slice 1 sentence ("no game folder: pass --game ...") still applies (V `TestRunNoTerminalNoWizard`).

1. Game folder. A remembered folder that still passes is offered ("Keep it? [Y/n]"). Otherwise the launcher lists existing folders from the usual places (`CandidateDirs`: Windows `Program Files` and `Games`, `/Applications`, Wine and Lutris prefixes, `~/Games`, `~/Diablo II`; S installer defaults, U on each OS), working installs first, one sentence per folder; the user types a number, a folder or a `.zip`. A zip is unpacked into `data/game` (new folder each time, zip slip refused, size capped at 8 GB, links skipped; the zip is only read); the game folder itself is only ever read. The verdict sentence of slice 1 (`ok`, `unconfirmed`, `wrong_version`, `missing` ...) is printed and a refused folder asks again, three tries.
2. Hero name (the Diablo II rule), asked again on a bad one. A hero that already has a save is loaded and nothing more is asked.
3. Class for a new hero, from `classes.json` (a copy of the catalog and default of `cmd/d2dsetup/tables.json`) narrowed to the classes that have a leveling table in `internal/plandata`; no class literal in Go. The d2d class index is what is remembered.
4. The answers go to `data/didle.json` (the file the flags write) and are used from then on.

V: `TestWizardDetectsAndAsks`, `TestWizardAcceptsZip`, `TestExtractZipRefusals`, `TestWizardRemembersAndSkipsSavedHero`, `TestWizardInputEnds`, `TestClasses`, `TestClassesMatchSetup`, `TestCandidateDirs`, `TestRunFirstRunWizard` (wizard through `run`, then a second start with no arguments). It is a terminal wizard; the browser wizard of `cmd/d2dsetup` is the container's and was not reused as a page (D5: no window shell yet). Access (`lan`) is not asked and still refused (D6).

## 3. Opt-in patch download (`patchdl.go`)

Decision D4: user-clicked only, the official 1.14d patch from the vendor's server, never Battle.net, hash checked, kept in the bundle data folder only.

- `DownloadPatch(ctx, client, PatchSource{URL, SHA256, Name}, destDir)` streams to a temp file, checks size (256 MB cap), SHA-256 and the final name, then renames; any failure leaves nothing. https only (plain http only to loopback, for tests); a redirect to another host or scheme is refused. V `TestDownloadPatch`, `TestDownloadPatchRefusals` (wrong hash, bad hash text, path in the name, http to a stranger, 404, redirect to another host, too large), `TestDownloadPatchCancelled`, all against `httptest` servers on loopback; no real download exists in any test.
- It is reachable only from the wizard, only with `--offer-patch`, only for a `wrong_version` folder, and only after the user types the word `download` (V `TestWizardOfferPatch`, `TestWizardWrongVersionNeverDownloadsByDefault`, `TestConfirm`). `TestNoAutomaticDownload` fails if any other non-test file mentions the download function or imports `net/http`.
- `DefaultPatchSource` (card patchwire) is the vendor's LoD 1.14d installer, built from the `internal/launch` pin (`PatchURL`, `PatchSHA256`, `PatchSize`; V fetched and hashed 2026-11-30, docs/research/patch-source-2026-11-30.md). The server has no https, so plain http is accepted for exactly that URL (and loopback in tests) and the hash is mandatory. `DownloadPatch` wraps `launch.Fetch` (Range resume of a `.part` file, hash before the atomic rename, mismatch deletes) with a same-host redirect rule and a size guard. The file is kept as `data/patch/LODPatch_114d.exe`, never unpacked. When it is present the launcher sets `D2_PATCH_INSTALLER=<that path>` for d2bot and d2d (V in the fork source, apps/d2d/main.cpp: the variable, else `patch =`, wins over the install's patch_d2.mpq; the installer is an MPQ appended to a stub, read as is). U: that d2d, started by `d2bot --managed`, inherits the launcher's environment (`--dry-run` prints the variable), and that `internal/data` can read tables from the installer. A failed or unavailable download prints the URL, size and hash for a manual download, no mirror. Tests use only fake servers behind a client that refuses non-loopback hosts (V `patchwire_test.go`).

## 4. Supervisor additions

- RSS watchdog (`watchdog.go`, hook `RunOpts.Watch`, started beside the bot and stopped when `Run` returns). `Watch` samples every 30 s; when d2d stays above the limit for 3 samples in a row (a level load spike does not count, a new pid or a missing engine resets the count) it is killed with SIGKILL, what the container's cgroup does at its ceiling (`mem_limit: 3g`, S `deploy/d2d-container/compose.tester.yml`, the default `--d2d-rss-mb 3072`; `0` turns it off). V `TestWatchKillsAfterStrikes`, `TestWatchSpikeAndPidChangeAndGap`, `TestWatchOffWithoutLimit` (fake clock), `TestEngineSampler` (fake `/proc`), `TestParseStat`, `TestRunStartsAndEndsWatch`. Linux only: `EngineSampler` reads `/proc` for a process named `d2d` below the bot; elsewhere nothing is sampled.
- U: that `d2bot --managed` restarts a killed d2d the way it does after an OOM kill in the container (not seen outside the container); U: the 3 GB default (no RSS history of a long run exists in the repo, only the container's ceiling); U: the real `/proc` path with a real d2d (the test uses a fake tree).
- `d2d/lib` is put first on `LD_LIBRARY_PATH` when the folder exists (V `TestWithLibPath`); U whether the fork's binary needs it (rpath not checked).
- Not in this slice: LAN or Tailscale access (D6, the dashboard stays on `127.0.0.1`), logout and sleep shutdown hooks, d2bot as library.

## Commands

```
go vet ./cmd/didlebundle ./cmd/didlepack && go test -count=1 -race -p 1 ./cmd/didlebundle ./cmd/didlepack
GOOS=windows go vet ./cmd/didlebundle ./cmd/didlepack     # builds; the launcher still refuses to run there
```

## What the clean-machine drill (slice 3) needs

1. The fork's d2d binary built for Linux from the public tag, its library list from `ldd`, the licence files for each library, and the owner's go on the `SOURCE.txt` wording; then `didlepack` with the real inputs and the tarball unpacked on two distro images with no Docker.
2. A real Diablo II 1.14d folder (and a zip of it) on that machine: `didle --check`, the wizard end to end on a terminal, the hero created and reaching town, a 20 minute health run, stop and restart saving and loading the hero.
3. Answers to the U items above: does d2d need `d2d/lib`, `SDL_VIDEODRIVER=dummy` or a display, does it write into the game folder (slice 1 list), does `d2bot --managed` restart a killed d2d (kill it by hand once), the RSS of d2d over the 20 minutes to set the limit from data.
4. The vendor patch address and hash, if the owner wants the download wired at all.
5. Windows (Job Object, `LockFileEx`, `/proc` replacement) and macOS stay later slices.
