# Windows bundle soak and drill, published 0.1.3 (2026-12-03)

> status: current (card winsoak). 8 hour soak of the published pre-release `didle-0.1.3-windows-x86_64.zip` on the test PC (Windows 11 Home, 16 logical CPUs, 31 GB), plus the drill items of [drill 1](bundle-windows-drill-2026-12-01.md) to [drill 3](bundle-windows-drill3-2026-12-01.md) that were still open. Tags: V = seen on the PC (how named), U = not verified. The hero is a throwaway fresh Sorceress: a process and supervision result, no gameplay or fidelity result (zero memory writes, zero cheats).

## 1. Setup

- Download: on the PC from the public release page (`Invoke-WebRequest`, no Mark of the Web, `Zone.Identifier` stream absent, V). Zip SHA-256 `2683f0ad6992cba85f1c9ed76188470032c1e649f9d2377c7e80930a21cf7280`: equal in `SHA256SUMS`, in `MANIFEST.json` (version 0.1.3, seq 4, channel rc, size 92,733,579) and as computed on both the Linux box and the PC (V `sha256sum -c`, `Get-FileHash`). The `MANIFEST.json.sig` signature was not verified (U).
- Unpacked into a fresh folder `C:\d2soak` (ACL: Administrators and owner only, set by SID, V `icacls`). `didle --version`: `didle 0.1.3 (bot commit c973a32e8)`. Game files: the six files the validator needs (840 MB) copied from the lab game folder already on the PC, no download (SHA-256 of all six before and after the run equal, 0 differences, V). `didle --check`: "game folder: ok" (V).
- Started the way a no-console user would: a scheduled task of the owner, interactive logon, action `conhost.exe --headless run.cmd` (so no window), `run.cmd` = `didle.exe --game ... --name Soakone --class 4 --data ...` with output to a file. All processes ran in the owner's session 1 at BelowNormal (V `PriorityClass`). The 0.1.3 launcher has no `--background` (see section 4), so this is the closest "double-click" equivalent. Start 00:23:37, stop 08:27:12 EST: 8 h 04 min.
- A sampler task (PowerShell, every 5 minutes) wrote process memory, handles and threads of the four processes whose path is inside the bundle, the hero from `/api/hero` of the dashboard, and log counters. 96 samples, 1 sampler error (the very first, before the launcher existed).

## 2. Soak results (V: `samples.csv`, `hero.jsonl`, `d2bot.log`)

| Item | Result |
|---|---|
| Survived 8 h | yes: `didle`, `d2bot` (supervisor and child), `d2dview` were the same pids from start to stop; no crash, no launcher exit, no missing process in any sample after the first (`events.log` has only the pre-start line) |
| d2d restarts | 54 d2d pids in 8 h, all by design: the bot ends each game with Save and Exit and starts a new engine (log line `Save and Exit requested`, 55 times; lifetime 10 to 100 min but mostly about 9 min). 0 "game lost" lines, 0 watchdog memory kills (the 3072 MB limit never came near) |
| d2d memory | private bytes per engine 106 to 685 MB (about 545 MB after start, steps up about +70 to +140 MB with area loads); working set 107 to 674 MB (Windows trims the working set of an idle-ish engine, so private bytes are the honest number). No engine lived long enough to show a slow leak (U) |
| d2bot memory | the supervised child: private 107 MB at 00:28, 131 MB at the end, maximum 142 MB (about +24 MB in 8 h, U whether it keeps growing); the supervisor 50 MB flat |
| didle / d2dview | didle private 47 to 50 MB, handles 231 to 261; d2dview private 53 to 56 MB, handles 191 to 207. No handle growth beyond that in 8 h (V) |
| d2d handles / threads | 198 to 404 handles, 5 to 21 threads per engine, no trend across engines |
| Hero progress | clvl 1 to 9, xp 51,640 at the end; level-ups at 00:38 (3), 01:03 (4), 01:38 (5), 02:28 (6), 03:03 (7), 04:13 (8), 06:33 (9). Areas: Blood Moor and Cold Plains (Den of Evil once); 2,588 kills, 2 deaths (V last `minute` line). Progress flattens: levels 8 and 9 took 6 hours |
| Logs | `d2bot.log` reached 13.2 MB in 8 h (about 1.6 MB per hour, one line per event, no rotation seen, V file size): about 40 MB per day. `d2dview.log` is empty. 601 WARN lines: 133 `invariant town-thrash`, 91 `d2d: leave: re-entered the game`, 69 `invariant field-entry-no-kit`, 55 Save and Exit, 44 `reflex: the cancelled action did not return in time`, 14 `crowd: walk abandoned`. Two lines `combat: watchdog cannot cast` (not the memory watchdog). No ERROR level line, no panic (the sampler's "panic or fatal" counter matched field names of the minute lines and is noise) |
| Clean stop with save | PASS (V): CTRL_BREAK delivered to didle's console from a helper in the owner's session. Log: "stopping: the bot saves the hero first", `stopping d2d (save and quit)`, all four processes gone, `.d2s` rewritten 5 s after the signal (08:27:12 to 08:27:17), clvl 9 in the file, `state.json` removed. (An attempt from the ssh session failed: `AttachConsole` returned false, so a CTRL_BREAK from another session or desktop does not reach it, as in drill 2.) |
| Hero saves during the run | `.d2s` last written 08:17:36 before the stop, i.e. at game ends |
| Where the data went | all in `data\` of the bundle folder; nothing in `Documents\My Games\d2d` (V, folder absent before and after) |

## 3. Drill items

Run on a second bundle `C:\d2soak2` built from origin/main (`ead506145`, version string `0.1.4-main`; the 0.1.3 zip with `didle.exe`, `d2bot.exe`, `d2dview.exe` replaced by cross-built ones, the engine and DLLs unchanged), its own data folder, a second hero, while the soak ran. The published 0.1.3 cannot do these (section 4).

| Item | Result |
|---|---|
| Autostart | PASS (V): `didle --data D autostart status` says off; `on` writes `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` value `didle` = `<bundle>\didle.exe --background --data D`; `status` says on and prints that command; `off` removes the value (read back each time, 0 values left at the end). Note: the flag order matters: `didle autostart on --data D` prints the usage line and exit 64; `didle --data D autostart on` works. The Run entry has no `--game`, so a first login without remembered settings is U (not rebooted, not logged in) |
| `--background` | PASS from the owner's session via a task (V): "started in the background (pid N)", exit 0, dashboard answering, a second `--background` says "already running (pid N)". Started from the ssh session (session 0) the launcher and all children died as soon as the ssh script ended (V; the sshd job object, not a launcher fault); status afterwards said "crashed: the launcher died without a clean exit (pid gone)" (correct) |
| `status`, `status --json` | PASS (V): exit 0 running, 4 not running, 5 crashed, 3 not answering; JSON has pid, version, dashboard, ports, uptime, heartbeat age, game, attention. After a stop it carries `last_exit` (code 0, "stopped by didle stop") |
| `stop` | PASS (V): "stopping (pid); the bot saves the hero first", "stopped", exit 0 in 5.4 s; `.d2s` written, `state.json` removed, `last-exit.json` written |
| `open` | U: "opened the dashboard in your browser", exit 0, but run from the ssh session (session 0) so nothing could appear on the owner's desktop, and no new browser process was seen. A real check needs someone at the PC |
| Reused pid, stale state (security review F4) | Reproduces on main (V): after a hard kill, `state.json` edited to a live unrelated pid (a harmless `ping -t` started for this) and a two-day-old heartbeat: `status` says "not answering (no heartbeat for 174586s)" (exit 3), `--background` prints "already running (pid)" and starts nothing (exit 0), `stop` waited 60 s and failed ("did not stop in time"), exit 1; the unrelated process was NOT killed (V). Only the first two lines are the review's finding; `stop` not killing a stranger is good. On the published 0.1.3 it does NOT apply: its `state.json` has no heartbeat and the launcher decides only by the data lock. A start with a stale `state.json` naming a live pid started normally (V) |
| 0.1.3 and unknown subcommands | V: `didle.exe status`, `stop`, `autostart status`, `open` are not commands in 0.1.3; the words are ignored as positional arguments, so the launcher tries to START (it answered "no game folder" only because none was remembered). A user typing `didle stop` on 0.1.3 with remembered settings would start a second launcher or be refused by the lock, not stop anything. `--background` is "flag provided but not defined" |
| Without the VC++ runtime | Not testable safely (U for a PC without it; system components were not touched). V instead: the running `d2d.exe` loaded `VCRUNTIME140.dll`, `VCRUNTIME140_1.dll`, `MSVCP140.dll`, SDL3, OpenAL, StormLib, libz, bz2 and avcodec from the bundle's `d2d\` folder, not from `System32` (V `Process.Modules`), so the redistributable of the PC is not used; only `msvcp_win.dll` (part of Windows) came from System32. The PC does have the system redist installed (14.51) |

## 4. Update path (V)

`didle --update --check` on 0.1.3 against the real release feed: "no release found; didle 0.1.3 is the newest you can have" (exit 0). Nothing was downloaded or applied. The feed has no release newer than 0.1.3, so whether a 0.1.3 client can update to a later one could not be exercised live; the review's finding stands from the code and the release note: the 0.1.3 client reads the `VERSION` file (fixed in 0.1.3) but still has the old channel match and the old staging, which refuses the `didle-<version>/` wrapper of the real zip, so a manual install of the first fixed release is needed (U live). Also notable: 0.1.3 itself is a pre-release on the rc channel and a stable-channel client sees nothing.

## 5. Findings for owners

1. 0.1.3 has no `--background`, `status`, `stop`, `autostart` or `open`: the quickstart and any help text that mention them describe main, not the published pre-release. Words like `stop` are silently taken as start arguments (section 3).
2. `d2bot.log` grows about 1.6 MB per hour with no rotation seen (13 MB in 8 h).
3. `didle autostart on --data D` (flag after the word) prints only the usage line.
4. F4 (reused pid) reproduces on main exactly as the review says; its fix is wanted before autostart is advertised on Windows.
5. Progress after about clvl 8 is slow in Blood Moor and Cold Plains (6 hours for levels 8 and 9); `invariant town-thrash` 133 times: a bot topic, not a bundle one.

## 6. Cleanup (08:3x EST)

All four bundle processes stopped by the clean stop (0 left, V). Deleted: the scheduled tasks `d2soak-run`, `-sample`, `-stop`, `-p2`, `-p3` (0 left, V), the drill folders `C:\d2soak` and `C:\d2soak2` (bundle, game copy, data, samples, scripts), the three per-run socket folders under the user's temp folder, the helper scripts in the home folder (an older `setup-dir.ps1` from a previous drill was left). The `HKCU Run` value `didle` was removed by the test itself (0 left, V). No firewall rule, install, service or system component was touched; the owner's other windows were not touched; no reboot; no game files downloaded; `Documents\My Games\d2d` does not exist. No credentials were read; one dashboard login link appeared once in a tool output of the drill (a loopback token of a throwaway run, never stored, the folder is deleted).
