# Linux bundle 8 hour soak, didle 0.1.4 draft (2026-12-03, card linsoak4, TASK-1571)

> status: current. Soak of the DRAFT (unpublished) `didle-0.1.4-linux-x86_64.tar.gz` on the worker host, real d2d and bot, game files copied from the earlier drills (no download). Tags: V = seen in this run (how), U = unverified. Continues [the 0.1.3 soak](bundle-linux-soak-2026-12-03.md); the 0.1.3 token and orphan findings are re-checked here. Raw samples were in a scratch folder (deleted: it held the dashboard token).

## Setup (V)

- `gh release download didle-v0.1.4` (draft) into an empty folder: `sha256sum -c SHA256SUMS` all OK; tarball sha256 equals the expected `228800f7...df527` and the one in `MANIFEST.json`; `didlesign verify` printed "ok: signature and schema-2 manifest".
- Fresh unpack, game folder = plain copy of the earlier drills' 1.14d folder, hero `Soaka` (Sorceress), no cheats, no memory writes. `DISPLAY` empty, SDL dummy drivers, own empty HOME, nice 19.
- Started with `didle --background --game G --name Soaka --class Sorceress`; sampled every 10 min with `didle status --json` plus `ps`, `/proc` fds, a token scan and the log sizes (driver script, 48 samples). Wall time 10:02 to 18:06 EST (8 h 3 min).
- Note for tooling: the `--background` daemon calls setsid, so it leaves the `tools/agentrun.sh` process group (own pgid and session). `agentreap` cannot see it; it is stopped with `didle stop` (the driver did).

## Results

| Question | Result | Tag |
|---|---|---|
| Ran 8 h, no crash | yes; no panic or fatal line in `d2bot.log`, `didle.log`, `d2dview.log`; `status --json` said `running: true`, heartbeat age 0 to 2 s at every sample (level `needs-attention`, attention 1 to 5 all along: U what the attention items are, not inspected) | V |
| d2d restarts | 139 "leave: re-entered the game" lines: the bot's own fresh-game cycle, not crashes; RSS watchdog (3072 MB) never fired | V |
| Hero progress | clvl 1 to 10, xp 0 to 66.4k, kills 3408, 3 deaths (the bot's `minute` line), areas Blood Moor, Cold Plains, Cave Level 1, town | V |
| kill -9 of the launcher at 2 h | launcher pid gone; both d2bot processes exited by themselves within 20 s; `d2dview` and `d2d` stayed alive (5 min observed, d2d RSS flat 717 MB, nothing restarted them). `status --json` during that time: `level crashed`, "its processes still run (d2dview ..., d2d ...)" naming the pids. Better than 0.1.3 (there the bot kept playing) | V |
| Next start clears them | `didle --background` 5 min later: `didle.log` "ending the leftover d2d (pid) of a launcher that died" and the same for d2dview; 20 s later only the new launcher's five processes; hero continued (xp 22.3k before, 23.1k at 3 min after) | V |
| `didle stop` at 4 h | rc 0 in 6 s ("the bot saves the hero first"); 20 s later process list empty, `status --json` level `stopped`, `last_exit` code 0 reason "stopped by di..." | V |
| Restart after stop | new start 10 s later, hero `Soaka` restored: xp 38,667 at stop, 38,898 two minutes after restart, kills 1658 to 1668 (continues, no reset) | V |
| Final `didle stop` at 8 h | rc 0 in 6 s, process list empty (0 bundle processes left) | V |
| Token in any log | 0 hits: the full-folder scan (every file of the data folder except `watch.token` itself, rotated log included, plus the launcher console file) found 0 occurrences of the token value and 0 `?t=`/`&t=` link patterns, in all 48 samples and at the end. `didle.log` now says "run didle open for the login link (it holds your access token, so it is not written to the log)". `watch.token` itself is mode 0600 | V |
| d2bot.log size and rotation | rotated once at 10,485,657 bytes (about 5.6 h after the first start) into `d2bot.log.1`; live file 4.9 MB at the end; total log folder 15.4 MB; rotation file count 1 of the 3 allowed (the 3-file cap itself was not reached, U); log mode 0600. Growth about 1.8 MB/h | V |
| RSS (MB, min to max over 52 process samples) | didle 15 to 22, d2dview 14 to 23, d2bot (supervisor) 22 to 41, d2bot (bot) up to 120, d2d 532 to 779 (new engine per game). No upward trend beyond noise except the bot at 83 to 120 (U whether it plateaus; it drops with each restart) | V |
| Threads, fds (max) | didle 21 / 13, d2dview 17 / 10, d2bot 24 / 18, d2d 8 / 27: flat | V |
| Data folder | 2.5 MB at start, 34.5 MB at the end | V |

## Pass criteria

No crash: pass. No orphan after stop: pass (stop and final stop both leave none). Orphans after kill -9: d2dview and d2d remain until the next start, which sweeps them: pass for the sweep, note the 5 min window (U how long if nobody starts again). Token count 0: pass. Log files within cap: pass. Hero progress continues across the stop and the kill: pass.

## Follow-ups (nothing changed here)

1. After kill -9 the d2d engine and d2dview are left running with no launcher and no bot (`d2d` keeps its ~700 MB); only the next start or a manual kill removes them. If wanted, d2dview and d2d could get a parent-death signal like the bot.
2. `--background` leaves the caller's process group: a supervisor that tracks the process group (agentrun) must use `didle stop`.
3. d2bot logs "invariant town-thrash" 206 times and "invariant field-entry-no-kit" 80 times, "action failed" 167 times in the retained logs: behaviour, not plumbing (U meaning).

## Cleanup (V)

Soak folder deleted (it held the token and a 1.4 GB game copy); the daemon was stopped by `didle stop`; `tools/agentreap.sh linsoak4` and `--list`: nothing left; no instance i0 or other instance touched.
