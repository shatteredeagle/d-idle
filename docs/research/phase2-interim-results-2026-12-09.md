# Phase 2 interim results, 2026-12-09 (09:00 EST)

> status: interim snapshot, n is below 4 for most treatment arms; read-only analysis. Design: `docs/research/phase2-next-arms-2026-12-08.md`, `docs/research/gates-synthesis-2026-12-08.md`. No default is recommended for a flip here.

> engine note (card forkflip, 2026-12-09 16:45 EST): every run in this document ran on lab engine `d7e6d7769` (`d2d.rebase-20261130-d7e6d776-linuxbuild`). The lab default `d2d.current` now points at the `didle/rebase-20261208` line (`e1c33aac0`); runs after the flip are a different engine (monster think fixes, the ladder unique pick in single player, ground item timers) and are compared only through the control seeds in `docs/probes/fork-flip-2026-12-09.md`. No number below is changed.

Tags: V = read from a run output (job id or run dir), U = unverified or derived by me. Times are EST. vmin = virtual minutes at run end (`boss_killed + 90 s`). Source of every run row: `python3 ~/.cache/earnedrun/compare.py --refresh` (V), checked against each run's `results.json`.

## 1. Correction first: two "not killed" rows are classifier artifacts

`compare.py` and the phase2 driver count a kill only from a `boss run ... killed:true` line for Andariel in the bot log (V, compare.py line 22). Two runs show `killed=False` but their `results.json` has the `boss_killed` assert true and status GREEN:

- Paladin potion seed 2780, job 20261209-001039-30d2ed-3ab50b (V): the assert got `combat kill boss=true class=156 ... monster=Andariel ... xp=345`, vmin 379.6, clvl 18, deaths 0, writes 0. The bot log shows Andariel at `lifePct 43` at 00:30:03, then `boss run cancelled from outside ... cause "bot: unspent points, calm moment"` (the boss run was interrupted, so it logged `killed:false class:void`), then the kill line; the run stopped itself at kill + 90 s ("stopped_on boss_killed + 90 s"). Answer to "why": it was not out of time, not a death, not stuck: Andariel died, the boss-run bookkeeping line just never said so. The driver's own line "Andariel=NO KILL" has the same cause.
- Sorceress nofloor seed 2749, run dir `~/d2d-lab/phase2/runs/level.fresh-andariel-sorc-b-nofloor-2749` (V): assert `killtime area=37 ... monster=Andariel`, GREEN, vmin 1261.5, clvl 18; the bot log has several `boss run ... killed:false` lines (retreat and re-attack cycles) and no `killed:true` one.

The official verdict (the scenario assert) is the kill. Both are counted as kills below. Fix owed (not done here, I own only this doc): count a kill from the `boss_killed` assert, not from the bot-log line (U: whoever owns `~/.cache/earnedrun/compare.py` and the driver).

## 2. Per-arm table (kills corrected)

All runs: label Earned, writes after start 0 (V, compare.py output). clvl = at kill. Quartiles are min / Q1 / median / Q3 / max of vmin over kills (U, inclusive method, computed by me from the V rows).

| Arm | n | kills | deaths (sum, per run) | vmin quartiles | clvl | hosts |
|---|---|---|---|---|---|---|
| Paladin control `level.fresh-andariel-b` | 9 | 9 | 0 | 372 / 444 / 456 / 457 / 463 | 18 all | M4 x9 |
| Paladin `-nofloor` | 3 | 3 | 0 | 394 / 404 / 413 / 435 / 457 | 18 | M4 x2 (413, 394), Linux x1 (457, seed 2742) |
| Paladin `-potion` | 2 | 2 | 0 | 380 / 388 / 396 / 405 / 413 | 18 | M4 x2 |
| Paladin `-chicken` | 2 | 2 | 0 | 565 / 578 / 590 / 603 / 616 | 18 | M4 x2 |
| Sorc control `level.fresh-andariel-sorc-b` | 4 | 4 | 5 (1,1,2,1) | 1931 / 2104 / 2259 / 2368 / 2402 | 18 all | M4 x4 |
| Sorc `-nofloor` | 4 | 4 | 16 (3,4,6,3) | 1262 / 1389 / 1562 / 2007 / 2950 | 18,20,19,18 | M4 x1 (1693), Linux x3 (2950, 1431, 1262) |
| Sorc `-potion` | 4 | 4 | 10 (1,6,2,1) | 1859 / 1987 / 2325 / 2930 / 3859 | 18,20,18,18 | M4 x3 (2030, 2620, 3859), Linux x1 (1859) |
| Sorc `-chicken` | 2 | 2 | 6 (6,0) | 2172 / 2242 / 2312 / 2382 / 2452 | 19,19 | M4 x1 (2452), Linux x1 (2172) |
| Sorc variant `-sorc-c` (OUR variant, not a control) | 5 | 5 (one RED, seed 2731, still killed) | 12 | 1319 / 1362 / 1688 / 1885 / 2457 | 18 to 20 | M4 x5 |

Not counted in the control: Sorc pre-gearScore row sorc-b seed 2722 job 20261208-051328-2b3c08-09ef39 (label Unverified, 6 deaths, vmin 2551; V, listed separately by compare.py). Paladin control build ids: 8 runs `tree-7be77c52ed28`, seed 2628 `tree-d418cd2bdf62`; Sorc control `tree-3d498fa43f1a` (V).

## 3. The build and host confound (must be read before any verdict)

Two separate confounds, both present in every treatment-vs-control comparison:

1. Build: controls ran on `tree-7be77c52ed28`/`tree-d418cd2bdf62` (Paladin) and `tree-3d498fa43f1a` (Sorc); treatments ran on `tree-99a7936a3017` (M4) or `97060de80` (Linux, "builder"). Treatments therefore differ from controls by whatever else changed in the tree, not only by the one knob (V from compare.py `build=`; whether the intervening tree changes touch the route, is U: not diffed here).
2. Host: M4 = macOS build, Linux = Linux engine build of one line. Controls are 13 of 13 M4 (V). Sorc treatments are mostly Linux (nofloor 3 of 4, potion 1 of 4, chicken 1 of 2); Paladin treatments are 1 Linux of 7.

Same-seed pairs across hosts: none (V: seeds never repeat between arms or hosts; a repeat-seed host probe was not run). Same-host pairs inside an arm, the only handle (U, tiny):
- Paladin nofloor: Linux 457 vs M4 413 and 394 (+11 to +16 percent on the Linux host). The Paladin control spread alone (372 to 463, V) covers this, so the host effect is not separable at n=1.
- Sorc nofloor: Linux median 1431 (1262, 1431, 2950) vs M4 1693 (n=1).
- Sorc potion: Linux 1859 vs M4 median 2620 (2030, 2620, 3859): minus 29 percent.
- Sorc chicken: Linux 2172 vs M4 2452: minus 11 percent.
- Linux-host runs also hit wall-time trouble (4 h TTL kills at 17:06 and 21:09 on 12-08, see `~/.cache/earnedrun/phase2/CHANGES.md`, V), so Linux failures to finish are not game outcomes.

Size estimate (U): the sign of Linux vs M4 flips between arms (+13 percent Paladin, minus 11 to minus 29 percent Sorc), and seed-to-seed spread inside one arm is already 10 to 30 percent of the median (Sorc control: 1931 to 2402, Sorc potion: 1859 to 3859). I cannot say the host effect is smaller than about 25 percent on Sorceress vmin, which is the size of every treatment effect seen below. Deaths: Linux Sorc nofloor 4, 6, 3 vs M4 3 (n=1), no host signal readable.

## 4. Verdict per arm (no flip recommended)

Rule in force (user): prior art trusted until a measured failure in OUR lab; Hand-built plans are never reordered; a flip is one card per flip after the full 4 per arm.

- Paladin control: 9 of 9 kills, median 456, tight (IQR 13 vmin). The baseline is solid (V).
- Paladin nofloor: cannot tell yet (n=3). 3 of 3 kills, median 413 vs 456 (about 9 percent faster, within control spread 372 to 463 for two of three seeds). No sign of harm.
- Paladin potion: cannot tell yet (n=2). 2 of 2 kills (after the correction), median 396, no deaths. No sign of harm; sample is too small for speed.
- Paladin chicken: cannot tell yet (n=2), but the only arm with a visible signal: 565 and 616 vs control max 463, about 30 percent slower, both seeds on M4 and the same build as the other treatments, so host does not explain it. Still n=2: worth watching, not a verdict.
- Sorc control: n=4, 4 of 4 kills, median 2259, 5 deaths (1.25 per run) (V).
- Sorc nofloor: cannot tell (confounded). 4 of 4 kills, median 1562 (31 percent below control) but 3 of 4 on the Linux host and 16 deaths vs 5 (4.0 per run vs 1.25), which is the largest deaths gap seen; faster and deadlier together is the pattern a host or build difference could also produce.
- Sorc potion: cannot tell. 4 of 4 kills, median 2325 vs 2259 (no difference), deaths 10 vs 5 (2.5 vs 1.25 per run), the widest spread (1859 to 3859). Nothing to separate from noise at n=4.
- Sorc chicken: cannot tell (n=2). Median 2312 like control, deaths 6 and 0.
- sorc-c: our variant, not a control; 5 of 5 kills, median 1688 vs sorc-b 2259, one RED run. Different question (vitality-first), no comparison drawn.

## 5. Still missing

- Seeds (queue 24 rows, 4 per arm): Paladin nofloor 2743 (1 left), potion 2782 running since 09:00 on M4 and 2783, chicken 2822 and 2823; Sorc chicken 2828 (Linux, running since 05:17) and 2829 (Linux, running since 07:20). All other rows are done (V: `queue.txt`, `driver.log`).
- Not queued (cut by the user at 20:25 on 12-08, backup `queue.txt.bak-before-trim-20261208`): the other arms dmgfix, den1/den8, keep, mercrev, nostaffx, necro (V: CHANGES.md).
- No same-seed cross-host pairs and no treatment-build control: controls on the treatment build (`tree-99a7936a3017` and `97060de80`) would separate the knob from the build and the host. Seeds 2620 to 2628 and 2721 to 2724 are the existing control seeds.
- The classifier fix in section 1.

## 6. Expected completion (U)

Measured: Paladin M4 runs take 20 to 50 min wall each (2780 20 min, 2820 41 min, 2821 29 min; V driver.log). Sorc M4 runs 1.6 to 3 h; Sorc Linux-host runs 3.4 to 7.8 h (2749 3.7 h, 2827 7.8 h). The M4 has one slot; the Linux host has load 22 at 09:04 against the driver gate of 14, so the driver will not start new Linux jobs for now.
- Paladin rows left (2782 to 2783, 2822, 2823 and 2743 if placed on M4): about 4 to 5 serial M4 jobs of 20 to 50 min: done about 12:00 to 13:00 EST.
- Sorc chicken 2828 and 2829: started 05:17 and 07:20; at 3.4 to 7.8 h they finish between about 09:00 and 15:00 EST.
- Overall: all 24 rows about 13:00 to 15:00 EST on 12-09 if no infra failure (cap 3 TTL kills per row). The other arms are not scheduled.
