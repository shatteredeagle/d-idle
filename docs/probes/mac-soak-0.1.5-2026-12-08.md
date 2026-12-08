# Mac 8 hour soak of didle 0.1.5: read of the samples (2026-12-08, card macsoakread, TASK-19900)

> status: current. Offline read of the copied `samples.log` of the run described in [soak-mac-2026-12-08.md](../process/soak-mac-2026-12-08.md) (card soakmac1208). Nothing was run on the M4. Tags: VERIFIED (how) or UNVERIFIED.

## What the folder contains

VERIFIED (`ls` of the copy): ONE file, `samples.log` (1306 lines, 48 samples at 10 min, written by `tools/macsoak.sh`). There is no bot log, no `d2bot.log`, no crash report, no exit codes and no stderr of the bundle: the soak folder only holds `didle status --json` (fields: running, level, summary, heartbeat_age_sec, game, hero state, attention, ports; NO xp, kills, deaths, clvl or area) and `ps` lines (pid, RSS, elapsed, command). Everything below is therefore read from process lists, plus code and older soak docs.

## Raw facts

- VERIFIED (samples.log): start 00:14:40, 48 samples, `stopping` 08:14:44, `stop exit 0` 08:14:48, `after stop: no bundle process left` 08:15:08. Every sample says `running: true`, `game: ok`, `level: needs-attention` (attention 1 or 2 all along, same as the Linux 0.1.4 soak, whose attention items were never inspected either), heartbeat age 1 to 5 s. Hero state is `recovery` in 2 of 48 samples.
- VERIFIED: the launcher (pid 83370), `d2dview` (83498), the bot supervisor (83501) and the bot (83708) keep the same pid the whole run. Only d2d changes pid: 38 distinct pids (awk over the `d2d` lines of the 48 samples). The peak RSS is 954.75 MiB (= 977 decimal MB; the brief's 977 is the same number).

## Q1: designed churn or crashes

Answer: very probably the designed fresh-game cycle. Not provable from this folder (UNVERIFIED), because no log or exit code was kept.

- VERIFIED (cmd/d2bot/d2dbackend.go line 343, cmd/d2bot/adapters.go `cycler.NewGame`): the bot's restart hook is `Cycler.NewGame`, which leaves the game and starts a new one; on the d2d backend that means a new d2d process. `docs/bot-small.md` (read) says "The d2d backend restarts the process without a menu poll".
- VERIFIED (docs/research/adaptive-restart-design-2026-12-03.md section 1, read): the triggers are a save point (20 min `bot.savePointMin`, because the game writes the .d2s only on Save and Exit), drought (8+2 min without a kill), dry area (monsters do not respawn within a game; floor 5 min), stall, chicken/leave, and a recycler with 30 min floor that "effectively never" fires. A mean life of 13 min fits a mix of savepoint, drought and dry-area exits (UNVERIFIED which dominated).
- VERIFIED (docs/probes/bundle-windows-soak-2026-12-03.md and bundle-linux-soak-2026-12-03.md, 0.1.4 linux): 54 d2d pids in 8 h on Windows, 139 `re-entered the game` lines on Linux 0.1.4, all "by design", 0 watchdog kills. So 38 pids on the Mac is lower than both (and 38 is a LOWER BOUND here: games shorter than 10 min can fall between samples; the elapsed times of pids seen are 0:03 to 31:50, mean about 8 min, UNVERIFIED as an estimate).
- Evidence against crash loops: the bot pid never changed (a d2d crash would normally make the bot log and re-enter, but the bot survives that too, so this is weak). The supervisor that restarts d2d on a RSS above 3072 MB (`cmd/didlebundle/watchdog.go`) could not have fired: max 955 MiB.
- To make it VERIFIED someone reads the bot's `d2bot.log` on the M4 for `relaunch reason=` lines (savepoint, newgame, recycle, gamelost) and `Save and Exit requested` counts; `gamelost` or `failsafe-restart` would be the crash signature. The folder copied here does not have it (the log lives in the bundle's data folder under Application Support).

## Q2: memory

- d2d: VERIFIED (samples). RSS resets per game, no leak across restarts. Within a game: pid 40666 (the longest, 31:50 elapsed) 747, 838, 920, 955 MB at 10-min steps (about +10 MB/min growth after an area load, within one game, UNVERIFIED if it plateaus); others 628 to 774, 652 to 771, 775 to 857. Three pids fall between samples (654 to 306, 874 to 824, 891 to 841: macOS memory compression, UNVERIFIED). New engines start around 260 to 310 MB and reach 750 to 900 MB in a few minutes of play; 0.1.3 Windows saw about 545 MB steady plus steps. Per-game peak is mostly 600 to 950 MB; the 3072 MB limit is 3x the peak.
- bot (pid 83708): VERIFIED (least squares over the 48 `d2bot` rows above 60 MB). 116 MiB at 10 min, 188 at 6 h 50 min (max), 173 at 8 h. Slope over the whole run 7.2 MiB/h; first 3 h 15.7 MiB/h; hours 3 to 7 5.4 MiB/h; it fell 188 to 167 between 07:04 and 07:44 (GC or macOS compression, UNVERIFIED which), then rose to 173. Not monotonic and decelerating, so it looks like warm-up plus plateau, not a steady leak. UNVERIFIED projection for 24 h: linear at the whole-run slope gives about 173 + 16 * 7.2 = 290 MiB; at the late slope 5 MiB/h about 255 MiB; plateau about 190 to 200 MiB. All far below the bot's own heap limit (`bot.heapLimitMB` 4096, docs/knobs.md) and the Linux 0.1.4 bot max of 120 MB (that run was 8 h, rotated at game restarts: the bot there dropped on each restart; here the bot process never restarts, so the numbers are not directly comparable).
- didle 16 to 19 MiB, d2dview 20 to 24 MiB, supervisor 20 MiB: flat (VERIFIED, samples).

## Q3: the soak gate

- VERIFIED (docs/contracts/soak-gates.md line 149): the ladder is Gate 0 drills, Gate 1 2 h soak, Gate 2 8 h soak (profile m24), Gate 3 24 h soak, on a hidden d2d slot; "Cheated gold or levels never count". That is the d2d lab gate ladder (ADR 0013, 0015). The per-OS bundle soak is a release check with its own pass list in [soak-mac-2026-12-08.md](../process/soak-mac-2026-12-08.md) (same criteria as the Linux 0.1.4 soak); the pass record for the per-OS soaks is a probe doc `docs/probes/bundle-<os>-soak-<ver>-<date>.md` (Linux 0.1.3, 0.1.4, Windows 0.1.3 exist) and the verdict section of the process doc. I found no doc that names a per-OS gate in the release checklist beyond these (UNVERIFIED that none exists).

| criterion (soak-mac-2026-12-08.md) | result | tag |
|---|---|---|
| 1 No crash, status running with a heartbeat at every sample | met: 48 of 48 running, heartbeat 1 to 5 s. Not met in the strict part "no panic or fatal line in the bundle's logs": logs not in the copy | VERIFIED (samples) / UNVERIFIED (logs) |
| 2 No stall: xp or kills advance (stall over 1 h fails) | NOT PROVEN: no xp or kills in the samples. Indirect: the bot kept relaunching d2d every 13 min and the hero state was `recovery` in only 2 samples | UNVERIFIED |
| 3 Bounded memory, no steady climb across restarts, watchdog not firing | met for d2d (no climb across restarts, max 955 MiB, the 3072 MB limit never near); bot slope 7 MiB/h decelerating, not a clear plateau yet | VERIFIED (samples) |
| 4 No death spiral: deaths in single digits, no repeated spot | NOT PROVEN: no death data in the samples | UNVERIFIED |
| 5 Clean stop: `didle stop` returns 0, no bundle process left | met: `stop exit 0`, 08:15:08 none left | VERIFIED |
| 6 Disk and log folder under about 100 MB, logs rotate | NOT PROVEN: the samples do not record the data folder or log sizes (the Linux soak did) | UNVERIFIED |

Verdict: the plumbing criteria (1 partly, 3, 5) pass; the progress criteria (2, 4) and the disk criterion (6) are not proven by this folder, so the soak does not yet meet the gate. The bot ran from the bundle that predates the Characters save-folder fix (bot commit ebda1f185474), so the hero's saves may also not have persisted correctly (UNVERIFIED, not read here).

## Not proven, and what to do

1. Hero progress: not recorded. Read `d2bot.log` minute lines (clvl, xp, kills, deaths, areas) from the bundle data folder on the M4 (read-only `scp`), or rerun with a driver that also copies `didle status` hero fields, `du` of the data folder and the log size (the Linux driver did).
2. d2d exit reasons: count `relaunch reason=` lines in the same log (proves Q1).
3. Whether the bot RSS plateaus: only a longer run (or reading `heap` lines in the log) answers.
4. A rerun on a bundle with the save-folder fix is needed before the Mac gate is called passed; this run is plumbing evidence only.
