# Probe: macOS notices from the d.idle helper (2026-12-05)

> status: current. Card `macnotify`; design [../research/mac-notifications-2026-12-05.md](../research/mac-notifications-2026-12-05.md). Mac mini (M4, macOS 27.0.1). The app was built by `tools/macapp.sh` with the Developer ID identity in the GUI session (`open -a Terminal x.command`), not notarized, in a scratch folder; the helper ran with a scratch support folder and data folder; the owner's real folders and notification settings were not touched. Tags V (observed) or U.

| Step | Result |
|---|---|
| Old path is Script Editor | V. In the Mac's `usernoted` log the earlier `osascript` notices show as `app:"com.apple.ScriptEditor2"`, connection path `/usr/bin/osascript`. |
| App builds and verifies | V. `macapp.sh` compiled the new helper (Swift 6.4), `codesign --verify --deep --strict` valid, `CFBundleIdentifier` is `app.didle.app`. |
| `didle notify test` with the helper known | V. Printed "test notification sent"; a file `notices/<time>-<id>.json` appeared with mode `-rw-------`; the helper took it away within a second (folder empty after). |
| Helper acts as d.idle | V. The log shows `[app.didle.app] Requesting authorization` from the `d.idle-menubar` process. |
| Permission prompt | U. The request returned `UNErrorDomain Code=1` at once, with no prompt: the Mac's screen was locked (`CGSSessionScreenIsLocked` true), so macOS cannot show the prompt. The notice was dropped; the next one asks again. |
| Banner with d.idle name and icon, click opens the dashboard | U (needs the prompt answered). |

## What the owner does once

On the Mac, unlocked: `open -a Terminal ~/macapp-work/nd.command` (about 2 minutes). Click Allow on the macOS prompt for d.idle, wait for the banner (title d.idle, the d.idle icon), click it. The trace in `~/macapp-work/notifydrill/trace.txt` then shows `notice posted: ok` and `notice clicked`; `didle open` ends with 64 or 69 there because no bot runs in the drill, which is fine. Afterwards `rm -rf ~/macapp-work/notifydrill`.

The new app needs a new notarization run: `d.idle-menubar` and the bundled `didle` changed.
