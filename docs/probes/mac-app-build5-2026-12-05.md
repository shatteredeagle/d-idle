# Probe: kit5 for the next notarized d.idle.app, with the GUI drill (2026-12-05)

> status: current. Card `macbuild5`. Follows [mac-app-build3-2026-12-05.md](mac-app-build3-2026-12-05.md) and [tray-quit-2026-12-05.md](tray-quit-2026-12-05.md). The Mac is the M4 mini (macOS 27). Tags V (observed) or U.

## What is in kit5

Built on the dev host (cross build for darwin/arm64, the release job's flags) from main plus two branches that were NOT yet merged when the card started: `agent/macnotify` (the helper activates itself, logs the permission result, osascript only when undecided) and `agent/trayquit` (Quit d.idle stops the bot, busy icon, fast refresh, app category utilities). They merged cleanly except one place in the Swift helper (both added fields to the app delegate); both kept. The merge commit lives on the local branch `kit5-build` (not in main); `didle --version` prints its hash as the bot commit. When both branches are in main the next kit needs no merge.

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

Cleaned up: the drill's processes, scratch folders and dry-run outputs are gone; only `kit5`, the two scripts and `drill5/out.txt` stay.

## The one line for the owner

`bash ~/macapp-work/notarize-app5.sh` (over ssh first: `security unlock-keychain ~/Library/Keychains/login.keychain-db`). Not notarized by this card: the notary profile is not readable from agent sessions.
