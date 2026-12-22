# Andariel door bench: rows and batch driver (card doorbench)

> status: current. Rows and driver only; the variants are card doorbench-variants. Not run live yet (box open on the card).

Idea (owner): test a change on hero saves taken at the Andariel door instead of re-running whole levelling arms. The fight is the only thing that varies.

- Rows: `tools/provingground/scenarios/doorbench.json`, `doorbench.andariel.<class>.<variant>` (Sorceress, Paladin), fight only (`stop_on boss_killed`), copied from the earned-save rows; the trigger block is the knob pin of the arm that played the hero (V by diff against `earnedsave.json`). New row field `variant` (`internal/scenario/scenario.go`, optional string, read by nothing in the runner yet).
- Variants: `data/doorbench/variants.json` (schema `didle.doorbench.variants/1`, `baseline` only). A variant names a `seed_block` of the register.
- Seeds: `data/seeds/heldout.d/doorbench.json`, 7500-7539 (grep over data/seeds: free, V), 10 per variant block (`baseline`, reserved `slot2` to `slot4`), registered before any run.
- Driver: `tools/provingground/doorbench.sh plan|run|batch|summary` (+ `doorbench.py`). Keys x variants x seeds, `DB_PAR` 1 to 6 at nice 19 through `run.sh -dir <generated> ...`; per-run line in `$DB_OUT/results.tsv`; summary per variant and key. Needs `PG_D2D_BIN` of the pin and `PG_HERO_CORPUS` holding the keys.
- Keys: control keys `sorc-earned-before-andariel-2730`, `pal-earned-before-andariel-2628`; promoted `doorbench-*` keys are passed as `--keys doorbench-x=Sorceress`.
- Life lost = 100 minus the lowest `hpMinPct` of a `minute` line in area 37 (U: area id from rowmetrics, minute resolution), 100 on a death.
- Tested offline: `tools/provingground/doorbench_test.sh` (fake runner). U: a real `run.sh -dir` run (the d2scenario dry run accepts the generated row, V).
