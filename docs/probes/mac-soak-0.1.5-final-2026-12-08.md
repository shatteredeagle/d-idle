# Mac 8 h soak of the final signed 0.1.5 bundle (M4, 2026-12-08)

> status: record. Supersedes the plumbing-only read in [mac-soak-0.1.5-2026-12-08.md](mac-soak-0.1.5-2026-12-08.md), whose bundle predated the Characters save-folder fix. Criteria: [soak-mac-2026-12-08.md](../process/soak-mac-2026-12-08.md). Tags: V = verified (how), U = unverified.

## Run

- Bundle: signed darwin-arm64 0.1.5, bot commit `6c25da7b9` (includes the Characters save-folder fix); `macsoak.sh`, hero Soakm Sorceress, no cheats, 1x wall clock, one slot of the M4.
- 2026-12-08 09:15:32 to 17:15:41 EST (8 h), 48 samples every 10 min; `stop exit 0`, `after stop: no bundle process left` at 17:16:01.
- Evidence (copy of the run folder on the worker host, outside the repo): `run-20261208-0915/samples.log` (macsoak.sh: status JSON plus `ps` per sample), `progress.log` (47 lines), `verdict.txt`, stdout log. All numbers below were recomputed from those files by parsing them (V), not taken from a summary.
- `progress.log` comes from a read-only sampler (`progress.sh`) I ran beside the soak. It is NOT part of `macsoak.sh`. The script could not find the packaged bot's `bot.log` (fixed later in macsoakfix #2482), so its own verdict is `1-no-crash=UNKNOWN 2-no-stall=UNKNOWN 3-memory=PASS 4-deaths=UNKNOWN 5-clean-stop=PASS 6-disk=UNKNOWN`: UNKNOWN for 4 of 6. The progress criteria are judged here from the sampler, which reads the bot's own `minute` log line (V: file read).

## Criteria

| # | criterion | result | evidence | tag |
|---|---|---|---|---|
| 1 | No crash: running with a fresh heartbeat at every sample, no panic or fatal line | PASS on status; logs U | 48 of 48 samples `running: true`, `game: ok`, heartbeat age 0 to 5 s, same pid 39341 throughout (no supervisor restart). Level is `needs-attention` in every sample (attention counter 1 or 2; cause not read, not a crash). The bot log copy is not in the folder, so "no panic line" is not read | V (samples.log) / U (logs) |
| 2 | No stall: xp or kills advance, no stall over 1 h | PASS on throughput; PROGRESSION-STALLED on level | Kills rose in every 10-minute interval (2702 in 7 h 40 min, about 352 per hour), but the hero reached clvl 10 at 15:16:41 and gained no further level in the last 119 minutes (98 and 89 minutes for clvl 8 to 9 and 9 to 10; xp per kill 41 in hour 1, 15 in hour 7; 54 % of the time in Blood Moor from 12:15). One planner stall, 16:51:56 to 16:58:21 (6 min 25 s, the '119 lines' are this one episode): no eligible reachable leveling area for level 10 (kit floor plus 150 s ban, gold 8). The hero was weak: max life 49 and Fire Bolt 1 at clvl 10, no `auto-alloc` line, because no plan was chosen so no points were spent: a soak artifact (the soak did not use the plan picker). Analysis: [soak-stall-analysis-2026-12-08.md](../research/soak-stall-analysis-2026-12-08.md) | V (progress.log, botlogs) |
| 3 | Bounded memory, no steady climb across restarts, no repeated watchdog | PASS | d2d RSS 462 to 870 MiB per game (script max 891312 kB), far under the 3072 MB limit, resets with each new d2d pid; bot (second d2bot process) 119 MiB at sample 1, 163 at sample 10, 188 at sample 48: about 4 MiB/h after the first 2 h, last 4 samples flat at 187 to 188; `didle` 20 MiB and `d2dview` 22 to 25 MiB flat. Watchdog firing: not seen in samples, bot log not read | V (samples.log ps lines) |
| 4 | No death spiral: single-digit deaths, no repeat spot | PASS | one death at 16:39:15 (Fallen, Cave Level 1, poverty farm; the 16:47 sample only shows it late, the sampler lags); no repeat | V (`death autopsy` in botlogs) |
| 5 | Clean stop | PASS | `stop exit 0` 17:15:41, no bundle process at 17:16:01 | V (samples.log) |
| 6 | Data and log folder under about 100 MB, logs rotate | PASS | `bot.log` grew to 9917 kB at 13:57 and was 256 kB at 14:07 (rotation, V in progress.log), 7822 kB at the end; the soak's own data dir was 41 MB (`du` on the M4, reported by the operator, not in the copied files, U for the copy). Free disk on the M4 fell 36.4 to 27.7 GB over 8 h (samples: 37453 to 28567 MB) but that is the earned-run jobs under `~/maclab/runs` (20 GB), not the soak | V (log sizes) / U (du) |

## Things to know

- d2d pids: 29 distinct d2d pids in 48 samples (V). The sampler's `relaunch=0` was a log-phrase mismatch. The real count from the botlogs is 146 `relaunch` lines (chicken 72, leave 46, new game 21, savepoint 4, failsafe restart 3), 21 `new game requested`, 3 failsafe restarts, 0 panics (V: botlogs in the run's cache folder; `panics=0` in 479 minute lines, no ERROR line besides the failsafe pause at 16:53:10). These are designed fresh-game cycles.
- Hero progress was slow because the points were not spent and the gates kept a 49-life hero in level 1 to 4 fields; real time explains only the clock.

## Verdict

Gate verdict for 0.1.5: plumbing PASS (no crash, no panic, bounded memory, clean stop, disk, one death); progression NOT demonstrated by this soak. Rerun with a plan chosen (and after the default-plan card, user decision 2026-12-08: the app auto-picks the class default plan when none is chosen) for the progression claim. NOT proven here: that the Characters page listed the hero (smoke test #2461). The script verdict stays UNKNOWN for 4 of 6 until a run on a bundle with macsoakfix (#2482).
