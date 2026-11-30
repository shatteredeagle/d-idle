# d.idle as one stand-alone application (no container): research and plan

> status: research for a user decision, 2026-11-30 (card standalone, TASK-1406). Docs only: no Go change, no game run, nothing pushed or posted. NOT LEGAL ADVICE where it reads licences. Target: classic 1.14d, not D2R.

Tags: **V** = verified in this run (how is said), **S** = secondary (one of our docs or an upstream text, named), **U** = unverified or from memory. "The fork" = the d.idle fork of d2d; "upstream" = `psi29a/d2decomped`. Fork facts were read in the private fork checkout on the worker host with `git show` / `git diff` only.

## 0. Recommendation in ten lines

1. Ship **one bundle per OS** that holds a Go launcher (our code) and the fork's `d2d` binary beside it; the launcher starts `d2d` headless as a **child process** and talks to it over the local control socket, exactly as `d2bot --managed` already does. No container, no Docker, no Wine.
2. Do **not** embed d2d as a library or through cgo. The licence would allow it (both sides are GPL-3.0-or-later); the engineering does not pay (section 2).
3. The bundle carries the engine; nothing is downloaded at first run. The user points the app at their own Diablo II folder, which is read in place, read-only.
4. The fork keeps existing and its binary is built for Linux, Windows and macOS by CI in the **public** fork repository, from a public tag, so each binary has its Corresponding Source at the same place.
5. Order: Linux portable folder first (the proving slice, 4 to 6 days), then Windows, then macOS, then the existing Electron viewer becomes the one window around it.
6. The container image stays for the sandboxes and the lab and is built from the same launcher code, so there is one start path, not two.

## 0.1 What an earlier review already settled, and what changed since

`docs/research/architecture-review-2026-11-10.md` (TASK-270) asked the same question and recommended the same shape: one release layout (`bin/`, `d2d/`, `data/`, signed manifest), one Go supervisor, native packages per OS and the container as one packaging. Read it for the option matrix, the Docker Desktop cost and the hosted-beta analysis; this doc does not repeat them. The user's answers were drafted as a decision record that never landed as an ADR (S `docs/process/grill-queue-2026-11-11.md` section 2.1; the number 0020 went to another record): hybrid direction, Linux-only targets for now, a sleeping hero is acceptable, hosted beta rejected, the Windows control-channel patch approved but parked.

What is new on 2026-11-30:
- The user now asks for the stand-alone app as the goal, so the parked native packagings are the work, not a later phase.
- The review's main Windows blocker is gone: upstream merged a Windows control channel on 2026-11-12 (PR #488, section 5). No fork patch is needed for it.
- The review measured d2d linked against StormLib and libcurl; today's fork build links neither dynamically (section 1.2), so the bundle is smaller than assumed.
- The fork grew: the release line is now 160 commits over upstream (section 3.1), and the product depends on more of it (item, input and vault verbs).
- The atomic save is upstream (PR #854), and the lockstep clock is an open upstream PR (#855).

## 1. What d.idle depends on at runtime today

### 1.1 The friend pack and sandboxes (container route)

| Dependency | Detail | Tag |
|---|---|---|
| Host | Linux x86-64, Docker with the compose plugin | V `tools/friendpack/README.txt` |
| Image | Ubuntu 26.04 runtime stage with `libsdl3-0 libopenal1 libcurl4t64 libstorm9 zlib1g libbz2-1.0 tini ca-certificates`, user uid 1000 | V `deploy/d2d-container/Dockerfile.d2d` |
| Processes | `tini` -> `didleboot` (boot shim: picks the release, rolls back a bad update) -> `entrypoint.sh` -> `d2dsetup` (first-run wizard, exits) -> `d2dview` (tap) + `d2bot --backend d2d --managed` -> `d2d --headless --devctl ...` (child of d2bot) | V Dockerfile ENTRYPOINT, `entrypoint.sh`, `cmd/didleboot/main.go`, `internal/d2denv/proc.go` |
| Sockets | d2d's AF_UNIX control socket (single client); the tap makes `<sock>.ctl` (full) and `<sock>.view` (read-only) | V `docs/d2d-container/README.md`, fork `docs/control_channel.md` |
| TCP ports | 8891 watch page and video, 8892 answer route (published); 8893 tap and 8420 bot API (loopback inside) | V `entrypoint.sh` defaults; S same README |
| Files in | game archives mounted read-only at `/game`: `d2data`, `d2exp`, `d2char`, `Patch_D2` (.mpq) required; only the `*.mpq` files are mounted | V `entrypoint.sh` check, release 0.1.3 notes |
| Files out | volume `/data`: d2d saves under `config/d2d/save/`, bot state `instances/<id>/`, table cache, `watch.token`, `access.json`, `wizard.json`, downloaded releases under `didle/` | V `entrypoint.sh`, `internal/paths/paths.go`, `cmd/d2dsetup/README.md` |
| Environment | about 30 `D2D_*` / `D2BOT_*` / `DIDLE_*` variables set by the image, compose file and wizard; `SDL_VIDEODRIVER=dummy`, `ALSOFT_DRIVERS=null`, `SENTRY_DSN=` empty | V Dockerfile ENV, README environment table |
| Container limits | `--memory 3g --cpus 2 --cap-drop ALL`; the smoke ran with `--network none` | S README run line and smoke result |
| Network | none for play; the update client asks our own signed feed | S `docs/self-update-release.md`, `docs/desktop-electron.md` |
| Fork flags | sandboxes pass `--item-verbs --vault-verbs --vault-pay`; `--lab-verbs` is never passed to a tester | S `docs/upstream/MAINTAINER-INDEX.md`; V `docs/lab-verbs.md` |
| Hosts | none at runtime. The lab hosts (worker, board, NAS, forge) are development and deployment only | S AGENTS.md, `docs/process/public-split.md` |
| Viewer | any browser; optional Electron app `apps/desktop-electron` (a window around the watch URL, built, not run on real desktops) | V `docs/desktop-electron.md` |

### 1.2 What is really needed (the container is a wrapper)

- The lab already runs d2d and the bot **natively, without a container**: a wrapper script starts d2d with its own `XDG_*` directories and socket, and `d2bot --managed` starts d2d itself with `exec.Command` and private `XDG_CONFIG_HOME` / `XDG_DATA_HOME` (S `docs/d2d-fork.md` section 1; V `internal/d2denv/proc.go` `launch`). ADR 0001 says the same: container as the end goal, native as the dev path.
- So the true runtime set is: three Go programs (`d2bot`, `d2dview`, `d2dsetup`), one C++ program (`d2d`), four shared libraries, the user's MPQs, one writable data directory. What the container adds is: the base libraries, the env defaults, the start order (a 174-line shell script), `tini`, resource limits and the update shim.
- The fork's d2d binary needs only `libSDL3`, `libopenal`, `libz`, `libbz2`, `libstdc++`, `libm`, `libgcc_s`, `libc` (V `ldd` on the current fork build `d7e6d7769`, 19.0 MB unstripped; highest symbols GLIBC 2.38, GLIBCXX 3.4.32, V `objdump -T` and its provenance file). It does not link libcurl, Qt or StormLib dynamically (V same `ldd`).
- Our Go programs are standard library only and CGO-free. **V (built in this run, Go 1.27.3, `CGO_ENABLED=0`)**: `d2bot`, `d2dview`, `d2dsetup`, `didleboot`, `d2watch` cross-compile for `linux`, `windows` and `darwin` (amd64). `d2doctor` fails on Windows only (`internal/setup/env.go` uses `syscall.Statfs`). Compiling is not running: nothing was run on Windows or macOS (U).
- Unix-only spots on the play path found by grep (V): `nice` is exec'd when `Nice > 0` (`proc.go`), `/proc/<ppid>/comm` in `cmd/d2bot/supervise.go`, `/tmp` defaults in `cmd/d2dview` and `internal/paths/legacy.go`, signals in `didleboot`. Eleven packages have OS-tagged files.

## 2. Packaging options

| Option | What | Effort | Risk | Size (U unless said) | Updates | Cross-platform | Verdict |
|---|---|---|---|---|---|---|---|
| A. Bundle + child process | Go launcher + fork `d2d` binary + its libs in one folder per OS | low: the process model exists | low | `d2bot` 42 MB, `d2dview` 15 MB, `d2dsetup` 16 MB, d2d 19 MB, all unstripped (V); about 35 MB compressed | swap files, restart; signed manifest exists | yes: Go cross-compiles (V), upstream builds d2d on 3 OS (V upstream CI and release assets) | **recommended** |
| B. Thin launcher, engine downloaded at first run | same, engine fetched from the fork's release | low | medium: first run needs network; a dead link bricks installs | smallest download | same | yes | no: breaks "nothing else to set up" and offline |
| C. Embed d2d as a library (cgo, one process) | link d2d into the Go binary | very high | high | similar | whole app each time | poor | **no** (below) |
| D. Build d2d on the user's machine | ship source, compile at install | medium | very high: needs a C++26 compiler, CMake 3.28, Ninja, SDL3 (V upstream README) | small | slow | poor | no for users; stays the GPL "from source" path |
| E. Keep the container, hide it | bundle Podman or require Docker Desktop | low | high on Windows and macOS (a VM under the hood) | image 386 MB (S container README) | image pulls | poor | no: it is what the user wants to leave |
| F. A + one window | the Electron viewer starts the launcher as its child | medium, after A | medium | +100 MB (S: accepted 2026-11-10) | Electron updater or ours | yes | phase 4 |
| G. Native installers around A | NSIS + portable zip, dmg, AppImage or tar.gz, deb | low each | low | same as A | same | yes | yes, per OS as each lands |

Why not C (embedding):
- d2d has no library surface: the game loop is one function of about 900 lines in `apps/d2d/main.cpp` that owns SDL, the clock and the socket pump (S `docs/d2d-fork.md` section 2). Turning that into a callable library is a second fork of the engine.
- cgo ends "standard library only, CGO off" and the one-line cross-compile; every OS then needs a C++26 toolchain inside our build (upstream uses C++23 mode on MSVC, V top `CMakeLists.txt`).
- One process means an engine crash kills the bot. Today the bot survives it: `d2denv.Proc` redials and restarts d2d, and long runs must restart d2d anyway because memory grows by about 100 MB per first-visited level (S `docs/d2d-fork.md` Risks; V `proc.go` comments).
- The user's rule "no d2d code in this repo" holds without effort when the engine is a separate program.

## 3. Licensing

### 3.1 Code (not legal advice)

| Fact | Tag |
|---|---|
| Our repo is GPL-3.0-or-later; d2d is GPL-3.0-or-later; our Go code has no third-party dependency | V `LICENSE`, ADR 0010 |
| GPLv3 section 5, last paragraph: separate and independent works on one medium are an "aggregate", and the licence of one does not extend to the others | V fetched https://www.gnu.org/licenses/gpl-3.0.txt |
| FSF FAQ: programs that talk through "pipes, sockets and command-line arguments" are normally separate programs; modules in one executable or one address space are one program | V fetched https://www.gnu.org/licenses/gpl-faq.html#MereAggregation |
| GPLv3 6(d): binaries may be offered from a network server with the Corresponding Source on the same or another server, with clear directions next to the binary, for as long as the binary is offered | V same text, section 6 |

What follows for a combined distribution:
- Because **both** parts are GPL-3.0-or-later, the question "does the socket boundary keep the bot outside the GPL" (asked in `docs/d2d-container/gpl.md` when our code had no licence) no longer decides anything: either reading ends in a GPL bundle with full source. The process boundary is kept for engineering and for the repo rule, not as a legal shield.
- Who ships what: we ship (a) our Go binaries, source = this repo at the release commit; (b) the fork's d2d binary, source = the public fork repo at the exact tag, plus build recipe and dependency pins; (c) third-party libraries with their notices: SDL3, OpenAL Soft, zlib, bzip2, StormLib, CLI11, the Bink-only FFmpeg (S `docs/d2d-container/gpl.md`; their licence texts U here).
- The public fork repository is behind: its `didle/main` is the state of 2026-11-07 (V `docs/fork-publication/PUBLISHED.md`), while the line the sandboxes run (`didle/rebase-20261130`, tip `d7e6d7769`, 160 commits and +10,817 / -230 lines in 130 files over upstream `10cc53438`) is on the private remote only (V `git rev-list --count`, `git diff --shortstat`, `git branch -r --contains`). **No binary of that line may leave before its source is public.** Publishing needs the user's go (AGENTS.md).
- Build the shipped d2d with `D2D_GAME_ONLY=ON` (d2d alone, no crash reporter; option exists, V upstream `CMakeLists.txt`) and an empty Sentry DSN as the image does today (V Dockerfile). Then nothing in the engine can phone home.
- Open items carried over, still open: no GPL reviewer is named (S ADR 0003, `docs/tester-licence.md`); the upstream icon is Freepik-licensed (V upstream `LEGAL.md`); the fork replaced the window icon (S MAINTAINER-INDEX) but whether no Freepik art remains in the binary is U.
- Blizzard's terms on bots and on its names are covered in `docs/research/legal-note.md`; nothing here changes that reading. A public stand-alone download raises visibility, not the legal position (U).

### 3.2 Game data

- The user supplies everything Blizzard owns: the MPQ archives, and optionally `Game.exe` (only its version number is read). Nothing of it is in any bundle, repo, cache we ship, or update.
- **Nothing Blizzard-owned may be downloaded from GitHub.** There is no licence that lets anyone host MPQs, ISOs, `Game.exe`, the patch installer, extracted tables or art there. What may come from GitHub: the fork's source and binaries, our own releases, third-party open-source libraries.
- The one optional download from Blizzard itself: the 1.14d patch installer `LODPatch_114d.exe`. Blizzard's own server still serves it (V today: `curl -I` of the URL in `internal/launch/download.go` answered 200, 6,343,200 bytes, the size pinned there with a SHA-256). d2d can read the 1.14d tables straight from that installer for an older install (`patch =` in `d2d.cfg`, V upstream README). The user downloading it from Blizzard is not us redistributing it. It is not Battle.net, but it is a network call to a Blizzard host, so it is a user decision (D5).
- Where to get the game: Blizzard still offers the classic game to key owners (U, not fetched; the download page needs a login).

## 4. Game-file ingestion

What exists already:

| Piece | Where | Tag |
|---|---|---|
| Folder check: four required MPQs case-insensitive, MPQ magic, size floor, one plain sentence per problem, D2R and "no LoD" refused, verdicts `wrong_version` / `unconfirmed` | `cmd/d2dsetup/check.go` | V read |
| 1.14d proof by SHA-256 of `Patch_D2.mpq` (one hash, taken from the owner's install) | `cmd/d2dsetup/tables.json` | V read |
| `Game.exe` file version reader, 1.14d = 1.14.3.71 | `internal/launch/pe.go` | V read |
| Patch download with pinned hash, resume, atomic rename | `internal/launch/download.go` | V read; never used on the d2d route |
| Install detection (Windows registry and VirtualStore, Wine/Lutris/Bottles/Proton prefixes, macOS app folders), classification 1.14d / other 1.14 / legacy / Resurrected, read-only, plain C++ without Qt | upstream `components/install/install.hpp` | V read |
| Import from the four CD ISOs into a folder the user picks; "Verify files" that reads every MPQ | upstream launcher, `components/iso9660` | V upstream `apps/launcher/README.md` |
| No CD key ever read or stored | wizard refuses a `cd_key` field; pack mounts only `*.mpq` | V `cmd/d2dsetup/README.md` |

Proposed flow (needs, not a wireframe):
1. **Detect** local installs and list them with a verdict each. Reuse upstream's detector by adding one small read-only command to the fork (`d2d --list-installs`, JSON; the component is already Qt-free) instead of porting the registry and Wine logic to Go. It is also something upstream might take.
2. **Accept** a folder (picker, typed path or dropped folder), an unzipped download one level down (handled since 0.1.2, V release notes), or the four ISOs (copy to a folder the user picks; the only case that copies game data).
3. **Validate** before anything starts: required archives, magic, D2R refusal, version by `Patch_D2.mpq` hash and by `Game.exe` version when present. Verdict words stay the existing ones.
4. **Fix a wrong version** without touching the install: point at a `LODPatch_114d.exe` the user has, or fetch it from Blizzard on an explicit button (D5). Gap: the bot reads the tables itself (`internal/data`, `D2BOT_GAMEDIR`); whether it can read them from the installer the way d2d does is U and must be checked before this path is promised.
5. **Errors**: one sentence, the file name, and the one thing to do. Paths with spaces and non-ASCII characters must be in the drill set (a space broke the installer once, V 0.1.2 notes).
6. **Never**: Battle.net, any account, the key file, writing into the game folder.

Weak spot: one pinned `Patch_D2.mpq` hash. Legitimate 1.14d copies from other sources or languages may differ (U); the `unconfirmed` verdict must let the user continue with a warning.

## 5. The fork: what ships, what must change first

What the product needs from the engine (realtime play, not the lab):

| Fork feature (ids of `docs/upstream/MAINTAINER-INDEX.md`) | Needed in a shipped app | Upstream state today |
|---|---|---|
| F2 `dump` JSON, F3 read-only debug reads | yes: the bot reads the game only through them | fork only |
| F9 input verbs, F8 item verbs and `caps` | yes (ADR 0021: verb, then hotkey, then click) | fork only |
| F7 `framefeed`, `cursor` | yes for video; the feed is POSIX-only and compiles to nothing on Windows (V `framefeed.cpp` guard), so Windows video falls back to the tap's screenshot path (U) | fork only |
| F10 to F12 vault verbs, gold pay / credit, direct equip | yes for the Vault pages (knob `loot.vaultDirectEquip` default 1); two flags still say "SPIKE" in their help text (V fork `main.cpp`) | fork only by design |
| F6 `--overlay-dir`, L2 `--ladder-runewords` | d.idle mode only | fork only |
| F14 atomic save | yes | **merged** upstream, PR #854 (V `gh pr list`) |
| F1 lockstep clock, time scale | no for the product (it plays in real time); yes for lab, scenarios and gates | PR #855 **open** (V `gh pr view`: +310 / -10) |
| L1 ladder uniques | fidelity | PR #876 **open** (V `gh pr view`); the cube bundle merged as #860 (V) |
| F5 `--lab-verbs` | never passed by the launcher; stays flag-gated and off | fork only |
| Windows control socket | yes | **merged** upstream, PR #488, Winsock AF_UNIX, Windows 10 1803 or later (V `gh pr view`; present on the fork line, V `git show`) |

Consequence: even with #855 and #876 merged, the product still needs F2, F3, F7 to F12, so **the app ships the fork's binary for the foreseeable future**. Upstream's maintainer keeps upstream a clean reimplementation until 1.0 (S decisions.md, tester build bullet).

Must be done before a stand-alone binary leaves:
1. Publish the release line of the fork to the public repository with a tag per release (user go).
2. CI in the public fork that builds `d2d` for Linux, Windows and macOS from that tag. Upstream's workflow already does all three plus packages (V `.github/workflows/ci.yml` job names; release v0.15.0 has Windows AMD64 and ARM64 zips, two macOS dmgs, a Linux tarball, V `gh release view`). The fork's 10.8 k added lines have **never been compiled with MSVC or on macOS** (U); upstream builds with warnings as errors, we would set `D2D_WERROR=OFF` first.
3. Say plainly what the socket is. Upstream's doc says "Never enable in shipped builds" because there is no authentication (V fork `docs/control_channel.md`). In the app the socket is the product's spine, so: private directory (0700, per-user on Windows), only the flags the product needs, no lab verbs, and the fork README states the trust model (any process of the same user can drive the game).
4. Harden or relabel the two "SPIKE" flags, since they move stash gold.
5. Keep the socket path short: both sides refuse a path longer than `sun_path` (V `devctl.cpp` size check); a deep Windows profile path would hit it.

What the fork has to carry is unchanged by packaging; what packaging adds is three build targets for every rebase. Rebase branches dated 13, 14, 15, 17, 28 and 30 November exist (V `git branch`), and upstream published five releases between 17 and 26 November (V `gh release list`).

## 6. Interface plan (needs only)

Modes, all the same launcher binary:
- **Desktop**: start, run the first-run wizard if needed, start the engine and the bot, open the watch page. Phase 1 opens the default browser; phase 4 is the Electron viewer in "local mode" (it starts the launcher, waits for health, loads the loopback page).
- **Headless**: `run` with a listen address, for a home server; replaces the container for people who do not want Docker (a service unit is optional).
- **Commands**: `status`, `start`, `stop`, `update`, `report`, `doctor`. All exist today as the pack's `./didle` script and `d2doctor` (V friend pack README).

Needs list:
1. First run: welcome, go-ahead, game files, hero, access, start (six screens built, S `docs/onboarding-slice-a.md`); add install detection and "change game folder later".
2. Local access: bind loopback by default and log the owner in through the URL the app opens; passcode and origin rule only when the user turns on LAN access. Today the origin must be typed into an env variable (V container README).
3. Ports: pick free ports and write them to a state file the viewer reads; fixed 8891 / 8892 will collide on desktops.
4. Tray or menu: state (starting, playing, paused, stopped, update ready), open, pause, quit. Quit must save and exit the hero (today up to 45 s grace, S container README).
5. Video: tap, headless engine (SDL dummy driver). Offering the real d2d window instead is a user decision (D4).
6. Logs and a scrubbed report bundle (exists, `./didle report`).
7. Update banner and release notes (exists for the bot; check-only in the viewer).
8. Start with the system, optional.
9. A "from source" page: where the two sources are and how to rebuild.

## 7. Offline, updates, saves, instances, recovery

- **Offline**: play needs no network (S: the container smoke ran with `--network none`, `docs/d2d-container/README.md`; V: the engine binary links no network library beyond libc, `ldd`). The only calls a stand-alone app would make: the update check against our signed feed (can be turned off) and the optional patch fetch. d2d's LAN verbs (`--join`, `--host`, `--connect`, V fork `main.cpp`) are never passed.
- **Updates**: the signed manifest, Ed25519 keys, revocation list, per-part tarballs (`bin`, `d2d`, `data`) and the boot shim with rollback exist (V `docs/self-update-release.md`, `cmd/didleboot`), Linux amd64 only. Needed: per-OS and per-arch asset names, replace-on-restart on Windows (a running exe cannot be overwritten), the shim's role moved into the launcher, `compat.d2d_ctl` kept as the bot-to-engine version gate. Never drilled against real GitHub (S same doc).
- **Saves**: standard `.d2s` files written by d2d (V README, smoke result). Put everything under one per-user data root: `$XDG_DATA_HOME/didle` (the resolver exists as `internal/paths.FromEnv`), `%LOCALAPPDATA%\didle`, `~/Library/Application Support/didle`. Pin d2d's own folder inside it with `D2D_USER_DIR` (added upstream with #488, V PR text) so the app never reads or writes a player's own d2d or Diablo II saves. Backups: atomic save (merged), snapshot rotation under `instances/<id>/saves-backup/` (V `paths.go`). Add export and import of a hero as a file.
- **Multi-instance**: today one container = one d2d = one hero. Stand-alone: one active hero per data root, guarded by a single-instance lock; several heroes through Character Select (built, S `docs/charselect.md`). Parallel heroes later are N engine children at roughly one core and up to 3 GB each (U as a budget; it is the container limit used today).
- **Crash recovery**, existing: `--supervise` restarts the bot with backoff (V `docs/knobs.md`), `d2denv.Proc` restarts d2d and removes a stale socket (V), the heap guard `bot.heapLimitMB` exits for a restart (V knobs), update rollback (V `didleboot`). Missing without a container: (a) orphan control, the engine must die with the launcher (process group or parent-death signal on Linux, a Job Object on Windows, a watchdog on macOS; `internal/launch` has Linux reaping code from the Wine era); (b) a memory ceiling for d2d, since `--memory 3g` is gone: an RSS watchdog that recycles the engine at a safe spot; (c) a single-instance lock; (d) a clean-shutdown hook for logout and sleep.

## 8. Migration plan

Estimates are working days of one implementation agent plus review, offline and scripted proof (ADR 0031). They are estimates (U).

| Phase | What | Proof | Days |
|---|---|---|---|
| 0 | Decisions D1 to D10; an ADR that amends ADR 0001 and replaces the never-landed draft of section 0.1 (coordinator) | recorded | 0.5 |
| 1 | **First slice: Linux portable folder.** One Go command does what `entrypoint.sh` and `didleboot` do (data root, wizard, tap, bot, engine child, stop order, browser open); bundle = Go binaries + fork `d2d` + its four libraries + `licenses/` + `SOURCE.txt`; game folder by path with the existing check | on two clean distro images with no Docker: unpack, start with a game folder, wizard by script, hero in town, 20 minute health run as in the 0.1.3 drill, stop saves; `--network none` equivalent | 4 to 6 |
| 2 | The image uses the same command (shell entrypoint retired); sandboxes unchanged otherwise | existing image tests and one canary | 2 |
| 3 | Fork: public release tag, three-OS CI, `--list-installs`, socket trust text, SPIKE flags | CI artifacts, fork tests on each OS | 4 to 7 |
| 4 | Windows: path and process fixes (section 1.2), Job Object, socket path, installer + portable zip | scripted run in a Windows VM: install, wizard, 20 minutes, quit saves | 6 to 10 |
| 5 | macOS: `.app` in a dmg with the launcher and engine inside, ad-hoc signature as the viewer has today | headless smoke on the lab Mac; a real desktop look is taste only | 4 to 6 |
| 6 | One window: Electron local mode, tray, quit-saves | smoke under a virtual display with a fake and a real core | 4 to 6 |
| 7 | Ingestion: detection list, ISO import, patch fix path | fake-machine tests, one real folder per OS | 4 to 7 |
| 8 | Updates on every OS; retire the Docker friend pack | update and rollback drill per OS | 4 to 6 |

First slice to a Linux app a friend can run without Docker: about one week. Everything: about 33 to 50 days. The earlier review put the Linux, Windows and macOS packagings at 70 to 110 agent-hours (S its section 7); the larger number here adds the fork CI, ingestion, the one-window shell and updates on every OS.

Smallest slice that proves the idea, and why it is small: the lab already plays natively without a container, so slice 1 proves only what is new: a relocatable bundle that starts on a machine that has never seen our tools.

### Risks, ranked

1. **Fork upkeep times three.** A 10.8 k line patch set on an upstream that releases every few days, now built on three OS, two of them never tried. Mitigation: CI in the fork from day one, `D2D_WERROR=OFF`, keep offering F2, F3, F8, F9 upstream so the fork shrinks.
2. **Distribution duties.** A public binary means exact source for every binary on every OS, complete third-party notices, the Freepik and reviewer questions, Blizzard's names and the bot clause. A miss here is the kind that gets a project taken down.
3. **Unsigned bot plus child process on Windows and macOS.** SmartScreen, Gatekeeper and antivirus heuristics; the user decided unsigned for the viewer beta (S `docs/desktop-electron.md`), and an engine that is driven over a socket looks worse than a viewer.
4. **Machine variety without the container.** glibc floor 2.38 (V), audio and video dummy drivers, long or odd paths, the socket path limit.
5. **Long-run stability without limits.** Engine memory growth and no cgroup ceiling; needs the watchdog of section 7.
6. **Two start paths drifting** (image and native) if phase 2 is skipped.
7. **The unauthenticated socket** on a shared desktop account.

### Decisions for the user

| # | Decision | Recommendation |
|---|---|---|
| D1 | Architecture: bundle with the engine as a child process, or embed | Bundle with a child process (option A) |
| D2 | OS order, and whether "Linux-only targets for now" (drafted answer of 2026-11-10, section 0.1) is lifted | Lift it; Linux, then Windows, then macOS |
| D3 | Does the container stay | Yes, for sandboxes and home servers, built from the same launcher; the Docker friend pack is retired at phase 8 |
| D4 | Engine window | Headless with the video tap by default; the real window later, if wanted |
| D5 | May the app fetch `LODPatch_114d.exe` from Blizzard's own server on an explicit button, hash-pinned | Yes, opt-in button only; otherwise tell the user to download it. It is the only non-update network call |
| D6 | Publish the current fork line and add three-OS release CI in the public fork (a GitHub action, needs your go) | Yes; nothing can ship without it |
| D7 | Code signing | Unsigned for the friends beta with written "how to continue" steps; revisit before a public release |
| D8 | One window: Electron shell in phase 6, or stay in the browser | Electron, reusing the built viewer; browser stays as the fallback |
| D9 | Local access default | Loopback only, logged in by the app; passcode only when LAN access is switched on |
| D10 | Who reviews GPL compliance before the first public binary (open since ADR 0003) | Name one, or waive in writing |

## 9. Not verified, and dead ends

- Nothing was run on Windows or macOS; the Go cross-compile and upstream's CI are the only evidence there.
- The fork has never been built by MSVC or Apple Clang (U). Upstream on those compilers is V only through its own CI and releases.
- Sizes after stripping and compression, and the Electron total, are estimates.
- Blizzard's download page for classic keys was not readable without a login (U).
- Not looked at: Flatpak sandbox rules against reading a game folder outside the sandbox (upstream's packaging plan names this limit, V `docs/design/linux-packaging-plan.md`), ARM builds, the Steam Deck.
- Dead end: using upstream's official release binary instead of the fork. It lacks every verb in section 5's "fork only" rows.
