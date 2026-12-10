# The macOS menu bar icon (2026-12-05)

> status: current. Card `mactray`. Owner request 2026-12-05: "app works well on the Mac; it needs a tray icon to stop and start the process." Builds on [mac-installer-2026-12-04.md](mac-installer-2026-12-04.md) (d.idle.app) and the shared menu model [../tray-model.md](../tray-model.md) (card linuxtray). Tags V (observed on the Mac, probe: [../probes/mac-menubar-2026-12-05.md](../probes/mac-menubar-2026-12-05.md)), S, U.

> superseded in part (card trayquit, owner decision 2026-12-05): the last row is now "Quit d.idle": it stops d.idle (saves the hero first, same path as Stop), then the helper leaves; the old "Quit tray icon (d.idle keeps running)" is gone. The helper also shows Starting.../Stopping... and the dimmed/dotted icon states, and refreshes every 500 ms until the state settles. See docs/tray-model.md.

## Design (preferred shape: logic in Go, a dumb renderer in Swift)

The Go module is standard library only and cgo is not available, so a menu bar item (NSStatusItem) cannot be written in Go. It is a small separate helper in Swift (AppKit only, one file, no packages): `release/macos/menubar/main.swift`, compiled by `swiftc` into `d.idle.app/Contents/MacOS/d.idle-menubar`.

- Policy is in Go and unit tested: `didle tray model --json` (`buildModel`, `cmd/didlebundle/tray_model.go`, one model for Windows, Linux and macOS, schema in `docs/tray-model.md`). Labels, enabled flags, the check state of Start at login, the icon level, what a left click does, and each row's action are decided there. No second schema was defined for the Mac.
- The helper renders that JSON every 3 seconds and when the menu opens, runs a row's action (`didle --data DIR <argv>`, or opens the logs folder, or quits itself) and does nothing else. It reads no status file and no token; there is no new IPC: it talks to d.idle only through `didle tray model`, `didle tray status` (the opt-out) and the CLI actions that exist (`--background`, `stop`, `open`, `autostart on|off`).
- Menu (labels come from the model): status line (Running / Not running / Needs attention, uptime), Start d.idle, Stop d.idle (saves the hero first), Open the dashboard, Open the logs folder, Start at login (check row, off by default, reflects `didle autostart status`), Quit tray icon (d.idle keeps running). Start is enabled only when stopped; Stop and Open only when running. Quit never stops d.idle; Stop is the only way. The Windows tray's "Settings page" shortcut does not exist (the Windows tray has none either).
- Left click runs the model's `activate` (the dashboard) when d.idle runs; a right click, control-click, or a left click while stopped shows the menu.
- Hero name and level: `status --json` has neither (only the hero state word), so the line shows the state and uptime.
- Icon: a monochrome "d" drawn by the helper at runtime (no image files; the repo's icon-512.png is a coloured full-size app icon and does not work as a template glyph, so no conversion was made). Template image (the menu bar tints it); dimmed when idle; for attention (orange) and error (red) a non-template image with a coloured dot.
- Start with no game folder and hero yet: `--background` exits 64; the helper then opens the first-run page (`didle --setup --open`), as a double-click on the app does.

## Lifecycle

- The Go launcher `cmd/didleapp` writes the helper's path to `<support>/menubar-path` on every start and, on a double-click (no arguments), starts the helper (detached) before anything else: the icon is there while d.idle is stopped.
- The working copy's `didle` also starts the helper when it runs (`StartTray`, `trayWanted` true on macOS) by reading that path file (or `DIDLE_MENUBAR`): so a login start by `didle autostart` (a LaunchAgent that runs the working copy, not the app) gets its icon too. `didle tray on` starts it at once on macOS.
- Single instance: the helper takes a non-blocking `flock` on `<support>/menubar.lock` and exits at once if it is held (a second launch, or both starters racing, leave one icon). A second app launch still just opens the dashboard.
- Opt-out: the settings key `tray` (`didle tray off`) and `DIDLE_NO_TRAY` (the launcher does not start it; a running helper ends within a poll when `didle tray status` says "tray icon off").
- "Quit tray icon" ends only the helper. It comes back at the next app double-click or d.idle start unless the tray is off.

## Build, signing

`tools/macapp.sh` compiles the helper (`swiftc -O -swift-version 5`, or takes `--menubar BIN`), copies it to `Contents/MacOS/d.idle-menubar`, and signs it inside-out before the launcher and the app (hardened runtime, timestamp, identifier `app.didle.app.menubar`, no entitlements). The CI job `mac-sign` compiles the helper in the step before `macapp.sh` (swiftc ships on macOS runners). Checked by `tools/macapp_test.sh` (dry run: order, hardened runtime, swiftc step), YAML parse and `bash -n`; the job itself is off and was not run.

## Tests

Go: `cmd/didlebundle` (model rows and flags, `tray on` and the launcher start on macOS, opt-out), `cmd/didleapp` (helper path record). The Swift file has no unit test; `DIDLE_MENUBAR_TRACE=FILE` makes it append what the item looks like (window frame, visible, rows) and read `FILE.click` as a click on a row id, for drills without Accessibility permission.

## Not covered

Pixel look of the icon in light and dark (no screen capture permission on the Mac), a real mouse click, a login start, notarization (owner step: `~/macapp-work/notarize-app2.sh`, see the probe).
