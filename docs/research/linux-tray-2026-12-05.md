# Linux tray icon over a stdlib D-Bus client (card linuxtray, 2026-12-05)

> status: built, tested offline, NOT run on a real desktop. Owner request 2026-12-05: a tray icon to start and stop d.idle on Linux and Mac; Windows joined later the same day. Tags: V = verified (how), U = unverified.

## What was built

| Piece | Where | State |
|---|---|---|
| D-Bus wire format (little endian out, both in; basic types, arrays, structs, variants, dict entries, signatures, alignment), message codec | `internal/dbusmini/wire.go`, `msg.go` | V: golden bytes from the specification's alignment rules, round trips, garbage rejected (`wire_test.go`) |
| EXTERNAL handshake with the uid, Hello, calls, replies, errors, signals, name requests, exported objects with Properties and Introspectable and Peer | `internal/dbusmini/conn.go`, `introspect.go` | V: against an in-process fake bus (`fakebus`), and against a real `dbus-daemon` on a private socket (`sni/realbus_test.go`, skipped when there is none) |
| StatusNotifierItem, registration with `org.kde.StatusNotifierWatcher` (again when the watcher appears or comes back), `com.canonical.dbusmenu` (GetLayout, GetGroupProperties, GetProperty, Event, EventGroup, AboutToShow, LayoutUpdated) | `internal/dbusmini/sni` | V: fake watcher and fake menu client (`sni_test.go`); V: the real daemon accepted the bytes and `busctl` (an independent client) read the properties and the layout |
| Icon: the app icon (copy of `assets/branding/final/icon-512.png`, 4 KB) scaled to 22 and 44 px in code with `image/png` and a box filter; idle is grey and dim, attention gets an orange dot, error a red dot; a monochrome variant exists (`Config.Mono`, not switched on) | `sni/icon.go` | V: sizes and non-empty pixels, the kinds differ (`TestItemProperties`, `TestIconKindsDiffer`); U: how it looks in a real panel |
| The menu model, one Go place | `cmd/didlebundle/tray_model.go`, schema `docs/tray-model.md` | V: `tray_model_test.go` (rows per GOOS, enabled flags per status, JSON) |
| The Linux tray process: silent without display or bus, one per data folder (`data/tray.lock`), stays when d.idle stops, Quit ends only the tray | `cmd/didlebundle/tray_linux.go` | V: `tray_linux_test.go` runs the whole thing against the fake bus: registers, menu rows, clicks run Stop, Open logs, Start at login (really writes the autostart entry), a second tray yields, Quit ends it. V by hand: the built binary on a private `dbus-daemon`, `busctl` read Status, ToolTip and the layout; a second `tray run` and a run with no display both exit 0 and print nothing |
| Launcher starts it | `main.go` via `trayWanted` | V: DISPLAY or WAYLAND_DISPLAY plus a session bus, else nothing (`TestGraphicalSessionAndWanted`) |
| Windows renders the same model | `tray_windows.go` | U: cross-compiled and vetted only; adds Start, Start at login (a check mark, reads `didle autostart`, which IS implemented on Windows through the Run key), keeps the old rows, icons, tooltip and opt-out; persistent now. The owner's checklist item 3 in `docs/standalone-bundle.md` covers it |

## Decisions

- No second tray policy: the model decides labels, flags and actions; a click runs `didle --data DIR <argv>` in process through `run`, the same code path as the command line.
- The Windows tray is persistent too (coordinator, 2026-12-05): it stays after Stop so Start works; one tray per data folder (`tray.lock`); it ends on Hide, `didle tray off` (checked every poll) and WM_ENDSESSION. U: not run on Windows.
- A tray that runs with a bus address that does not answer, or without a display, exits 0 silently (the headless worker host case).
- Without a StatusNotifierWatcher the item logs once to `data/logs/tray.log` after 5 s and retries every 5 s quietly. GNOME needs the AppIndicator extension (U: not tried); KDE Plasma has the watcher built in.
- Hero name and level are not in `didle status --json` (`hero` is a state word), so the status line shows the state and uptime only.
- The macOS agent branch `agent/mactray` had no commits when this was written; it should read `docs/tray-model.md` and run `didle tray model --json`.

## What a real check needs (owner hands, not done)

1. KDE Plasma session: `didle --background`, then the icon appears in the system tray within a few seconds; hover shows `d.idle: running`; left click opens the dashboard; right click shows the nine rows; Stop saves and the icon goes grey and stays; Start brings d.idle back; Start at login ticks and `~/.config/autostart/didle.desktop` appears; Quit tray icon removes the icon while `didle status` still says running.
2. GNOME with the AppIndicator extension: the same; without it nothing shows and `data/logs/tray.log` has one line about the watcher.
3. `didle tray off`, restart: no icon. `DIDLE_NO_TRAY=1`: no icon.
4. Dark and light panel: the icon is the colour app icon; if it is hard to see, switch on `Config.Mono`.
5. Windows: item 3 of the Windows checklist.
