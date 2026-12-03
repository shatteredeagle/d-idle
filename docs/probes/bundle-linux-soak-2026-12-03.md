# Linux bundle 8 hour soak, didle 0.1.3 (2026-12-03, card linsoak, TASK-1548)

> status: current. Soak of the PUBLISHED pre-release `didle-0.1.3-linux-x86_64.tar.gz` on the worker host, real d2d and bot, game files copied from the earlier drills (no download). Tags: V = seen in this run (how), U = unverified. Continues [bundle-drill-0.1.3.md](bundle-drill-0.1.3.md); the stale-pid case is finding F4 of [the security review](../reviews/standalone-security-review-2026-12-03.md). Raw samples were in a scratch folder (deleted: it held the dashboard token).

## Setup (V)

- `gh release download didle-v0.1.3` from the public repo; `sha256sum -c SHA256SUMS` all OK; the tarball hash equals the one in `MANIFEST.json`; `didlesign verify` printed "ok: signature and schema-2 manifest".
- Unpacked into a fresh folder under the lab dir (not /tmp); game folder = plain copy of the earlier drills' 1.14d folder. Hero `Soaka`, Sorceress (class index 4), no cheats, no memory writes (`writes after start: 0`). Hidden instances were not involved (SDL dummy drivers, no window). One process group, nice 19 by the lab wrapper's rules, started through `tools/agentrun.sh` with a TTL.
- Wall time 00:23:49 to 08:24:28 EST (8 h 0 min).

## The brief did not match 0.1.3 (V)

The published 0.1.3 Linux launcher has NO `--background`, `status`, `stop`, `open` or `autostart` (`flag provided but not defined: -background`; `didle status` falls into the first-run wizard). Those commands are on main (card didlebg) and ship in a later release. So the soak ran the way a 0.1.3 user does: `didle --game G --name Soaka --class 4` in the foreground (stdin null, console to a file), later starts with no arguments, stop by SIGINT to the launcher (Ctrl+C). `didle status --json` could not be sampled; the launcher's own `data/state.json` (pid, dashboard, ports, started; no heartbeat in 0.1.3) and the hero API were sampled instead.

## Results

| Question | Result | Tag |
|---|---|---|
| Ran 8 h | yes; the launcher never exited by itself, no crash of didle, d2dview or d2bot (their pids stayed the same until the planned stop) | V (`proc.samples`, 96 samples every 5 min) |
| d2d restarts | 112 times the engine exited and was started again: every one is the bot's own "Save and Exit requested (chicken / leave game)" followed by "leave: re-entered the game" (112 and 112 in `d2bot.log`), i.e. the leveling loop's "fresh game" cycle (about every 5 to 15 min), NOT a crash. No signal, panic or segfault line. The RSS watchdog (default 3072 MB) never fired (d2d max 835 MB) | V |
| Watchdog hits | none | V |
| Memory trend (leak?) | didle 12 to 19 MB, d2dview 13 to 19 MB (small rise, within noise), d2bot 83 to 121 MB over 4 h (slow rise, U whether it plateaus; resets with the restart at 4 h), d2d 524 to 835 MB per game (it is restarted every few minutes, so no long-run leak shows) | V numbers, U for a leak in d2bot |
| FDs, threads | didle 10 fds / 20 threads max, d2bot 17 / 23, d2d 27 / 7: flat | V |
| Stop at 4 h | SIGINT at 04:26:18: launcher exited rc=0 in 7 s, after-stop process list empty (no orphans of didle, d2bot, d2dview, d2d under the bundle) | V (`post-stop.procs`) |
| Restart with no arguments | settings and hero restored; xp continued (37.6k at 04:25, 46.4k at 05:25) | V (`hero.csv`) |
| Final stop at 8 h | SIGINT: rc=0 in 5 s, process list empty | V |
| Hero progress | level 1 to 10 in 8 h (xp 315 to 63.5k), Blood Moor, Cold Plains, Burial Grounds, Den of Evil, Stony Field; 0 deaths seen in the minute lines; stash gold 2258. The bot logs "combat no bound attack skill, swinging the basic attack" 15,285 times (no skill bound at these levels) and "nav stuck" 291 times | V |
| Log growth | `d2bot.log` 14.4 MB in 8 h (about 1.8 MB/h, no rotation seen; 0600); whole data folder 33.6 MB at the end (saves, map cache, logs) | V |
| Token in the first-run logs | YES, a finding: `d2bot.log` line 9 holds the full login link `...watch?t=<token>` ("watch: token created in ...; open http://127.0.0.1:PORT/watch?t=..."), the redaction filter did not catch it; and the launcher's own console output prints the link even when stdout is a file (0.1.3 has no terminal check). The file is mode 0600 | V (grep for the token value; the value is not recorded here) |

## F4, reused or stale pid (V, nearest equivalent)

See the section below (filled from the F4 script run in a copy of the drill folder).
