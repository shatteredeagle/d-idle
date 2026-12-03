# Windows bundle soak and drill, draft release didle-v0.1.4 (2026-12-03)

> status: current (card winsoak4). Soak of the DRAFT pre-release `didle-0.1.4-windows-x86_64.zip` (not published) on the test PC (Windows 11 Home), 10:05 to 15:30 EST, models on [the 0.1.3 soak](bundle-windows-soak-2026-12-03.md). Tags: V = seen on the PC (how named), U = not verified. The hero is a throwaway fresh Sorceress (zero memory writes, zero cheats): a process and supervision result, not a gameplay one. Nobody sat at the PC and no desktop session was driven, so the tray, toasts and browser behaviour are U (section 5).

## 1. Setup

- Download on the Linux side with `gh release download didle-v0.1.4` into an empty folder. Zip SHA-256 `4a2bf0b5395d3b1ce2b88ed67e034fe59ac6381a7e76a1afbf56148ca825b57a` equal to the expected value, `SHA256SUMS` and `MANIFEST.json` (version 0.1.4, seq 5, channel rc, size 93,376,127) (V `sha256sum`), and again on the PC after the copy (V `Get-FileHash`). `MANIFEST.json.sig` verifies with `go run ./cmd/d2sign verify -pub deploy/d2d-container/pubkeys/current.pub` ("ok: signature", V); it does NOT verify with `beta.pub` (the draft is signed with the current key, not the beta key the feed script defaults to).
- Copied to the PC over ssh (the owner's account, not admin), unpacked into a new folder `C:\d2soak4` (ACL: Administrators and owner only). `didle --version`: `didle 0.1.4 (bot commit 353b076ee)`. Game files: every file of the lab game folder already on the PC except the patch installer (1.4 GB, no download); SHA-256 of all 15 copied files before and after the run identical (0 differences, V). `didle --check`: "game folder: ok" (V).
- Started like a no-console user: a scheduled task of the owner (interactive logon, action `conhost.exe --headless cmd /c start.cmd`), `start.cmd` = `didle.exe --game ... --name Soakfour --class Sorceress --data C:\d2soak4\data --background`. Output "started in the background (pid N)", exit 0 (V). All processes ran in the owner's session at BelowNormal (V). A sampler task (PowerShell, every 5 min, 64 samples per series) wrote private memory, handles and threads of every process whose path is inside the bundle, plus `status --json` and `/api/hero`.
- Not done: the browser setup page. `--setup` (and a first run in a terminal) always opens the default browser through `rundll32 url.dll`, which would pop a window on the owner's desktop; so the flags above were used instead (the terminal-free equivalent). The page's loopback API (`/api/state`, `/api/check`, `/api/save`, Host and Origin guard) was read in code only (U live).

## 2. Soak results

| Item | Result |
|---|---|
| Survived | 5 h 18 min of running in two runs (10:05 to 12:02, 12:02 restart, see 3) plus a short third (15:24 to 15:30, for the rotation); no launcher exit, no missing process in any sample. 45 d2d pids in the samples, all by design (ending a game = Save and Exit, then a new engine; 103 "Save and Exit requested / re-entered the game" pairs in the log) |
| `status --json` | Polled every 10 min by ssh plus every 10 min by the sampler: level `needs-attention` all the time (attention 1 to 3 open needs-you rows of a fresh hero), exit 0, heartbeat age 0 to 5 s, game `ok`, never `unresponsive` (V). The hero is `needs-attention`, not a fault |
| Memory (private MB, V `samples.csv`) | d2d 515 to 763 per engine (no engine lived long enough to show a leak, U); d2bot child 105 at start, 144 max, 124 at 15:21 (about +20 MB in 5 h); d2bot supervisor 51 flat; didle launcher 49 to 52; the tray helper process `didle tray run` 46 to 50; d2dview 53 to 55. Handles flat: d2d 390 to 410, d2dview 191 to 207, didle 202 to 300 |
| Hero | clvl 1 to 9, xp 49,515 at 15:21 (level-ups 10:11 2, 10:16 3, 10:26 4, 10:56 5, 11:36 6, 12:16 7, 13:16 8, 14:46 9); last `minute` line of the log: 2,223 kills, 0 deaths. Areas Blood Moor, Cold Plains, Den of Evil, Cave Level 1 |
| Logs | `d2bot.log` 653 WARN lines, 0 ERROR, 0 "game lost", 0 `panic:` or goroutine dumps (a plain "panic" grep matches field names, as in 0.1.3). Top warnings: 142 `invariant town-thrash`, 71 `invariant field-entry-no-kit`, 60 `reflex: the cancelled action did not return in time`, 140 `combat crowd: stepping away` (a bot topic) |
| Login-link tokens | Searched `t=<token>` shapes in every file of the data folder except `watch.token` (509 files, logs, state, json, rotated logs): 0 hits, also after the crash, the restart and the rotation (V). `didle.log` says "open: run didle open for the login link" instead (V). Count only; nothing printed |
| Where the data went | all in `C:\d2soak4\data`; nothing in `Documents\My Games\d2d` (V) |

## 3. Drill items

| Item | Result |
|---|---|
| `didle stop` then restart (hour 2, 12:01 to 12:02) | PASS (V): before: clvl 6, xp 18,565, Cave Level 1; `stop` printed "the bot saves the hero first", "stopped", exit 0 in 5 s; `.d2s` rewritten 12:01:29 to 12:02:06, `last-exit.json` code 0 "stopped by didle stop"; `status` exit 4 "not running"; the tray helper process was still listed for about a second after the stop, gone 10 s later. Restart through the same task: a new launcher pid, hero at 12:11 clvl 6, xp 21,587 (up, so it continued from the save, same name, same level), later clvl 9 (V) |
| Kill the launcher (12:54) | `Stop-Process -Force` of the launcher (the Windows form of kill -9): all five children (didle tray, d2dview, d2bot supervisor and child, d2d) were gone 20 s later, 0 orphans (V `Get-CimInstance Win32_Process`; the job object kills the tree, as in drill W6). `status` then says "crashed: the launcher died without a clean exit (pid gone)", exit 5, `--json` level `crashed` (V). The kill skips the save, so the hero resumed from the last game-end `.d2s` (clvl 7 right after, no loss visible). The next start (12:54:36) found nothing to clear and ran normally; whether its sweep clears survivors on Windows is therefore U (none existed to clear) |
| Clean second stop | PASS (V): 15:23 and 15:30, exit 0 in 5 s, 0 processes left, `.d2s` written |
| `--background` | PASS from a task (V), see 1; the child command line is `didle.exe ... --console` (the hidden copy), the tray helper `didle.exe --data D tray run` is its own child |
| Log size and rotation | `d2bot.log` grew about 1.9 MB per hour (10.3 MB after 5.3 h, more than the 1.6 MB per hour of 0.1.3). At 15:28, after a third start crossed 10 MiB, it rotated (V): `d2bot.log.1` = 10,485,645 bytes (10 MiB), new `d2bot.log` started; the keep count of 3 files (x 10 MB) could not be reached in the time. One oddity: `st.ps1` read 6.99 MB seconds before another listing read 10.3 MB; not explained (U, possibly stdout buffering of the child through the line filter) |

## 4. Findings for owners

1. 0.1.4 draft works end to end on a PC: hidden start without a console, status, stop, restart, crash, rotation, token-free logs (all V).
2. The signature verifies with the `current` key only; `tools/release/feed-publish.sh` defaults to `beta.pub`, so a default verify of this draft fails (feed script or release notes should name the key).
3. `--setup` always launches the browser; a headless or remote setup cannot suppress it. Worth a `--no-open` if a remote setup is wanted.
4. `d2bot.log` rate 1.9 MB per hour: with the 3 x 10 MB cap about 15 hours of history.
5. The hero stays `needs-attention` with 1 to 3 rows for hours (fresh hero questions); a notification on `needs-attention` (now default on) would fire on this state, check the 5-per-10-minutes and 6 h dedupe on the PC (U).

## 5. Only the user can check at the PC (docs/standalone-bundle.md, last section)

None of these could be seen without a desktop: (1) first run in cmd.exe: questions, console returns, browser opens, `didle status` running; (2) a second `didle.exe` from a new cmd.exe: no window stays, closing that console leaves the bot running (the console X click); (3) the tray icon (check under `^`), tooltip, menu, Open dashboard, Open the logs folder, Stop d.idle saves and removes the icon in about 4 s, Hide this icon; (4) kill `didle.exe` in Task Manager: icon gone in about 4 s; (5) `didle tray off`, restart: no icon; (6) a hero death or a crash raises a Windows toast with no browser tab open; (7) browser notices from a hidden dashboard tab and the one-time question after an hour; (8) autostart: `didle autostart on`, log off and on (or reboot): the bot starts hidden by itself, no browser; Task Manager Startup tab shows the entry and a switch-off there is respected; (9) the double-click path (`GetConsoleProcessList`). Seen here instead: the tray helper process exists and runs for the whole soak (V), which says nothing about the icon.

## 6. Cleanup (15:30 EST)

All bundle processes stopped by `didle stop` (0 left, V). Deleted: scheduled tasks `d2soak4-start` and `d2soak4-sample` (0 left), the sampler process, `C:\d2soak4` (bundle, game copy, data, samples), the per-run socket folders under the user's temp folder, the downloaded zip, manifest, signature, sums and every helper script from the home folder. `HKCU Run` has no `didle` value (autostart was never turned on, V), no service, firewall rule, install or system component touched, no reboot, no game-file download, `Documents\My Games\d2d` does not exist. No credential was read; no token was printed.
