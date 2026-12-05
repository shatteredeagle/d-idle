# Probe: kit5 for the next notarized d.idle.app, with the GUI drill (2026-12-05)

> status: current. Card `macbuild5`. Follows [mac-app-build3-2026-12-05.md](mac-app-build3-2026-12-05.md) and [tray-quit-2026-12-05.md](tray-quit-2026-12-05.md). The Mac is the M4 mini (macOS 27). Tags V (observed) or U.

## What is in kit5

Rebuilt from plain main (head `8ca7f71d3`, with trayquit, macnotify and the other queued cards all merged; no hand-merged branch): cross build for darwin/arm64 with the release job's flags on the dev host. `didle --version` prints that commit as the bot commit. The first kit of this card was a hand merge of two then-unmerged branches; it is replaced.

`~/macapp-work/kit5` on the Mac has the kit4 layout: `didle`, `launcher`, `bin/d2bot`, `bin/d2dview`, `tools/macapp.sh`, `tools/macsign.sh`, `release/macos`, `assets/branding/final`. V: `didle --version` and the commit text inside `d2bot` match.

`~/macapp-work/notarize-app5.sh` is `notarize-app4.sh` for kit5 plus a drill stage that runs on every build: it signs a copy of the app (Developer ID, not notarized), runs `~/macapp-work/drill5.sh` on it, and stops before notarizing when an item fails. `DRILL=0` skips the drill, `DRILLONLY=1` runs only the drill (no notary profile needed), `DRYRUN=1` builds and signs only. V: the dry run ended `DRY RUN OK`.

## Drill result (GUI session through `open -a Terminal x.command`, `DRILLONLY=1`, scratch support folder, fresh Paladin hero made by d2d, writes after start: none)

| Item | Result |
|---|---|
| App starts through `open -n` (LaunchServices) | V, helper up after 1 s, working copy installed, BUILD stamp equals the app's |
| Tray icon | V, status item visible on a screen (frame 34 x 30 at the top right) |
| Start, Stop, Start through the helper rows (click file) | V, d.idle running, then stopped, then running |
| Dashboard page loads | V, HTTP 200 and `/watch/vault` 200 |
| Bot commit matches the fresh build | V, `didle` and `d2bot` carry the kit's commit |
| Stop shows stopped | V, icon `idle`, "Not running", no d2d or d2bot of the drill left |
| Quit d.idle stops everything | V, row label "Quit d.idle"; helper gone and `didle status` "not running" |
| Vault tab in the UI is the tab vault | V for the served page (tab bar code, mode on). U for a filled tab bar: a fresh hero has no vault store yet, so `/api/vault` has no `tabs` block ("exists": false) |
| Gate readout Paladin 18 | V for the data (the d2bot's act gate table has Paladin level 18). The live board for a level 1 hero still shows the old level guide ("10 levels under the recommended 11"), so the 18 is not on screen yet (U) |
| Second (rocket) icon | V that there is exactly one `lsappinfo` entry for `app.didle.app` (the helper); the app category is `utilities` in this kit. U whether the rocket is gone on the Neo (the owner looks) |
| `didle notify test` after `open -n` | The permission result is in `<data>/logs/didle.log`: `notifications: not available (code 1); using osascript`, and the helper trace says `permission asked: false ... UNErrorDomain Code=1`. U: no prompt was shown because the Mac's screen was locked (`CGSSessionScreenIsLocked` true), so macOS could not ask; the notice fell back to osascript |

The drill's `.command` script closes its own Terminal window at the end (the d2lod-close-window snippet). The notification Allow check and the Neo tests are parked by the owner; the permission line above is only recorded.

Cleaned up: the drill's processes, scratch folders and dry-run outputs are gone; only `kit5`, the two scripts and `drill5/out.txt` stay.

## The one line for the owner

`bash ~/macapp-work/notarize-app5.sh` (over ssh first: `security unlock-keychain ~/Library/Keychains/login.keychain-db`). Not notarized by this card: the notary profile is not readable from agent sessions.
