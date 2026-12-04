# macOS: the Go side of the stand-alone bundle (milestone M1)

> status: current (card macgo, TASK-1588, 2026-12-03). Offline work only: NOTHING here has run on a Mac. Tags: V = tested offline in this repo (test named), S = from Apple's public manuals as I know them, no page fetched, U = unverified, needs a Mac. Source plan: `docs/research/macos-bundle-2026-12-03.md` (branch agent/macresearch). Engine side (fork build, dylibs, pins) is not part of this card.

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
- No Mach-O library check, no signing, no `DYLD_*` handling (the library path variable stays the Linux one; dylibs should use `@rpath`).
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
