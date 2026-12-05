# Tray menu model: `didle tray model --json`

> status: current (cards linuxtray and trayquit, 2026-12-05). Card trayquit changed the last row (Quit d.idle stops d.idle, then the tray leaves), added the `busy` icon and the pending state. One Go place (`cmd/didlebundle/tray_model.go`, function `buildModel`) decides what every tray shows. The Windows tray and the Linux tray call it in process; a macOS agent (or any other front end) runs the command and draws what it gets. Verified (V): the tests in `tray_model_test.go` (rows per platform, enabled flags per status, JSON). Not verified on any desktop (U).

## Command

`didle [--data DIR] tray model [--json]` reads the status files (the same as `didle status --json`) and `didle autostart status`, prints the model and exits 0. It never starts or stops anything and prints no token. Without `--json` it prints a short text form. Run it again every 2 seconds to refresh; it is cheap (file reads).

## Schema 1

```json
{
  "schema": 1,
  "goos": "linux",
  "persistent": true,
  "state": {"level": "running", "icon": "ok", "status": "Active", "tooltip": "d.idle: running"},
  "items": [
    {"id": "status", "label": "Running, up 3h 12m", "enabled": false},
    {"id": "sep1", "type": "separator", "enabled": false},
    {"id": "start", "label": "Start d.idle", "enabled": false, "action": {"argv": ["--background"]}},
    {"id": "stop", "label": "Stop d.idle (saves the hero first)", "enabled": true, "action": {"argv": ["stop"]}},
    {"id": "open", "label": "Open the dashboard", "enabled": true, "action": {"argv": ["open"]}},
    {"id": "logs", "label": "Open the logs folder", "enabled": true, "action": {"open_path": "logs"}},
    {"id": "sep2", "type": "separator", "enabled": false},
    {"id": "autostart", "label": "Start at login", "type": "check", "enabled": true, "checked": false, "action": {"argv": ["autostart", "on"]}},
    {"id": "quit", "label": "Quit d.idle", "enabled": true, "action": {"argv": ["stop"], "then": "exit"}}
  ],
  "activate": {"argv": ["open"]}
}
```

- `goos`: the platform the model was built for. `persistent`: always true; the tray stays when d.idle stops (so Start can be used) and ends on Quit d.idle (after the stop), on `didle tray off` and at logoff.
- `state.level`: a status level of `didle status --json` (`stopped starting running game needs-attention update-ready unresponsive stopping crashed`). `state.icon`: `idle` (stopped: dimmed), `busy` (starting or stopping: dimmed with a small dot), `ok`, `attention` or `error` (a front end maps each to its own icon; the Linux tray draws the app icon with a coloured dot). `state.status`: StatusNotifierItem words `Active`, `Passive`, `NeedsAttention` (macOS may ignore it). `state.tooltip`: one line, at most 127 characters, never the token.
- `items`: in order. `type` is absent (a button), `separator` or `check`. `enabled` false means drawn grey. `hidden: true` means do not draw it on this platform (Start at login when autostart cannot be read). `checked` is the state of a check row; its action already names the NEXT state (`autostart on` when unchecked).
- Row ids are stable: `status`, `start`, `stop`, `open`, `logs`, `autostart`, `quit`, `sep1`, `sep2`. New rows get new ids; a front end ignores ids it does not know.
- `action`, exactly one field:
  - `argv`: run `didle --data <DIR> <argv...>` and ignore its output; the exit code does not matter to the menu. `["--background"]` starts d.idle without a console and without a browser (what autostart runs). `["stop"]` asks the launcher for its ordered stop, which saves the hero first, and waits up to about a minute: run it detached. `["open"]` opens the dashboard with the token in the browser.
  - `open_path`: a folder relative to the data folder, opened in the file manager (`xdg-open`, `open`, Explorer).
  - `then`: next to `argv`. `exit` means: after the command has finished and d.idle is stopped, end the tray. The Quit row is `stop` then `exit`. The front end waits a bounded time (15 s); if d.idle is still up it stays and shows the status line "Could not stop d.idle. Open the logs folder" (no terminal instructions). With nothing running it leaves at once.
  - `local`: `quit` ends the tray process only. The model no longer emits it; a front end may still honour it.
- `activate`: what a left click does; absent when nothing runs (then the click does nothing).

Labels are the policy: the last row says "Quit d.idle" on every platform. A quiet way to only hide the icon is `didle tray off` (or Settings). Hero level is not in the status files (`hero` is a state word such as `stall` or `death`), so the status line shows the state, not a level.

## Pending state and refresh

After the owner clicks Start, Stop or Quit the tray says so at once and reads the state fast: `Starting...` or `Stopping...` in the status line, the `busy` icon, Start, Stop and Open off (Quit and the logs row stay on), then a re-read every 500 ms until the status reaches the wanted state, at most 30 s (code `tray_transition.go`; Windows and Linux do it in process). The launcher's own `starting` and `stopping` levels already read the same way. An outside front end passes what it asked for: `didle tray model --json --pending start|stop` returns the model with the pending look, or the plain model with `"settled": true` once the state is reached (the front end then drops its flag). The menu is also re-read when it opens (Mac `menuWillOpen`, Windows right click, dbusmenu `AboutToShow`).

## Rules for a front end

1. Re-read the model on every poll and when the menu opens; rebuild the menu only if it changed.
2. Never decide a label, a flag or an action yourself.
3. Never print or log the dashboard token; the model has none. `open` is the only way a front end gets the browser to the dashboard.
