# macOS M1, engine side: an arm64 d2d folder from the fork (2026-12-03)

> status: current (card macengine, TASK-1589). Engine half of milestone M1 in [macos-bundle-2026-12-03.md](macos-bundle-2026-12-03.md). Tags: V = read in a CI log or file in this run (named), S = secondary, U = unverified (needs a real Mac). The pin in `release/fork-pins.json` was not touched.

## 1. Result

The private d2d fork now builds a macOS arm64 engine folder in CI: `d2d` plus the three Homebrew dylibs it needs (SDL3, OpenAL Soft, StormLib), no Qt launcher, no `.app`. Every dependency left is a system library (`/usr/lib`, `/System/Library`) or sits in `lib/` next to the binary (`@executable_path/lib/...`, `@loader_path/...`). All 704 engine tests pass on the runner (510 skip: no game data on a runner, as on Linux and Windows). Nobody has run the folder on a real Mac with a game folder; section 6 lists what that needs.

## 2. What was built (V, fork commits and public runs)

| Item | Value |
|---|---|
| Fork branch (private remote and the public mirror's `didle/line-ci-mac`) | `didle/mac-artifact`, from the pin commit `cbd04ef7bb9b` (`didle-line-20261203`) |
| Commits on it (all on the private remote the same day) | `e649e8e0f` workflow and bundler (plus an empty retrigger `57e43bf50` and `d2a20db49`), `3c9674a16` runner fix, `59367e098` two runners and checks, `85da5254e` final |
| New files | `.github/workflows/didle-mac.yml`, `tools/didle/macos_bundle.py` (no change to engine code, no change to `ci.yml`) |
| Trigger | push to `didle/line-ci-mac` or manual dispatch; the line's own `CI` run on that branch is unchanged |
| Configure flags | the Linux no-sound line's: `RelWithDebInfo`, `D2D_TESTS_DEBUG_INFO=OFF`, `D2D_WERROR=OFF`, ccache, plus `CMAKE_PREFIX_PATH` for Homebrew Qt (the tree's `apps/` still wants Qt for configure). `D2D_SENTRY=OFF`: a development line has no crash reports, the tag run turns them on |
| Libraries | Homebrew bottles: `sdl3` 3.4.20, `openal-soft` 1.25.2, `stormlib` 9.40 (dylib `libstorm.9.30.0`); FFmpeg is the tree's static Bink-only build (not a dylib); zlib, bzip2, libc++ are system |
| Bundler | `tools/didle/macos_bundle.py`: copies each non-system dependency (following symlinks), rewrites install names, deletes Homebrew rpaths, re-signs ad hoc (`codesign --sign -`, required for arm64 after `install_name_tool`), prints `otool -L` for every file and fails when anything points outside the folder or the system |

Why the Linux "no sound" flags do not carry over: that branch builds SDL3 without sndio; macOS uses CoreAudio and the Homebrew SDL3 has no sndio. The headless smoke sets `SDL_AUDIODRIVER=dummy` (U whether the bot path needs it; the engine did not touch audio before it stopped, see 4).

## 3. CI runs

| Run | Runner | Result |
|---|---|---|
| [47242401351](https://github.com/shatteredeagle/d2d-didle/actions/runs/47242401351) (commit `3c9674a16`) | `macos-latest` (macOS 26.7, Xcode 26.6, Apple clang 21) | green, 50 min cold build; artifact `d2d-macOS-arm64`, 6.75 MB (`tar.gz`) |
| [47249820498](https://github.com/shatteredeagle/d2d-didle/actions/runs/47249820498) (commit `59367e098`) | `macos-15` (15.8.2, Xcode 16.4, Apple clang 17) and `macos-latest` | both built and passed 704/704 tests; both failed only my new "run it" step, which treated d2d's expected exit 1 (no game data) as a failure; the CI log of that step is the evidence in section 4 |
| [47254441117](https://github.com/shatteredeagle/d2d-didle/actions/runs/47254441117) (commit `85da5254e`, the final one) | `macos-15` and `macos-latest` | both green: 704/704 tests, bundle check, no-Homebrew start; artifacts `d2d-macOS-arm64-macos-15` and `d2d-macOS-arm64-macos-latest`; `macos-15` build 37 min cold |

First attempt failed at start: `macos-14` is not offered any more ("The configuration 'macos-14-arm64-us-default is not supported'", check-run annotation). Use `macos-15` or `macos-latest`. The GitHub run API also gave 502 on the jobs endpoint for a while; the check-run annotation endpoint still worked. Push-triggered runs started 10 to 15 minutes after the push (S, observed).

## 4. What the CI log shows (V, run logs above)

- `file`/`lipo -info`: `Mach-O 64-bit executable arm64`, non-fat, arm64 only.
- Minimum macOS (`LC_BUILD_VERSION minos`) equals the runner's: 15.0 for the `macos-15` leg (the binary and all three dylibs), 26.0 for the `macos-latest` leg. So the deployment target is not set by us; Homebrew bottles carry the same value. A folder from the `macos-latest` leg does not load on macOS 15 or earlier. Ship the `macos-15` build (the pin line should do the same). Going lower than 15 needs bottles for an older macOS or building SDL3, OpenAL and StormLib from source with `CMAKE_OSX_DEPLOYMENT_TARGET`; not tried.
- Runtime dependencies of the folder (the `otool -L` list, run `3c9674a16`):
  - `d2d`: `lib/libSDL3.0.dylib`, `lib/libopenal.1.25.2.dylib`, `lib/libstorm.9.30.0.dylib`, `/usr/lib/libz.1.dylib`, `libbz2.1.0.dylib`, `libc++.1.dylib`, `libSystem.B.dylib`.
  - `libSDL3`: system only: Cocoa, AppKit, Metal, QuartzCore, CoreAudio, AudioToolbox, AVFoundation, GameController, IOKit, CoreHaptics, CoreMedia, CoreVideo, Carbon, ForceFeedback, UniformTypeIdentifiers, Foundation, CoreFoundation, CoreGraphics, CoreServices, libobjc.
  - `libopenal`: AudioToolbox, AudioUnit, ApplicationServices, CoreAudio, CoreFoundation, libc++, libSystem.
  - `libstorm`: Carbon, libz, libbz2, libc++, libSystem.
  - No Qt, no Homebrew path, no libcurl, no FFmpeg dylib.
- The "run it" step moves `/opt/homebrew` away first, copies the folder to a new directory and runs it: `d2d --help` prints the fork's help (including `--lab-verbs`, `--overlay-dir`, `--lockstep`, `--devctl`, so the d.idle patch set is in the macOS binary); `d2d --headless` without `--devctl` prints its banner (git hash, branch, user dir `~/Library/Preferences/d2d`) and exits. With a socket path and no game data it stops with `[ERROR] no Diablo II data: pass --data ...` (exit 1) before a window or the socket exist. That proves load, dyld resolution without Homebrew and the data-folder check; it does not prove the engine loop (U, needs game files).
- Sizes, `macos-15` artifact of the final run: `d2d` 15.9 MB, `lib/` 4.3 MB, folder 19 MB, `tar.gz` 6.81 MB, sha256 `ed7c3ae4ef6c...3801563` (full value in the artifact's `.sha256`). The dependency list above is identical for `macos-15` (V, final run log).
- Build time: 37 to 50 min cold (1747 ninja steps; ccache is only saved by `main`, so branch runs are cold); a Linux-sized job. The tests take 25 s. A tag run on the line would be about as slow as the Linux job; no macOS billing multiplier applies because the fork repo is public (S, 11-30 study).

## 5. What failed or is open on the engine side

- `macos-14` unsupported (above).
- The first "run it" check was wrong (expected exit 1); fixed in `85da5254e`.
- Not done on purpose: the framefeed default path (`/dev/shm/d2dview/frames.ring` does not exist on macOS; the video path to `d2dview` needs a macOS default, a fork patch and a design choice, study section 9 question 6). `d2dview` passes its own path today (U whether it does on macOS).
- Not done: no change to `release/fork-pins.json`, `ci.yml`, `fork-release.yml` or the tag line; the dmg in the pinned run (`d2d-macOS`, 37 MB, contains `D2D.app` with the launcher) stays as upstream's package. Task M2 decides whether the pin takes this folder (a pin entry needs a tagged run; this branch is a development line).
- Licenses: the folder carries the fork's `LICENSE` only. SDL3 (zlib), OpenAL Soft (LGPL), StormLib (MIT) texts belong in `release/licenses` when M2 assembles the bundle (S, as for Linux and Windows).
- Signing: ad hoc only (arm64 needs a signature to run at all). Notarization stays the user's decision (study section 9, question 1).

## 6. What still needs a real Mac

Hero in town with the player's own game files (D4: nothing here hosts or downloads game data). Steps use the artifact from the final run; do the study's section 8 list for the whole bundle, and this engine-only part first:

1. Download `d2d-macOS-arm64-macos-15` from the run in section 3 (a browser download; GitHub artifacts are zip files wrapping the `tar.gz`), unzip and untar with Finder or `tar -xzf` into `~/d2d-test`. Note whether `com.apple.quarantine` is on `d2d` (`xattr -l d2d`).
2. `./d2d --help`: expect the same help as the log. Record the Gatekeeper text if it blocks; clear with `xattr -dr com.apple.quarantine ~/d2d-test` and retry. Record `sw_vers` (needs 15 or later).
3. Without Homebrew: `ls /opt/homebrew` may not exist on a clean Mac; the run must work either way.
4. `SDL_AUDIODRIVER=dummy ./d2d --headless --devctl /tmp/d2d.sock --data "/path/to/Diablo II" --lab-verbs` (data folder with the MPQs; flags per `--help`). Expected: it stays running, the socket appears, `nc -U /tmp/d2d.sock` answers a verb (the bot's verb list: `internal/d2dctl`). Record what the log prints; if it exits, keep the log.
5. Same without `SDL_AUDIODRIVER=dummy` to see whether CoreAudio opens a device headless (U).
6. A visible window run (no `--headless`) only if wanted: character select appears.
7. Anything that fails with "image not found" or "Library not loaded" is a bundling bug: send the `otool -L ./d2d` and the message.

Unverified until then: engine loop on arm64 (the 704 tests ran, but 510 skip without MPQs), `--headless` on SDL's dummy video with Metal absent, StormLib reading a copied Windows folder (case folding on APFS), CoreAudio headless, unix socket path length (macOS limit 104; the study notes `didlebundle` already checks it), framefeed ring location, and the Gatekeeper dialog text.

## 7. For task M2 (pins and assemble), interface notes

- Folder layout: `d2d`, `lib/libSDL3.0.dylib`, `lib/libopenal.1.25.2.dylib`, `lib/libstorm.9.30.0.dylib`, `LICENSE`, `SOURCE.txt` (commit and runner). A pin entry would be artifact `d2d-macOS-arm64-macos-15` (name is per runner), binary `d2d`, libs `lib/*.dylib`; the dylib file names carry versions that Homebrew changes, so the assemble step should glob `lib/*.dylib` and check them against an allowlist rather than name them (U which way the pin schema wants it).
- Mach-O ABI check for M2: `otool -L` allowlist of `/usr/lib`, `/System/Library`, `@executable_path/lib/`, `@loader_path/`, arm64 only, `minos <= 15.0`; `macos_bundle.py` already prints and checks the first two.
- Reproducible from the pin: build from `cbd04ef7bb9b` plus the two new files. The run builds the commit it is pushed at; the bottle versions float with Homebrew (V from the log), so the folder is not byte-reproducible. To pin them, build the three libraries from source or record the bottle versions in the pin.
