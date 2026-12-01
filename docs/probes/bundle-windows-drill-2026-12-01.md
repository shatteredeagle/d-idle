# Windows bundle drill on a real Windows 11 PC (2026-12-01)

> status: current (card windrill, TASK-1438). First real run of the stand-alone bundle on Windows; closes most U items of [standalone-windows.md](../standalone-windows.md) section 5. Tags: VERIFIED LIVE (V, how named), UNVERIFIED (U, why). Nothing from this run is a gameplay or fidelity result: the hero is a fresh level-1 character and only the launcher, supervisor and engine plumbing were looked at.

## 1. Setup

- Drill PC: a privately owned desktop, Windows 11 Home build 26200 (V `Win32_OperatingSystem`), the owner's account logged in on the console, no game running (V process list and CPU 1 to 14 percent before each stage). Reached over ssh (PowerShell, not admin); run in the standing 00:00 to 07:00 window, 00:00 to 00:30 EST. Every stage re-checked "no game process, CPU under 60 percent" first.
- All files under one directory with an ACL of the owner and Administrators only (V `icacls`, inheritance removed). Everything ran at BelowNormal priority (V `PriorityClass` of didle, d2bot, d2d, d2dview read back).
- Bundle: `didlepack --os windows --zip` on Linux, zip SHA-256 `2a1122a5c79c4d07be28b60150944454db9d23cd5789bd67f50d72373205dd35`, the same hash after upload (V `Get-FileHash`). Go binaries cross-compiled from this tree plus the Windows memory sampler of `agent/winwatchdog` (commit `0419eb35a`, cherry-picked for the build only; that code is not part of this branch). Engine: `d2d.exe` from the public CI run 46564907188 of the fork's `didle/line-ci6` (commit `ecee7dc3bfcd33a6406329e421fb92e7ba82d3a3`, artifact `d2d-Windows`, 84 MB zip, MSVC build). No fork source or patch was read.
- DLLs passed with `--lib`: the ones `objdump -p d2d.exe` lists as imports minus system DLLs (V): SDL3, OpenAL32, avformat-63, avcodec-63, avutil-61, swscale-10, swresample-7, StormLib, libz, plus bz2 (StormLib), and the VC++ runtime msvcp140, vcruntime140, vcruntime140_1. Qt DLLs, `d2d-launcher.exe`, `d2proxy.exe` and the tools in the artifact were not needed or shipped. The bundle is about 170 MB unpacked. The only licence file was the artifact's own `LICENSE` (GPL text) renamed `GPL-3.0.txt`; the real licence set is not done (see [licence checklist](../research/standalone-licence-checklist-2026-11-30.md)).
- Game files: only what the validator needs, copied from the owner's own install: d2data, d2exp, d2char, Patch_D2, d2sfx, D2.LNG (about 840 MB). No key file, no Battle.net, no `Game.exe`, no video or music archives.

## 2. Results per checklist item

Numbers refer to [standalone-windows.md](../standalone-windows.md) section 5. P = pass, F = fail or bug found, U = not done.

| # | Item | Result | Evidence |
|---|---|---|---|
| 1 | Unzip to a short path | P (V `Expand-Archive` into a short folder, 20 files listed) | the long-path variant was NOT done (U). The socket path in use was `%TEMP%\didle-<8 hex>\d2d.sock.ctl`, about 75 characters, under the 96 limit; a long user name could exceed it (U) |
| 2 | `didle.exe --check` | P with a note | `--check --game X` without `--name` exits 64 "missing: the hero name": `--check` is not usable on its own on a fresh data folder (the quickstart says it is). With `--name` the same call printed "game folder: ok (All required game files are present (1.14d).)" (V; the `Patch_D2.mpq` SHA-256 matched the pinned one) |
| 3 | `--dry-run --json` | P (V) | `.exe` paths, loopback ports, `SDL_VIDEODRIVER=dummy`, `SDL_AUDIODRIVER=dummy`, `D2D_BIN`, `D2D_DATA` (the game folder), socket under `%TEMP%`, token masked as `***`; the dry run prints no `PATH` |
| 4 | First run, wizard, dashboard | Partly | The wizard was NOT run (no terminal over ssh; flags `--game --name --class` used, U for the wizard on Windows). Start reached the hero playing: d2d started headless, d2bot logged "d2d backend up" and then kills, loot and level 2 within about 5 minutes (V `d2bot.log`). Dashboard line printed, `--open` not tried (no desktop session) |
| 5 | Socket exists, d2d answers | P (V) | `d2d.sock`, `d2d.sock.ctl`, `.owner`, `.view` in `%TEMP%\didle-*`; bot log "d2d backend up ... managed:true"; d2d.out shows "alive: 294 frames/5s" (the SDL dummy driver renders without a window). AF_UNIX works for Go and for d2d on this Windows |
| 6 | Second didle refused; stale lock | P (V) | second start on the same data folder: "didle: another didle is already running on this data folder", exit 64. After the first run was killed with its ssh session (see item 9) the stale `didle.lock` and `state.json` did not block the next start (V) |
| 7 | Ctrl+C, graceful save | F / U | Attaching a hidden console and sending CTRL_C had no effect in 92 s (U why; probably the ignore flag inherited from the ssh service, not a didle fault). CTRL_BREAK, which the design uses, worked: didle printed "stopping: the bot saves the hero first", then after the 45 s grace "d2bot did not stop in time; killing it"; all four processes were gone 46 s after the signal and `state.json` was removed (V). BUT no hero save (`.d2s`) was ever written in any of the runs, including this one, and the bot log shows "Save and Exit requested ... save and exit failed: d2dctl: dial ... d2d.sock.ctl: connect: No connection could be made because the target machine actively refused it" while the d2d process was still alive and answering frames (V log). So the save-on-stop path on Windows is NOT proven and looks broken: a hero that never saves is lost at every stop. Cause not found (U): suspects are the tap's `.ctl` listener (d2dview) already gone when d2bot dials, or an AF_UNIX connect problem on a second dial |
| 7b | Console-less launch (Task Scheduler) | U | not done |
| 8 | Close the console window | U | not done |
| 9 | Kill `didle.exe`, children gone | P (V) | `Stop-Process` on didle: `didle`, `d2bot`, `d2dview`, `d2d` all gone within 8 s (process list empty); the Job Object kill-on-close works. The first run also ended this way when its ssh session closed (V: empty process list 10 s later) |
| 10 | Token ACL | Note (V `icacls`) | `watch.token` lists the owner and Administrators with inherited full control `(I)(F)`, i.e. the entries of the admin-only parent folder; the launcher's `icacls /inheritance:r` hardening left the inheritance in place (or its best-effort call failed silently): U which. In a normal profile folder the inherited list would be the owner, SYSTEM and Administrators |
| 11 | Play, memory, prompts | Partly | longest single run about 7 minutes, total play about 25 minutes over the session, NOT the 20 minute continuous run (U). d2d RSS: 551 MB at 30 s, 554 to 559 MB over 3 minutes (flat, V `WorkingSet64`), 346 to 348 MB after a restart (the restarted d2d does not reload the first area), d2bot about 80 MB, d2dview about 17 to 60 MB, didle about 10 to 50 MB. No SmartScreen or antivirus prompt was seen, but the files arrived by scp (no Mark of the Web) and the session was not interactive: U for a browser-downloaded zip |
| 12 | Zip determinism | P (V on Linux) | the packer's own test; the hash survived upload (section 1) |

## 3. Questions listed as U in the slice docs

| Question | Answer |
|---|---|
| Does d2d need `d2d/lib` on Windows? | No. The DLLs sit beside `d2d.exe` and are found (V: the bundle has no `d2d/lib`; d2d ran) |
| Does d2d write into the game folder? | No (V). SHA-256, size and name of all six game files were identical before and after every run (compared in the script twice). d2d writes `d2d.out` (rotated by timestamp) and its other output under `data\instances\main\d2d` |
| Does d2d need a display? | No. `SDL_VIDEODRIVER=dummy` and `SDL_AUDIODRIVER=dummy` ran headless from a session with no desktop (V) |
| Dashboard on loopback only? | Yes (V). `Get-NetTCPConnection -State Listen` for the four processes showed only `127.0.0.1` (dashboard, answer route, tap, API). The dashboard port on the PC's LAN address was refused from the PC itself. Without a token or with a wrong token the page gives 401, with the token 200 |
| LAN access needs a token? | Partly. `--access lan` with two private interfaces (the real NIC and a WSL virtual switch) stops and asks for `--iface` (V, exit 64). With `--iface Ethernet --dry-run` the dashboard and answer route get the LAN address, the tap and API stay `127.0.0.1`, and a 32-character `watch.token` is created (V dry run only). A pre-existing 10-character token did NOT make the dry run fail (exit 0); whether a real start refuses it is U (a real LAN-exposed start was not done, to keep the dashboard off the home network) |
| Does d2bot `--managed` restart a killed d2d? | Yes (V). `Stop-Process` on `d2d.exe`: a new d2d appeared after about 5 s, bot log "game lost, restarting it" |
| Memory watchdog on Windows (was U) | Works (V). With `--d2d-rss-mb 300` and d2d at 346 MB the launcher printed "d2d uses 346 MiB (limit 300 MiB), 1 of 3 samples" (30 s apart), then "stays above the memory limit; stopping it so the bot can restart it", and a new d2d pid followed; the cycle repeated (4 distinct d2d pids in 5 minutes). The default 3072 MB is about 5.5 times the observed 560 MB, so it would never fire in these runs (the right limit is U: no long run) |
| Hero loaded on restart? | U. No `.d2s` existed (see item 7), so every start was a new hero at level 1 |

## 4. Bugs and notes for the owner of each part

1. Save on stop does not happen (item 7). Highest priority: reproduce with a console launch and `d2bot` log at debug, check that the tap is still alive when the bot saves.
2. `d2bot.log` line `survival: ledger not saved err="sync ...\instances\main: Access is denied."` (V): the code fsyncs a directory, which fails on Windows (`FlushFileBuffers` on a directory handle). Needs a Windows-safe variant (skip directory sync on Windows). The ledger and similar state is therefore not durably written.
3. `didle --check` needs `--name` on a fresh data folder (item 2): either drop the requirement for `--check` or fix the quickstart text.
4. The launcher's token ACL hardening left inherited entries (item 10).
5. The quickstart must say the engine is about 550 MB resident, and that closing the launching ssh or console session kills everything without a save.

## 5. Not done

The first-run wizard, a long-path unzip, Task Scheduler (no console) launch, closing the console window, a 20 minute continuous run, a real LAN-exposed start, a browser-downloaded zip (SmartScreen and Mark of the Web), `--open`, and the opt-in patch download. The download was not run: the brief reserved it for the owner, and a later relayed note that it had been approved came from the coordinating agent, not from the owner, so it was not treated as consent; the bundle's `--dry-run` shows no patch variable while `data\patch` is empty. It needs a re-run with the owner's own word.

## 6. What was removed

Everything was removed from the drill PC at 00:3x EST: the drill folder with the bundle, the game files, the data and logs; the per-run socket folder under the user's temp folder; the helper scripts copied to the user's home. No service, scheduled task, firewall rule, registry value or installed program was created (V: a final script listed zero `didle`/`d2d` processes, no drill folder, no socket folder, zero matching firewall rules). Other users' files were not touched (three older scripts in the home folder predate this run). No credentials or key files were copied or read.
