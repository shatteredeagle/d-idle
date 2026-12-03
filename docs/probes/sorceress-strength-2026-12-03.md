# Sorceress Strength variant trial, 2026-12-03 (card sorcstr)

> status: table, tests and scenario row done; the three uncheated runs were STARTED (seed 13 at 00:03 EST) and are chained by one runner, results NOT yet read. Tags: V = read from a file or test, S = reading of numbers, U = not checked.

## 1. The table (V: tests pass)

`sorceress_normal30_str` = default (energy) table with 5 points moved from Vitality to Strength: clvl 11 (+2), 12 (+2), 13 (+1), so Strength 10 -> 12 at clvl 11 (Quilted), 15 at clvl 13 (Leather). Skills, Energy (24) and per-level stat total unchanged; every other clvl identical (TestSorcNormal30StrOptIn, second build checked in TestSorcStrRowsOnlyInStrTable). Why 5: Hard Leather (20) would take 10 points, more than the 9 Vitality points available at clvl 11-13 without touching Energy, and costs about 20 life (S, 2 life per Vitality point); the fixed-loadout rev 3 tiers need str 12/15 (V, items reqs in that doc). Maxroll timing clvl 11-13 is S (gear-sources doc). Whether the bot actually equips body armor it finds or buys is U (not checked in code).

## 2. Launch (V: runner script and log)

`D2SCEN_KNOBS=route.manaKitFit=1 PG_DIR=~/d2d-lab/sorcstr/w PG_D2D_BIN=<fork bin> PG_DATA=<lab data> nice -n 19 tools/provingground/run.sh -id loadout.sorceress-quests-str-fresh -class Sorceress -seed S -parallel 1 -out ~/d2d-lab/sorcstr/sS`, seeds 13, 12, 11 one after another by `~/d2d-lab/sorcstr/runseeds.sh` under `tools/agentrun.sh sorcstr --ttl 57600` (waits for 1-minute load <= 18 before each seed); progress in `~/d2d-lab/sorcstr/seeds.log`, per-seed log `run-S.log`.

## 3. Results

Pending. Compare with the energy default from [sorceress-quests-proof-2026-12-02.md](sorceress-quests-proof-2026-12-02.md) (seed 12, quests row) and [sorceress-seed13-2026-12-02.md](sorceress-seed13-2026-12-02.md) (seed 13, no taps); no energy-default run with quest taps exists for seeds 11 and 13 (U, different bot commits, so a direction check only). Measures: clvl at minute 500/1000/1200, deaths (hero, merc), max life, gold, `writes after start`.
