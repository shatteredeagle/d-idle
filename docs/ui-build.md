# Building and measuring ui/ (the Flutter window)

> status: current (card uisdk, TASK-69108, first slice). Plan: [flutter-app-week-one-plan](research/flutter-app-week-one-plan-2026-12-11.md). Tags: V = run on the lab Mac this session.

`ui/` is the Flutter project `didle_ui` (own `pubspec.yaml` and `pubspec.lock`, no `.go` files, outside the Go module). It is a read-only client of the bot's local watch API. GUI work runs only on the lab Mac mini, never on the worker host, a desktop or a laptop.

## What the first slice does (V)
- `lib/data/client.dart`: `/api/config`, `/api/hero`, `/api/glance`, `/api/uptime`, SSE `/api/events` (`change`). `checkContract` accepts a server of the same major whose `contractMin` is at most the client's 1.2; anything else shows "Update needed" and no data.
- `lib/state/live_model.dart`: check contract, load, re-fetch 150 ms after each `change`, reconnect after 2 s, a quiet stream is re-read every 30 s.
- `lib/panels/hero_panel.dart`: hero status panel, placeholder art only (a class letter on a disc). No animation: an idle window draws no frames.
- `assets/tokens.json`: colours, spacing, radii, type sizes, motion durations as data; an unknown token is an error.
- Env: `D2_API` (default the watch port), `D2_TOKEN` (never argv), `SHOT_OUT` (write one PNG of the window with the app's own render tree, then exit).

## Commands (V, from the repo root)
- `ui/tools/mac.sh sync | check | build | fake-start | shot NAME.png | pull-shot NAME DEST | measure | fake-stop` (needs `~/.config/d2lab/labmac.env`; the shared SDK is the one the spike installed under the Mac's `maclab/flutterspike/flutter`, pinned in `ui/.flutter-version`).
- `check` = `flutter pub get --enforce-lockfile && dart format --set-exit-if-changed . && flutter analyze && flutter test`.
- Fake data source: the repo's fixture viewer `go run ./tools/uishots serve` (cross-built `GOOS=darwin GOARCH=arm64` into the Mac's `maclab/flutterslice1/bin/uishots`), behind `ui/tools/ssproxy.py` which adds the `change` event stream. Never a live game.
- Golden: `ui/test/goldens/<os>/hero_panel.png`, per OS (test font is Ahem, so it pins layout and colours, not glyphs). Regenerate with `flutter test --update-goldens test/hero_panel_golden_test.dart`.
- The tooling drives the Mac through `ssh` and `rsync` directly: `tools/labmac.sh` has no `ui` kind (kinds: run, bossarena, staged), so a `ui` kind in the ops repo is still to be requested.

## Gates (owner 2026-12-11)
Idle and unfocused CPU at most 10 percent, RSS at most 250 MB, release build, `ui/tools/measure.py` (exit 1 on a breach). Foreground active use is measured, never a gate. Numbers of the last run: see the card result.
