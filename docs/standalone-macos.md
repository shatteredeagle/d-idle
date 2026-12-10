# macOS: the Go side of the stand-alone bundle (milestone M1)

> status: current (card macgo, TASK-1588, 2026-12-03; signing and the dmg updated by card macdmg, 2026-12-07: see "Release: signed, notarized, dmg" below). Offline work only: NOTHING here has run on a Mac. Tags: V = tested offline in this repo (test named), S = from Apple's public manuals as I know them, no page fetched, U = unverified, needs a Mac. Source plan: `docs/research/macos-bundle-2026-12-03.md` (branch agent/macresearch). Engine side (fork build, dylibs, pins) is not part of this card.

## What exists

| Piece | Where | Tag |
|---|---|---|
| Orphan sweep on macOS: `ps -axww -o pid=,lstart=,comm=` (path and start time) plus `ps -axwwE -o pid=,command=` (command and environment, own processes only); same identity rule as Linux (program d2bot/d2dview/d2d, file inside the bundle, `DIDLE_DATA` equal to this data folder, start time re-checked before each signal); SIGTERM then SIGKILL | `cmd/didlebundle/orphans_ps.go` (parsing, untagged), `orphans_darwin.go` (runs ps) | parsing V (`orphans_ps_test.go`); that `ps -E` prints the environment of own processes and `comm` is the full path: S, U |
| Process groups: each child of the launcher leads its own group, so `killTree` ends supervisor, worker and d2d together and a terminal Ctrl+C does not reach the tap early; d2d under the bot also gets its own group | `cmd/didlebundle/proc_other.go`, `internal/d2denv/procattr_darwin.go` | builds on darwin (V vet); behaviour U |
| Bot parent watch (no Pdeathsig on macOS): the launcher sets `DIDLE_PARENT_WATCH=2s` for the bot on darwin only; when the parent pid changes (launchd adopts an orphan) the bot sends itself SIGTERM, the normal save-and-quit path | `internal/d2denv/parentwatch.go`, `cmd/d2bot/parentwatch.go`, `cmd/didlebundle/parentenv_*.go`, `plan.go` | fake-clock test V (`parentwatch_test.go`); launchd re-parenting to pid 1: S, U |
| Tap parent watch (`D2DVIEW_PARENT_GRACE`, design of orphanfix): enabled on darwin | `cmd/d2dview/parentwatch_darwin.go` | U |
| Frame feed path: `d2dview -feed auto` picks `/dev/shm/d2dview/frames.ring` on Linux and `<TempDir>/d2dview-<uid>/frames.ring` elsewhere (macOS has no `/dev/shm`) | `cmd/d2dview/feedpath.go` | path rule V (`feedpath_test.go`); mmap speed on APFS U. Nothing in the launcher passes `-feed` yet, so the viewer feed stays on screenshots until a slice wires it |
| Autostart: `didle autostart on|off|status` writes `~/Library/LaunchAgents/app.didle.launcher.plist` (argv array, `RunAtLoad`, Aqua sessions only). launchd reads that folder at login; didle never runs `launchctl` | `cmd/didlebundle/autostart_launchagent.go` | plist text, round trip, on/off/status V (`autostart_launchagent_test.go`); that login starts it: S, U |
| Desktop notices: `osascript` with the text as script arguments (`on run argv`), never spliced into the script | `cmd/didlebundle/notify.go` (`osascriptArgs`) | argument building V (`notify_darwin_test.go`); the banner appearing (and the Notification Center permission prompt for Script Editor/osascript): U |
| Game folder candidates on a Mac: `/Applications/Diablo II`, `~/Applications`, `~/Games`, `~/Diablo II`, `/Volumes/*/Diablo II`, Whisky and CrossOver bottles; Desktop, Documents and Downloads are not probed (privacy prompts) | `cmd/didlebundle/wizard.go` | V (`wizard_darwin_test.go`); real layouts of those wrappers S, U |

## Not done here

- No tray on macOS (a Go tray needs a Swift/ObjC helper; decision in M10 of the research doc). Notices, `didle status` and the dashboard are the controls.
- No RSS/CPU sampler for the watchdog on macOS (`sampler_other.go` returns nil there): follow-up with `ps -o rss=`.
- No `DYLD_*` handling (the Mach-O check and the signing are in the release workflow, see "Release: signed, notarized, dmg") (the library path variable stays the Linux one; dylibs should use `@rpath`).
- No folder-picker (`osascript choose folder`), no case-sensitive-volume test.
- Orphan d2d after `kill -9` of the BOT itself: macOS has no Pdeathsig, so only the next-start sweep (and `didle stop`/`status`) catches it. U.

## Cross-vet (all must stay green)

```
go vet ./cmd/didlebundle ./cmd/d2bot ./cmd/d2dview ./internal/d2denv
GOOS=windows go vet ./cmd/didlebundle ./cmd/d2bot ./cmd/d2dview ./internal/d2denv
GOOS=darwin GOARCH=arm64 go vet ./cmd/didlebundle ./cmd/d2bot ./cmd/d2dview ./internal/d2denv
```

## Test steps for a Mac (U until someone runs them)

1. `didle autostart on`, then `plutil -lint ~/Library/LaunchAgents/app.didle.launcher.plist`, log out and in: a hidden didle should start. `didle autostart off` removes the file.
2. `didle notify test`: a banner appears; the first time macOS may ask to allow notifications.
3. Start the bundle, `kill -9` the launcher: within seconds the bot should stop (parent watch) and the tap after its grace; `ps -axwwE | grep DIDLE_DATA` must list nothing of ours afterwards, else `didle status` shows the orphans and `didle stop` ends them.
4. `d2dview -feed auto`: the ring file appears under the temp folder.

## Release: signed, notarized, dmg (card macdmg, 2026-12-07)

Since 0.1.5 the release workflow `.github/workflows/didle-release.yml` signs the macOS bundle with a Developer ID Application certificate (hardened runtime, timestamp) and notarizes it in CI (job `mac-sign`, `tools/macsign.sh`; docs/research/macos-signing-2026-12-04.md). Apple silicon (arm64) only, macOS 15 or newer.

Two macOS files ship with a release that has the macOS jobs on:
- `didle-<version>-darwin-arm64.tar.gz`: the signed and notarized portable folder; the updater's darwin/arm64 asset in `MANIFEST.json`.
- `d.idle-<version>.dmg`: the installer (`d.idle.app` plus an Applications link), signed, notarized and stapled (`tools/macapp.sh`; docs/research/mac-installer-2026-12-04.md). A download for people only: it is listed in `SHA256SUMS` and attached to the draft by the workflow, but it is NOT a manifest asset, so the signed manifest does not change because of it.

The draft holds exactly 6 files without macOS, 7 with the tar.gz, 8 with the tar.gz and the dmg (`tools/didle-release-files.sh`, test `tools/didle-release-files_test.sh`). The dmg attachment has not run on a real tag yet (U until the first dry run on a throwaway tag).

## Deploy to a Mac mini (card macdeploy, 2026-12-04)

> status: partly historical. It describes the ad hoc signed test archive from `didle-mac-bundle.yml`; release archives are Developer ID signed and notarized (section above).

> Tags: V = done on the worker host this run, U = unverified (needs a Mac). Nothing below has run on a Mac yet.

The bundle is `didle-<version>-darwin-arm64.tar.gz`: arm64 only, minimum macOS 15.0. The test build from `didle-mac-bundle.yml` carries ad hoc signatures only; a release archive (0.1.5 on) is Developer ID signed and notarized, and most people install from the dmg instead.

**Get the tarball.** Run the workflow `didle-mac-bundle.yml` (workflow_dispatch, no tag, no release; it needs the workflow on the default branch): `gh workflow run didle-mac-bundle.yml -R <owner>/<repo>`, then `gh run download <run id> -n didle-mac -D <dir>`. The same steps as the release workflow's `mac` job, so the release path later yields the same archive.

**Copy and unpack** (from the worker host or any machine with ssh access; the Mac needs System Settings, General, Sharing, Remote Login on):

```
DEPLOY_HOST=user@host tools/macdeploy.sh --dry-run didle-X.Y.Z-darwin-arm64.tar.gz   # prints the plan
DEPLOY_HOST=user@host tools/macdeploy.sh didle-X.Y.Z-darwin-arm64.tar.gz             # scp, unpack to ~/didle-X.Y.Z, xattr -dr com.apple.quarantine
```

**On the Mac, by hand.** Put the Diablo II 1.14d game folder on the Mac (it is never in the bundle), then `~/didle-X.Y.Z/didle --terminal` for the first run (or `--setup`), `~/didle-X.Y.Z/didle --background`, `~/didle-X.Y.Z/didle status`, `didle stop`. For an overnight soak run `tools/macsoak.sh --bundle ~/didle-X.Y.Z --game <folder> --name <hero> --class <class> --hours 8` (add `--effcfg-bin <effcfg built from the tag commit> --bundle-sha256 <tarball sha>` to bind the effective config hash, criterion 9; samples `status --json` every 10 minutes; `--dry-run` shows the plan).

**Check by hand:**
1. Gatekeeper: a release archive or the dmg is notarized and opens normally. Only an ad hoc test build makes Finder say the developer cannot be verified; the `xattr -dr com.apple.quarantine` the script runs avoids it, otherwise right-click, Open, or System Settings, Privacy and Security, Open Anyway.
2. Remote Login is on, and the ssh user can write to its home folder.
3. Firewall: macOS may ask whether `d2d` or `didle` may accept incoming connections (the dashboard listens on loopback by default, U); answer Allow only if you want other machines to reach it.
4. Notifications: the first `didle notify test` may ask for permission.
5. Screen recording or accessibility prompts do not apply (the bot reads the engine, not the screen, U).

**Unverified (U):** that d2d and the three dylibs start on a real Mac (the fork's own CI ran `d2d --help` only); the M1 and M4 machines; the whole list in "Test steps for a Mac" above; `didle autostart`; the soak itself; the 0.1.x updater offering this archive (the shared manifest may carry a darwin asset, old clients ignore it).
