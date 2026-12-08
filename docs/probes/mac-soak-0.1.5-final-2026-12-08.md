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
| 2 | No stall: xp or kills advance, no stall over 1 h | PASS | kills 142 (09:37) to 2844 (17:17), 2702 in 7 h 40 min = about 352 per hour; every 10-min interval is positive (smallest +12 at 16:47 to 16:57); clvl 3 to 10; areas seen 1, 2, 3, 4, 8, 9 | V (progress.log) |
| 3 | Bounded memory, no steady climb across restarts, no repeated watchdog | PASS | d2d RSS 462 to 870 MiB per game (script max 891312 kB), far under the 3072 MB limit, resets with each new d2d pid; bot (second d2bot process) 119 MiB at sample 1, 163 at sample 10, 188 at sample 48: about 4 MiB/h after the first 2 h, last 4 samples flat at 187 to 188; `didle` 20 MiB and `d2dview` 22 to 25 MiB flat. Watchdog firing: not seen in samples, bot log not read | V (samples.log ps lines) |
| 4 | No death spiral: single-digit deaths, no repeat spot | PASS | deaths 0 in 40 samples, then 1 from the 16:47 sample on (clvl 10, area 2) and still 1 at 17:17; no repeat. Cause and exact line: NOT read, the bot log copy is absent | V (count) / U (cause) |
| 5 | Clean stop | PASS | `stop exit 0` 17:15:41, no bundle process at 17:16:01 | V (samples.log) |
| 6 | Data and log folder under about 100 MB, logs rotate | PASS | `bot.log` grew to 9917 kB at 13:57 and was 256 kB at 14:07 (rotation, V in progress.log), 7822 kB at the end; the soak's own data dir was 41 MB (`du` on the M4, reported by the operator, not in the copied files, U for the copy). Free disk on the M4 fell 36.4 to 27.7 GB over 8 h (samples: 37453 to 28567 MB) but that is the earned-run jobs under `~/maclab/runs` (20 GB), not the soak | V (log sizes) / U (du) |

## Things to know

- d2d pids: 29 distinct d2d pids in 48 samples (V), so at least 28 d2d restarts, in line with the fresh-game cycle of the first read (about one per 13 min). The sampler's `relaunch=` counter (`relaunch reason=` lines in the current `bot.log`) is 0 in every sample, so either those restarts are not logged under that string or the counter pattern is wrong (U); do not cite it as "zero relaunches". The earlier-log part before the rotation is also gone from the current file.
- The one death at clvl 10: which monster or area, and whether it was a normal fight loss, is U (needs `bot.log` from the M4: look for the death line near 16:40 to 16:47 EST).
- Hero progress is slow because the soak is real time: clvl 10 in 8 h (the Linux 0.1.4 soak also ended at clvl 10, 3 deaths).

## Verdict

The 8 h soak gate is MET on macOS for 0.1.5: criteria 2 to 6 PASS on read evidence, criterion 1 PASS on status and heartbeat. Still unproven: panic or fatal lines in the bot log, the cause of the one death, the real d2d restart count and reasons, and the `needs-attention` cause. NOT proven by this soak: that the packaged app's Characters page listed the hero during the run (the smoke test #2461 covers that). The script verdict stays UNKNOWN for 4 of 6 until a run on a bundle with macsoakfix (#2482).
