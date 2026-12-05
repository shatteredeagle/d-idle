# Probe: the macOS menu bar icon on the Mac (2026-12-05)

> status: current. Card `mactray`; design [../research/mac-menubar-2026-12-05.md](../research/mac-menubar-2026-12-05.md). Mac mini (M4, macOS 27.0.1). The app was built by `tools/macapp.sh` with the Developer ID identity (hardened runtime, no notarization: the notary profile is not readable from agent sessions), the 0.1.4 bundle copy with its `didle` replaced by this branch's build, launched in the GUI session through `open -n d.idle.app --env DIDLE_APP_SUPPORT=<scratch>` (the owner's real Application Support and `~/didle-0.1.4` were not touched; the owner's soaks kept running). Hero `Trayone` is a fresh character made by d2d in a scratch data folder; no writes to game state of any kind (writes after start: none). Tags V (observed) or U.

| Step | Result |
|---|---|
| `macapp.sh` with `swiftc` | V. The helper compiled by the script (Swift 6.4, `-swift-version 5`), signed `Identifier=app.didle.app.menubar`, `flags=0x10000(runtime)`, TeamIdentifier set, `codesign --verify --deep --strict` valid on the app. |
| Launch of the signed, unnotarized app through Launch Services in the GUI session | V. Started at once (no Gatekeeper hang this time). |
| Status item exists | V. With `DIDLE_MENUBAR_TRACE` the helper logged its own item window: frame (1377, 1050, 34 x 30) (top of a 1080-high screen), `isVisible` true, on a screen, template image true. Not seen by eye: `screencapture` of the menu bar failed ("could not create image from rect": no screen-recording permission) and `osascript` System Events waited on a permission prompt (killed; no prompt was answered). |
| Model rendering | V. Rows from `didle tray model --json` as drawn: status!, start, stop, open, logs, autostart, quit with the enabled flags of the status: stopped = start on, stop and open off; running = start off, stop and open on; needs-attention = icon attention (non-template, dot). The helper polled every 3 s. |
| Stop through the helper (click path) | V. `stop` row: status went stopping, then not running within 8 s; the icon stayed and showed idle, Start enabled. |
| Start through the helper | V. `start` row: running within 4 s (new pid); the 2-minute in-game check passed: d2d in game, 15 combat kills in the bot log, `needs attention` shown with the tooltip "needs you (2)" (as in the 0.1.4 probe). |
| Open the dashboard row | V. The stubbed `open` received the dashboard URL (with token, not logged here). |
| Second helper | V. A second helper process exits at once (flock); one remained. A second app launch with a running instance opened the dashboard and left one helper. |
| Quit tray icon | V. The `quit` row ended the helper; d.idle kept running (same pid). |
| `didle tray off` / `on` | V. A running helper ended within 5 s of `off`; `on` started one (via `<support>/menubar-path`). |
| Start at login row | V for the model: `autostart on` made the row checked, `off` unchecked (HOME pointed at a scratch folder; the real LaunchAgents folder untouched). U: a real login start. |
| Start with no hero | U (the helper opens `didle --setup --open` on exit 64; unit-less, not run). |
| Real mouse click, menu look, light/dark icon | U. The drill used `DIDLE_MENUBAR_TRACE=FILE`: the helper reads `FILE.click` as a click on a row id and runs the same code as a mouse click (the `chosen` function), because Accessibility permission is not given to agent sessions. |

## Environment finding (not this card)

d2d/launcher died twice with "d2bot exited: signal: broken pipe" about 20 s to 100 s after start while the Mac's data volume had only about 100 MB free (the lab's `maclab/runs` and `pg` folders hold about 18 GB; the owner's Trash 2.9 GB). A control run without the helper (`DIDLE_NO_TRAY=1`) died the same way, so it is not the helper; with 4.8 GB free (after a lab job ended) the same flow ran cleanly. A full data volume also made `codesign` fail with "internal error in Code Signing subsystem". Someone should clear that disk.

## Owner step: notarize the app with the menu bar icon

The script is on the Mac, not run: `bash ~/macapp-work/notarize-app2.sh` in the owner's own Terminal. It copies `~/sign-work/didle-0.1.4`, puts this branch's `didle` in it (kit in `~/macapp-work/kit2`), runs `macapp.sh --notarize --dmg` (compiles and signs the helper), staples, validates, and writes `~/macapp-work/notarize-result2.txt` (`status: DONE ...` or the failing step). Output: `~/macapp-work/notarized2/d.idle-0.1.4.dmg` (a mechanics artifact built from the 0.1.4 copy: not for publishing).

## Cleaned up

The scratch folder on the Mac and the temporary files were removed; no d.idle process of this card is left; `kit2` and `notarize-app2.sh` stay for the owner.
