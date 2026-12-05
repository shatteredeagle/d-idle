# combat.deliveryUpkeep, buffs-stay-up scenario on the Mac lab (2026-12-04)

> status: current (card dlcheck, owner hold on the graduation of branch agent/dlgrad1, TASK-1657). Tags: V = read in the run files named, S = from code or an older doc. Setup is CHEATED (level, gold, items, spawn by lab verbs, written before the start): mechanics only, never evidence about balance or play.

## Verdict
The enable criterion (`data/darklaunch/combat.deliveryUpkeep.json`: "scenario combat.buffs-stay-up green ... at mode 2", prior result "not run / NOT met", docs/probes/lab-night-results-2026-11-28.md) is NOT MET for the pair Paladin and Sorceress: Sorceress GREEN 5 of 5, Paladin RED 5 of 5 in both arms. The Paladin RED is the scenario's own assert "at least one `combat buff` line": the Paladin hammerdin build casts no buff at all, with the knob at 0 as well as at 2. The two arms are identical run for run for the Paladin, so the knob has no effect on it and no regression either; a buff row cannot be shown for the Paladin by this build (same finding as docs/probes/darklaunch-ready-combat-2026-12-03.md section 2.4).

## Method
- Scenarios `rc.buffs-stay-up.paladin` and `.sorceress` (tools/provingground/scenarios/readycombat.json) copied into a private rows dir with ids `.k2` and `.k0` (only `trigger.knobs combat.deliveryUpkeep` 2 or 0 and `matrix.seeds` differ). Budget 12 virtual minutes, Blood Moor, ten Fallen, `farm:Blood Moor`.
- Seeds registered before any run (commit before the runs): 310 311 312 313 314, per class and arm. Exploratory, not the held-out register.
- Bot tree: agent/dlgrad1 tip 8091dab4a (knob default ON) merged with agent/maclab (labmac tooling, not yet on main), run tree not modified. Both arms use the same binary; the arm is the row's knob value, so the default-ON code is exercised at 2 and the old pass at 0.
- Host: the M1 mini through `tools/labmac.sh run --host m1 --ttl 3000 --sc ROWS run -tier full -parallel 1` (the M4 was refused at admission, load above 2.0 per core, other agents' runs). Engine: the lab line d7e6d7769 as the macOS CI build installed on the M1 (ENGINE.txt in RUN.txt), accelerated lockstep. Jobs: k2 arm 20261204-151211-3733e-326eda, k0 arm 20261204-152111-644fd-cab9d7. No soak touched.
- Judged by the runner (status, asserts, ledger); numbers from `tools/provingground/readycombat_stats.py`. Writes after start: 0 in 20 of 20 runs (V `writes_after_start` in both ledgers, assert `no_writes` ok).
- Hero equipment, read from the live container (`state.items` where `body` in each run's result JSON, V): Paladin ssd + buc in 10 of 10 runs, left skill 112 (Blessed Hammer), right 113 (Concentration); Sorceress sst in 10 of 10 runs, left 59, right 40 (Frozen Armor). Same in both arms.

## Results (median [min-max] over seeds 310 to 314)

| class | arm | runner status | deaths | potions | kills | buff casts | state uptime, fighting window | state uptime, whole run |
|---|---|---|---|---|---|---|---|---|
| Sorceress | knob 2 (ON) | 5 GREEN | 0 | 6 [5-8] | 107 [86-120] | 5 [5-6] | 0.91 [0.85-0.95] | 0.83 [0.80-0.90] |
| Sorceress | knob 0 | 5 GREEN | 0 | 6 [3-7] | 95 [59-115] | 5 [3-6] | 0.94 [0.75-0.96] | 0.82 [0.35-0.92] |
| Paladin | knob 2 (ON) | 5 RED (0 buff lines) | 0 | 2 [1-2] | 90 [88-124] | 0 | n/a | 0.95 [0.82-0.96] (aura) |
| Paladin | knob 0 | 5 RED (0 buff lines) | 0 | 2 [1-2] | 90 [88-124] | 0 | n/a | 0.95 [0.82-0.96] (aura) |

- Uptime is the proxy of the stats script: share of journal ticks with "some state on" (S for a one-buff hero; for the Paladin it is the Concentration aura, not a buff). Recasts: Sorceress Frozen Armor 5 casts in 12 virtual minutes at knob 2 and 5 at knob 0 (no recast spam); failures: no `character died`, no cast failure asserted. Mode 2 equals mode 0 within the seed spread (Sorceress knob 0 seed 310 ran 59 kills, a short run, and drags that arm's whole-run minimum to 0.35).
- Paladin arms are row-for-row identical (kills 124 88 124 90 89 in both). The bot logs show `upkeep buff:0/0` and the `aura-off` invariant warning 2 to 4 times per run at knob 2: Holy Shield (1 setup point, left to a `combat buff` pass) was never cast in 10 runs, so this row cannot go green on this build. Why the build table never chooses Holy Shield is not read here (U).
- Not covered: the criterion text names Barbarian; the earlier lab night (2026-12-03) measured it at 0.62 in both arms (S).

## Recommendation (for the owner, nothing edited)
Hold graduation as decided, or accept the Sorceress-only reading (5 of 5 green, no regression against the old pass, the Paladin row is a scenario/build gap not a knob effect). To make the Paladin row green: either a build with a self buff (Holy Shield in the guide table) or an aura-based assert for that class; a card for the owner of the Paladin plan table.

## Reproduce
From a tree with agent/maclab tooling: `tools/labmac.sh run --host m1 --ttl 3000 --sc ROWS run -tier full -parallel 1` (ROWS = the two readycombat rows, ids suffixed, seeds 310 to 314), then `tools/labmac.sh fetch JOB DIR` and `python3 tools/provingground/readycombat_stats.py DIR/out`.
