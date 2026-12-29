# Barbarian potion-burst lever probe, 2026-12-29

> status: lever night judged, control night judged (all four arms cap-stopped, BLOCKED). Card TASK-76153. Not a G1 attempt: no gate reading comes from this page.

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

## CONTROL night (judged: all four arms BLOCKED, cap-stopped)

Setup (V: `bar-burst5-control-2026-12-29.json`, the run directory `exp-bar-burst5-control-2026-12-29` and each run's `RUN.txt` on the worker host): arm `bar-b`, row `level.fresh-andariel-bar-b`, class Barbarian, `bot.potionBurstN` left at the default 5, `bot.deathPauseResumeMin` 30, seeds 129459 to 129462, pin `71faa4268c` (current main, kitfloor merged), cap `ANDY_CAP_VMIN` 2000, no stop-loss.

Outcome (V: `RUN.txt` lines "CAPPED at virtual minute N", "rc 3 (stopped at the ANDY_CAP_VMIN cap, deliberate)", "GREEN 0 RED 0 BLOCKED 1"; `results.json` status BLOCKED, reason "no result written (slot or runner failed: exit status 143)", label Unverified; "snapkeep: run not judged, nothing promoted" in the run directory). All four arms were stopped by the deliberate cap and judged BLOCKED/Unverified. No arm is RED or GREEN.

Counts, same patterns as the lever night (V: `zstd -dc out/*.bot.log.zst`; deaths and clvl from the last `"msg":"minute"` line; bursts by `grep -c '"msg":"guard: potion burst'`; kills by `"msg":"combat kill"` plus `"monster":"Andariel"`; dead polls by `grep -c '"msg":"dead"'`):

| Seed | Outcome | vmin | clvl | Deaths (counter) | `dead` lines | Burst lines | Andariel kills |
|---|---|---|---|---|---|---|---|
| 129459 | BLOCKED, cap | 2013 | 17 | 19 | 26 | 81 | 0 |
| 129460 | BLOCKED, cap | 2020 | 18 | 9 | 9 | 64 | 0 |
| 129461 | BLOCKED, cap | 2007 | 16 | 11 | 12 | 67 | 0 |
| 129462 | BLOCKED, cap | 2015 | 19 | 8 | 9 | 47 | 0 |

Note on clvl: the last minute line gives 17 for seed 129459 and 19 for seed 129462 (V, re-read), not the 15 and 18 from an earlier rough grep; the other two match.

## LEVER (7) vs CONTROL (5): a read, not a result

| | Lever, `potionBurstN` 7 | Control, `potionBurstN` 5 |
|---|---|---|
| Pin | `f7fafdfd41` | `71faa4268c` |
| Arms that killed Andariel | 1 of 4 (seed 129455, RED on one invariant hit) | 0 of 4 |
| Deaths per arm (counter) | 17, 15, 14, 18 | 19, 9, 11, 8 |
| Arms stopped by the cap | 3 of 4 | 4 of 4 |
| Burst lines per arm | 68, 41, 66, 51 | 81, 64, 67, 47 |

Read this table with care:
- The pin differs (kitfloor merged between the nights), so the knob is mixed with every change between the pins.
- n is 4 against 4, and almost all runs are censored by the cap, so no rate, difference or significance can be claimed.
- Deaths were lower on the control pin in three of four arms, but with this n and the pin change that is not attributable to the knob (U).
- The one Andariel kill in the lever night does not show 7 helps: it is one arm and an invariant failed in it.

## What is not known

- Whether 7 helps. The control ran on a different pin, so the comparison is confounded (U).
- A same-pin comparison does not exist; it needs both values on one pin (U).
- Why 3 of 4 lever arms and all 4 control arms ran to the 2000 vmin cap without an Andariel kill: not examined here (U).
- Whether the lever arms or control arms would have killed Andariel past the cap: all were censored except one lever arm (U).
- Whether 8 to 19 deaths per arm is high or normal for this row: no same-pin baseline beyond this control night (U).
