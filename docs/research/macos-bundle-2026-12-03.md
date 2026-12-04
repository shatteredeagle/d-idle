# macOS stand-alone bundle: feasibility study (Apple silicon first)

> status: current research (card macresearch, TASK-1585, 2026-12-03). Docs only: no code was written and no game was run. Nothing here was run on a Mac. Tags: V = read in a file of this repo or of the fork checkout in this run (path named), S = secondary (a doc of ours that cites a source, or my knowledge of Apple's public rules, no page fetched), U = unverified, needs a Mac. Target: classic 1.14d data played by the d2d engine; D2R is not involved.

User go 2026-12-03: macOS is on the roadmap ([ADR 0032](../adr/0032-standalone-app.md) already lists "Linux, then Windows, then macOS"). This page answers: can the bundle ship on an M-series Mac, what is the work, and what does the user need to decide and test.

## 1. Short answer

Feasible, no blocker found. The engine (d2d, built from source with CMake) already builds and passes its tests on a macOS runner in upstream CI and has a macOS packaging recipe. Our Go programs are CGO-free and cross-compile for darwin. What does not exist is the glue: nothing of ours has ever run on macOS, the fork's d2d macOS binary is not in our release pins, and six Go behaviours are Linux-only stubs on macOS (orphan control, parent watch, watchdog sampler, notifications, autostart, frame feed in `/dev/shm`). First milestone (hero walks in town on an M-series Mac) is about 6 to 9 agent-days of code plus one human test session. Release quality (signed, notarized, updater) adds 5 to 8 days and one decision: the Apple Developer account.

## 2. What already works (evidence)

| Fact | Tag | Evidence |
|---|---|---|
| The fork's CI has a `macOS (Clang)` job on `macos-latest` that installs cmake, ninja, sdl3, openal-soft, qtbase, stormlib with brew, builds, runs ctest and runs `cmake --build build --target package` | V | fork checkout `.github/workflows/ci.yml` lines ~94-100, 174-176, 308 (Bink-only FFmpeg cache for Linux and macOS), package step |
| Upstream packages macOS as `D2D.app` (launcher, `d2d` in `Contents/MacOS`) in a `.dmg` (CPack DragNDrop), with the Qt launcher re-signed ad hoc "so Gatekeeper offers Open anyway instead of damaged" | V | fork `apps/CMakeLists.txt` lines ~70-110, ~176-230 |
| Upstream release v0.15.0 carries two macOS dmgs | S | `docs/research/standalone-app-2026-11-30.md` section on the fork (cites the release page) |
| The fork's release workflow already expects `.dmg` assets next to `.tar.gz` and `.zip` ("macOS .dmg ... other platforms are dispatch-only in CI") | V | fork `.github/workflows/fork-release.yml` lines 3 and 61 |
| The engine's control socket is an AF_UNIX stream socket in `components/devctl/devctl.cpp`, with a `sun_path` length check; no Linux-only call in that file (the `#ifdef _WIN32` branches are Winsock) | V | fork `components/devctl/devctl.cpp` lines 14, 51-53, 156-171 |
| The bot talks to d2d through that socket (`internal/d2dctl/client.go` dials `unix`), not through memory reads; `d2dview` also uses unix sockets (`mux.go`) | V | `internal/d2dctl/client.go:116`, `cmd/d2dview/mux.go:108,235` |
| `d2d --headless` runs on SDL's dummy video driver, so the bot path needs no window | V | fork `apps/d2d/main.cpp` lines 7-14 |
| Our Go side has darwin knowledge in the pure helpers: browser (`open`), D2 save dir (`~/Library/Preferences/d2d/save`), install candidates (`/Applications/Diablo II`, `~/Applications/Diablo II`), socket length (104 on macOS), free-space check builds for darwin, `d2dview` CPU sampler builds for darwin | V | `cmd/didlebundle/platform.go:40`, `savedir.go:34`, `wizard.go:111`, `plan.go:60`, `internal/didleupdate/space_unix.go`, `cmd/d2dview/cpu_unix.go` |
| `d2bot`, `d2dview`, `d2dsetup`, `didleboot`, `d2watch` cross-compile with `CGO_ENABLED=0` for darwin (amd64 measured; arm64 is the same toolchain) | V (amd64) / U (arm64 not built this run) | `docs/research/standalone-app-2026-11-30.md` line 52 (built in that run) |
| Path matching in the engine's file lookup is case-insensitive per component ("Wine matches each component case-insensitively; so do we"), so the Linux case-folding is already handled in the engine; APFS is case-insensitive by default anyway | V (comment) / U (macOS case-sensitive volume) | fork `components/install` (the `// Wine matches each component case-insensitively` comment) |

## 3. What is unknown or Linux-only (the gaps)

### Engine side (the private fork, pinned by `release/fork-pins.json`)

| Gap | Tag | Detail |
|---|---|---|
| The pin has only `linux` and `windows` artifacts | V | `release/fork-pins.json` (`artifacts`, `libs`); `didle-release.yml` loops `for os in linux windows` |
| Do the d.idle patches compile and run on macOS arm64? Patch set: lockstep clock, dump/lab/item verbs, `--overlay-dir`, `framefeed`, cursor verbs | U | The CI job builds the whole tree, so compile is likely green on the fork line; only the tagged line run `46873038160` is pinned and I did not read its job list. Runtime is untested |
| `framefeed` is the video path to `d2dview`. Its ring file defaults to a tmpfs path (`/dev/shm/d2dview/frames.ring`); macOS has no `/dev/shm` | V (flag help text in `cmd/d2dview/main.go:53`) / U (fork guard `__unix__ || __APPLE__` at `framefeed.cpp:11` is V, but whether mmap on a regular file is fast enough is U) | Needs a macOS default path (a file in the data dir, or `shm_open`; APFS has no tmpfs, a RAM disk is not acceptable for a user install) |
| No-sound branch `didle/line-ci-nosndio` | S | It exists to build SDL3 without sndio on Linux (`ci.yml` commit "build SDL3 from source without sndio"). macOS uses CoreAudio, so it should not apply; a headless run on a Mac should use SDL's dummy audio driver (env `SDL_AUDIODRIVER=dummy`, U) |
| Libraries: the macOS recipe uses Homebrew bottles (SDL3, OpenAL Soft, StormLib, Qt). `d2d` alone needs SDL3, OpenAL (macOS has the system OpenAL.framework, but the CMake recipe takes openal-soft), StormLib, zlib, bzip2, Bink FFmpeg (built from source, static), libcurl (system on macOS) | S/U | Our bundle needs `d2d` plus its dylibs only, not the Qt launcher. Needs `dylibbundler` or a CMake `install(RUNTIME_DEPENDENCIES)` with `@executable_path/../lib` rpaths and a Homebrew-independent run (test on a Mac with no Homebrew) |
| Qt: our bundle does not use the Qt launcher, but the fork's `apps/CMakeLists.txt` requires `find_package(Qt6 ...)` for the package target | V (line `find_package(Qt6 6.5 ...)`) | Packaging our own folder from the fork's `build/apps/d2d/d2d` plus dylibs avoids Qt; confirm Qt is not linked into `d2d` itself (U, `otool -L`) |
| Rendering and input: the bot sends input verbs through the control socket, `d2dview` draws frames; neither needs a window server | S | A real window (SDL3 + Metal/OpenGL) only matters for the user's own play; U whether the Linux "lab" input verbs behave identically (they are engine code, platform-neutral) |
| arm64 vs x86_64: macOS runners are arm64; x86_64 Macs are out of scope per the brief | S | One arm64-only build is simplest; a universal binary needs two builds and `lipo` (Homebrew bottles differ per arch). Recommend arm64-only first |
| C++26 compiler and Apple clang version: upstream builds with the runner's clang (`macos-latest`) | U | Check the run's compiler version when pinning; AppleClang lags LLVM; this is why upstream CI passing on the runner image matters more than on our own Mac |

### Go side (this repo)

| Piece | State on macOS | Tag | Work |
|---|---|---|---|
| Child death control (`Pdeathsig`) | `internal/d2denv/procattr_other.go` is an empty `ownGroup`; macOS has no `Pdeathsig` | V | Use a process group (`Setpgid`) plus the existing explicit stop chain, and a parent-liveness poll in `d2dview` and the bot (Getppid changes to 1 when the parent dies); design needed, see task M3 |
| Orphan sweep | `cmd/didlebundle/orphans_other.go` returns nil ("macOS has no /proc") | V | Implement with `ps -axo pid,ppid,command` or `sysctl kern.proc` (no `/proc`); can call `ps` through `os/exec`, stays CGO-free |
| `d2dview` parent watch | `parentwatch_other.go` for `!linux`: no sweep and no watch | V | On macOS an orphan re-parents to launchd (pid 1); the same `Getppid` change test works; the Linux file's logic is probably reusable with a build tag change (U) |
| Watchdog sampler (RSS/CPU limits) | `sampler_other.go`: "macOS has no sampler yet" | V | `ps -o rss= -p PID` fallback, or libproc through syscall (CGO-free needs `golang.org/x/sys`, not allowed: stdlib only; use `ps`) |
| Lock | `lock_unix.go` builds for darwin (flock) | V (tag `!windows` family) / U | Smoke only |
| Notifications | `notifyCommand` returns not-ok on darwin | V | `osascript -e 'display notification "..." with title "..."'`, text via argv (`on run argv`) to stay shell-injection safe |
| Autostart | Windows Run key, Linux XDG file only | V | LaunchAgent plist in `~/Library/LaunchAgents/<id>.plist` with `RunAtLoad`, written by `didle autostart on`, loaded with `launchctl bootstrap gui/$UID`; opt-in as everywhere else (user decision 2026-12-02) |
| Library path var | `libPathVar` says `LD_LIBRARY_PATH`, marked U for macOS | V | Not needed if dylibs use `@rpath`/`@loader_path`; SIP strips `DYLD_*` from hardened/system-protected children, so do not rely on `DYLD_LIBRARY_PATH` |
| Bundle verification (`libcheck.go`, glibc floor 2.38) | Linux ABI checks (ELF) | S | Add a Mach-O check: `otool -L` allowlist (only `/usr/lib` and `/System/Library` plus `@rpath`), min macOS version from `LC_BUILD_VERSION` (`vtool`), arm64 only; run it in CI |
| Tray (planned Go tray companion) | not started | V (`docs/research/tray-monitoring-plan-2026-12-02.md`) | A Go tray without CGO on macOS needs either a tiny Swift/ObjC helper or a menu-bar-less design (dashboard in the browser + notifications). Recommend: no tray in the macOS milestone; browser dashboard plus notifications only |
| Self-update | `didleupdate` is generic; manifest assets are keyed by `(os, arch)`, so `darwin/arm64` is expressible; Windows is the only OS with special swap code | V (`PickAsset`, `stage.go`) | A running Mach-O can be replaced by rename (like Linux). On Gatekeeper's side see section 5: files downloaded by our own Go process do not get the quarantine attribute, so the updater is safe from re-prompting (S, see 5) |
| Game data location | Candidates `/Applications/Diablo II`, `~/Applications/Diablo II`; the user's data is whatever they copied | V | See 6: macOS has no standard install of 1.14d; add the wizard path "choose folder" (native folder dialog via `osascript choose folder`) |

## 4. Ranked task list

Sizes in agent-days (S 1, M 2 to 3, L 4+). Order is what to do first.

| # | Task | Size | Needs | Depends |
|---|---|---|---|---|
| M1 | Fork: add a `darwin` job to the fork's tagged build that uploads `d2d-macOS` (arm64 dylib-bundled folder, not the Qt `.app`); fork patch for a macOS framefeed path default. Private fork, push the same day (AGENTS.md rule) | M | fork CI minutes (macOS 10x) | none |
| M2 | Release pins and assemble step: `fork-pins.json` gets `macos` artifact, binary and `libs`; `didlepack` writes a darwin layout; new `release/macos-abi` check (otool allowlist, arm64, minimum macOS) | M | M1 | M1 |
| M3 | Go platform files for darwin: `procattr_darwin.go` (Setpgid), `orphans_darwin.go` (`ps`), `parentwatch_darwin.go`, `sampler_darwin.go`, with fake-exec unit tests that run on Linux | M | none | none, parallel with M1 |
| M4 | Wizard: folder picker (`osascript`), game-folder detection of a copied Windows install (MPQ case, `d2data.mpq` etc.) read-only, Mac save dir | S | none | none |
| M5 | **First milestone smoke** (section 8): headless d2d + bot + dashboard on an M-series Mac | S code, human time | M1, M2, M3 | M1-M3 |
| M6 | Notifications (`osascript`), autostart (LaunchAgent) with tests of the plist text and `launchctl` argv | S | none | M3 |
| M7 | `didle-release.yml`: a `macos-14` job (or a final stage on one) that builds darwin/arm64 Go binaries (can be done on Linux with `GOOS=darwin`), assembles, ad-hoc signs, builds the archive and runs the Mach-O check; manifest `darwin/arm64` asset | M | M2 | M2 |
| M8 | Signing and notarization (Developer ID, `notarytool`, staple), only after the user's decision on the account | M | Apple Developer Program account | M7 |
| M9 | Updater on macOS: swap, quarantine behaviour, rollback drill on a Mac | M | Mac | M7 |
| M10 | Browser dashboard + menu-bar tray decision (Swift helper or none) | M to L | decision | M5 |
| M11 | Universal (x86_64) build | L | second build + `lipo`; only if demand | M7 |

Total to the first milestone (M1 to M5): about 6 to 9 agent-days. M6 to M9: 5 to 8 more. M10 and M11 are optional.

## 5. CI and runner needs, cost

- Runners: `macos-14` (arm64, M1) and `macos-latest` (arm64 today) (S, GitHub's public runner list). Our Go binaries can be cross-built on the Linux runner (`GOOS=darwin GOARCH=arm64 CGO_ENABLED=0`, V pattern from `didle-release.yml`). Only the engine (CMake, clang, Homebrew libs) and the sign/notarize/`otool` steps need a macOS runner.
- The fork's own CI comment says it plainly: "macOS counts 10x" in billed minutes (V, fork `ci.yml` line 16). On a private repo that is 10 billed minutes per minute; on a public repo standard runners are free (S). The fork `d2d-didle` is public (V, `README-DIDLE.md`), so the engine build costs minutes of wall time, not money. Our bot repo's release job is also free if the repo is public. I did not check whether the bot repo is private; if it is, a 3-minute darwin job costs about 30 billed minutes per release (S, 10x multiplier).
- Fork build time: FFmpeg Bink-only build is cached (V); expect a cold build of 15 to 30 minutes on the arm64 runner (U, no run on record for the d2d tree on macOS in this study).
- Secrets for notarization (only if the user approves): an app-specific password or App Store Connect API key plus a Developer ID certificate in the protected `app-release` environment, next to the existing update-signing key (V pattern: `didle-release.yml` header).
- Tests: `ctest` already runs on the macOS job without game data (V). A bot-side smoke with real game data cannot run in CI (D4: we never host game files, V in ADR 0032), so the walk-in-town test is manual on a Mac (section 8).

## 6. Release and updater changes

- Manifest platform keys: assets are matched on `(os, arch)` strings (V `PickAsset`). Add `os: "darwin"`, `arch: "arm64"` (Go's names). No schema change; the Linux-only text in `docs/design/standalone-selfupdate-2026-12-01.md` section 12 needs a darwin line (that file is not mine to edit).
- Archive format. Options:
  - `.tar.gz` of a folder: simplest, matches the updater's stager (V, it unpacks tar.gz and zip), keeps the same layout (`didle`, `bin/`, `d2d/`, `data/`), but a browser download of `.tar.gz` gets the quarantine attribute and Finder extracts the files with it; an unsigned or ad-hoc binary then trips Gatekeeper on first launch (S).
  - `.zip` (Finder's Archive Utility opens it by double click): friendlier than tar.gz for a Mac user; same quarantine behaviour (S). Recommended for a folder bundle.
  - `.dmg` with `D2D.app`: the Mac-native look and the only format that drag-installs. Our design is a portable folder that writes `data/` beside the launcher, and an `.app` in `/Applications` is read-only for non-admins and replaced as a whole by the updater, so `data/` would have to live outside the app (`~/Library/Application Support/didle`, a layout change on this OS only). Recommended later (M10), not for the first milestone.
  - Recommendation: first release `didle-<ver>-darwin-arm64.zip` of a folder (updater unchanged); `.dmg` + `.app` wrapper once notarization exists.
- Gatekeeper, quarantine and signing (S, Apple's public rules; I fetched no page, so re-check before the user pays for anything):
  - On Apple silicon every arm64 Mach-O must carry at least an ad-hoc signature or the kernel kills it at exec ("killed: 9"). Go's linker ad-hoc signs darwin/arm64 outputs by default since Go 1.16 (S); binaries copied or rewritten by `install_name_tool` must be re-signed with `codesign --force --sign -` (U for our dylib bundle, V that upstream re-signs its `.app` ad hoc).
  - Files downloaded by a browser get `com.apple.quarantine`. An unsigned/ad-hoc app then needs right click > Open once (macOS 14), or System Settings > Privacy & Security > "Open Anyway" (macOS 15 removed the right-click shortcut) (S). Files our own Go updater downloads over `net/http` carry no quarantine attribute (S), so updates after the first launch do not prompt again.
  - Notarized + Developer ID signed + stapled bundles open without a warning. Cost: Apple Developer Program, US$99 per year (S). The Apple Developer account is the user's decision, not assumed. ADR 0032 says signing is deferred (V); the user decided unsigned for the Electron viewer beta (S, `docs/desktop-electron.md` via the 11-30 study). Recommend: ship ad-hoc signed + a one-page "first start on macOS" instruction for the beta, then re-decide.
  - Hardened runtime with notarization needs entitlements for anything that does JIT or loads unsigned dylibs; d2d bundles signed dylibs, so no exceptions are expected (U).
- Updater: the staged swap uses rename for non-Windows (V `stage.go:205`, `swap_fs.go:43`), fine on macOS (a running executable can be replaced). After the swap every new Mach-O must be signed, so the release job signs before packing; the updater verifies our own manifest signature (V, d2sign), independent of Apple.

## 7. Game data on a Mac

- No standard 1.14d install exists on macOS (the old Mac client was 1.09-era classic Mac OS; Blizzard's Battle.net client for Diablo II LoD on macOS does not exist; D2R is Windows only) (S). So the user brings a copied folder from a Windows install or a disc image: `d2data.mpq`, `d2exp.mpq`, `d2char.mpq`, `Patch_D2.mpq` and more (the required list with minimum sizes is `cmd/didlebundle/gamefiles.json`, V first lines read). Install detection in the engine covers "macOS app folders" (S, 11-30 study line 109).
- The game folder is read in place (V `docs/standalone-bundle.md`). On macOS read-only is easy; removable volumes and "Files and Folders" privacy prompts (Desktop, Documents, Downloads) will appear the first time `d2d` reads from there (S, TCC); a launcher-owned child process inherits the launcher's grant, so the first-run wizard should read the folder from the launcher before spawning (U).
- Case: default APFS volumes are case-insensitive, and the engine matches case-insensitively (V comment). A case-sensitive APFS volume works through the same fold (U).
- Saves: engine default `~/Library/Preferences/d2d/save` (V `savedir.go`); the bundle keeps its own `data/` and passes the save dir explicitly as on Linux (V). Do not use `~/Documents` (iCloud sync would copy saves).

## 8. Minimal first milestone and test plan

Milestone: "the bundle builds and a hero walks in town on an M-series Mac". Not signed, not notarized, not auto-updating. Acceptance: a `didle-<ver>-darwin-arm64.zip` from CI, unpacked on a clean Mac with no Homebrew and no developer tools, `didle --check` passes, `didle --game ... --name T --class Sorceress` creates a hero, the dashboard shows town, the hero moves (walk to a waypoint or the stash), `didle` stops cleanly and no `d2d`, `d2bot` or `d2dview` process is left.

What the coordinator can do without a Mac: M1 to M3, M4, M6 code and unit tests; the CI artifact; `otool -L` / `lipo -info` output from the runner's log as evidence for the library check.

### Test steps for the user (do not assume access; any M-series Mac running macOS 14 or newer will do; the Mac mini or the laptop both qualify)

Prerequisites: a copy of the Diablo II + LoD 1.14d data folder on the Mac (the MPQ files, not an installer). No Homebrew needed for the test; if it is installed, say so in the report.

1. Download the zip from the release or CI artifact into `~/Downloads`; unzip with Finder (this is the quarantined path a real user takes). Move the folder to `~/didle`.
2. Open Terminal, `cd ~/didle`, run `xattr -l ./didle` and note whether `com.apple.quarantine` is present. First try `./didle --version`. Expected on an unsigned bundle: a Gatekeeper dialog. Record the exact text. Then `xattr -dr com.apple.quarantine ~/didle` (or System Settings > Privacy & Security > Open Anyway) and retry.
3. `./didle --check --game "/path/to/Diablo II"` (a folder with the MPQs). Expect: bundle OK, game OK. Record the output.
4. `./didle --dry-run --game "/path/to/Diablo II" --name Zapp --class Sorceress` and keep the output (tokens are masked).
5. `./didle --game "/path/to/Diablo II" --name Zapp --class Sorceress --console`. Wait up to 2 minutes. Open the dashboard URL it prints (loopback). Expect a hero in town. If it fails, save `data/logs/` (no secrets in it; the repo's redaction applies).
6. Watch for 5 minutes: the hero should walk and shop. Note CPU (Activity Monitor), whether a window opened (should not), and whether audio played (should be silent).
7. Stop with Ctrl+C, then `pgrep -fl "d2d|d2bot|d2dview"` must print nothing; if it does, copy the lines (this proves task M3).
8. Reboot-less crash test: start again, `kill -9` the `didle` process only, wait 10 seconds, `pgrep -fl "d2d|d2bot|d2dview"`. Orphans here are the known gap (task M3) and are useful evidence.
9. Report: macOS version, chip, the Gatekeeper text, outputs of steps 3 and 7, a screenshot of the dashboard.

Evidence this plan produces: resolves every U in sections 2 and 3 about launch, library bundling, Gatekeeper behaviour and process cleanup.

## 9. Open questions for the user or the coordinator

1. Apple Developer account (US$99 per year): yes (notarized, no warnings, `.dmg`/`.app` path) or no (ad-hoc beta with a first-start instruction)? Not assumed. Needs an answer before M8 only.
2. Is the bot repo public (free macOS minutes) or private (10x billing)? I did not check.
3. Does the user want a menu-bar tray on macOS, given the Go tray plan has no CGO route there (M10)?
4. x86_64 Macs: ignored in this plan (M11 only on demand).
5. Fork work (M1) touches the private fork: the coordinator or a fork-owning card must take it, with the same-day push rule.
6. Whether `framefeed` should use a file in the data dir on macOS or a different transport (a fork design choice).

## 10. Dead ends and caveats

- I did not fetch Apple or GitHub documentation pages; every Apple-rule statement is S from general knowledge and must be re-checked when the signing decision is made.
- I did not read the CI job log of the pinned fork run, so "the macOS job passes on the pinned commit" is U; only the workflow definition is V.
- The case-folding evidence is a source comment, not a test on a macOS volume.
