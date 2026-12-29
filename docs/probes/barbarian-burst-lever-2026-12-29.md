# Barbarian potion-burst lever probe, 2026-12-29

> status: lever night judged, control night RUNNING (results pending). Card TASK-76153. Not a G1 attempt: no gate reading comes from this page.

Question: does raising `bot.potionBurstN` from 5 (default) to 7 help the earned Barbarian on `level.fresh-andariel-bar-b`? Tags: V = verified from a named file on the worker host, U = unverified.

## LEVER night (judged)

Setup (V: the night's MANIFEST.json and ARM.txt in the run directory `exp-bar-burst7-lever-2026-12-29`):
- Arm `bar-burst7`, row `level.fresh-andariel-bar-b`, class Barbarian, seeds 129455 to 129458, pin `f7fafdfd41`, cap `ANDY_CAP_VMIN` 2000 virtual minutes.
- Knobs: `bot.potionBurstN` (7, default 5) and `bot.deathPauseResumeMin` (30). Both appear in each run's `*.effcfg.json` (V; key names found, values not re-read per seed).
- No stop-loss and no kill rule (V: manifest claim).

Result (V: each run's `run.log`, `RUN.txt` and `out/results.json`): GREEN 0, RED 1, BLOCKED 3.

| Seed | Outcome | vmin | clvl at end | Label |
|---|---|---|---|---|
| 129455 | RED: invariant `potion-not-drunk`, wanted 0 hits, got 1 | 1865.1 | 18 | Earned, writes after start 0 |
| 129456 | BLOCKED, stopped at the cap, no result written | 2004 | 18 | Unverified |
| 129457 | BLOCKED, stopped at the cap, no result written | 2001 | 18 | Unverified |
| 129458 | BLOCKED, stopped at the cap, no result written | 2009 | 19 | Unverified |

The three BLOCKED arms are censored by the deliberate cap (run.log line "stopped at the ANDY_CAP_VMIN cap, deliberate"; "run not judged"). They are not RED and tell nothing about what they would have done after the cap. In seed 129455 the assertions were `no_writes` ok, `boss_killed` ok, `potion-not-drunk` failed (V: results.json asserts).

### Counts from the bot logs (V: `out/*.bot.log.zst`, decompressed with `zstd -dc`)

Patterns, so the numbers can be redone:
- Deaths: the `deaths` field of the last `"msg":"minute"` line (a running counter). Cross-check: lines with exactly `"msg":"dead"` (count of death polls, which can fire twice for one death, so it runs higher than the counter).
- Burst events: lines with `"msg":"guard: potion burst` (each is a town portal taken instead of another potion).
- Andariel kill: lines with `"msg":"combat kill"` and `"monster":"Andariel"`.
- clvl: the `clvl` field of the last `minute` line.

| Seed | Deaths (final counter) | `"msg":"dead"` lines | Burst lines | Andariel kills | clvl |
|---|---|---|---|---|---|
| 129455 | 17 | 22 | 68 | 1 | 18 |
| 129456 | 15 | 17 | 41 | 0 | 18 |
| 129457 | 14 | 18 | 66 | 0 | 18 |
| 129458 | 18 | 20 | 51 | 0 | 19 |

Corrections to earlier rough numbers: the burst line counts (68, 41, 66, 51) match. The earlier death counts (1, 1, 4, 3) were wrong; the counter shows 14 to 18 deaths per arm. The earlier note that no arm killed Andariel is also wrong: seed 129455 killed Andariel once (combat kill line at 11:14 log time, results.json `boss_killed` ok, "stopped_on boss_killed + 90 s"). It is RED only because of the invariant, so it is an earned kill with one undrunk-potion hit, not a clean run. Seeds 129456 to 129458 have no Andariel kill.

Burst lines in every arm show the knob fires (V: text "7 drinks in 20s" in seed 129455). Whether 7 changes deaths or kills is not shown here (see below).

## CONTROL night (RUNNING, results pending)

Setup (V: `bar-burst5-control-2026-12-29.json` and the run directory `exp-bar-burst5-control-2026-12-29`): arm `bar-b`, same row, `bot.potionBurstN` left at the default 5, `bot.deathPauseResumeMin` 30, seeds 129459 to 129462, pin `71faa4268c` (current main, kitfloor merged), same cap 2000 vmin.

Status when this page was written: running, three of four seed directories exist, first seed at clvl 4 (V: its run.log). No result is judged yet. Results table to be added when the night lands:

| Seed | Outcome | vmin | clvl | Deaths | Burst lines | Andariel kills |
|---|---|---|---|---|---|---|
| 129459 | pending | | | | | |
| 129460 | pending | | | | | |
| 129461 | pending | | | | | |
| 129462 | pending | | | | | |

The comparison is confounded: the lever night ran on pin `f7fafdfd41`, the control on `71faa4268c`, so any difference mixes the knob with every change merged between the pins.

## What is not known

- Whether 7 helps. There is no control result yet, and once it exists the pin change still confounds it (U).
- Whether the lever arms would have killed Andariel past the cap: three were censored (U).
- With one judged seed and a one-hit invariant failure, no rate or difference can be claimed.
- Whether the death counts (14 to 18 per arm) are high or normal for this row on either pin: no baseline at default 5 on the same pin exists yet (U).
