# Tray menu model: `didle tray model --json`

> status: current (card linuxtray, 2026-12-05). One Go place (`cmd/didlebundle/tray_model.go`, function `buildModel`) decides what every tray shows. The Windows tray and the Linux tray call it in process; a macOS agent (or any other front end) runs the command and draws what it gets. Verified (V): the tests in `tray_model_test.go` (rows per platform, enabled flags per status, JSON). Not verified on any desktop (U).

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
    {"id": "quit", "label": "Quit tray icon (d.idle keeps running)", "enabled": true, "action": {"local": "quit"}}
  ],
  "activate": {"argv": ["open"]}
}
```

- `goos`: the platform the model was built for. `persistent`: the tray should stay when d.idle stops (so Start can be used); false on Windows, whose tray ends two polls after the launcher is gone.
- `state.level`: a status level of `didle status --json` (`stopped starting running game needs-attention update-ready unresponsive stopping crashed`). `state.icon`: `idle`, `ok`, `attention` or `error` (a front end maps each to its own icon; the Linux tray draws the app icon with a coloured dot). `state.status`: StatusNotifierItem words `Active`, `Passive`, `NeedsAttention` (macOS may ignore it). `state.tooltip`: one line, at most 127 characters, never the token.
- `items`: in order. `type` is absent (a button), `separator` or `check`. `enabled` false means drawn grey. `hidden: true` means do not draw it on this platform (Start at login when autostart cannot be read). `checked` is the state of a check row; its action already names the NEXT state (`autostart on` when unchecked).
- Row ids are stable: `status`, `start`, `stop`, `open`, `logs`, `autostart`, `quit`, `sep1`, `sep2`. New rows get new ids; a front end ignores ids it does not know.
- `action`, exactly one field:
  - `argv`: run `didle --data <DIR> <argv...>` and ignore its output; the exit code does not matter to the menu. `["--background"]` starts d.idle without a console and without a browser (what autostart runs). `["stop"]` asks the launcher for its ordered stop, which saves the hero first, and waits up to about a minute: run it detached. `["open"]` opens the dashboard with the token in the browser.
  - `open_path`: a folder relative to the data folder, opened in the file manager (`xdg-open`, `open`, Explorer).
  - `local`: `quit` ends the tray process only. d.idle keeps running; that is why the label says so.
- `activate`: what a left click does; absent when nothing runs (then the click does nothing).

Labels are the policy: the Windows row says "Hide this icon (d.idle keeps running)", every other platform "Quit tray icon (d.idle keeps running)". Hero level is not in the status files (`hero` is a state word such as `stall` or `death`), so the status line shows the state, not a level.

## Rules for a front end

1. Re-read the model on every poll and when the menu opens; rebuild the menu only if it changed.
2. Never decide a label, a flag or an action yourself.
3. Never print or log the dashboard token; the model has none. `open` is the only way a front end gets the browser to the dashboard.
