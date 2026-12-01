# Sorceress energy trial (F1), 2026-12-01

> status: run started, result not yet filled. Card sorcenergy (task-1456).

User approved trying F1 of `docs/research/sorceress-stall-clvl16-2026-12-01.md`.

## 1. What changed

- New data table `internal/plandata/build-sorceress_normal30_energy.json` (selector `sorceress_normal30_energy`): the default table with, at clvl 5 to 16, 2 Energy and 3 Vitality per level (24 Energy points; base Energy 35, 2 mana per point, so about 65 to about 115 mana by clvl 16). Skills and rows are identical (test `TestSorcNormal30EnergyVariant`). The default `sorceress_normal30` is untouched. Rule source: kolbot buys Energy interleaved with Vitality (S, `docs/research/awesome-diablo-mining-2-2026-11-12.md`); that it beats Vitality for this hero is U.
- Selector: the scenario field `trigger.build` already existed (written as `levelerBuild`). New row `loadout.sorceress-energy-fresh` in `tools/provingground/scenarios/loadout-energy.json` is a copy of the fresh row with `trigger.build` set, seed 12 only; tier line added to `tiers.json`; the catalog lists the table as uncovered (opt-in).

## 2. Run

`D2SCEN_KNOBS=route.manaKitFit=1 PG_DIR=<lab>/sorcenergy/w nice -n 19 tools/provingground/run.sh -id loadout.sorceress-energy-fresh -class Sorceress -seed 12 -parallel 1 -out <lab>/sorcenergy/out` (script `<lab>/sorcenergy/run.sh`, under `tools/agentrun.sh sorcenergy`), same d2d binary, data and knob as the baseline `sorcnew2/runseed-now.sh`. Started 06:23 EST at load 10; the baseline began 06:17.

## 3. Compare

`python3 <lab>/sorcenergy/an.py <bot.log>` on both logs prints clvl timeline, maxMana, deaths, potionsUsed, Teleport lines, minutes in Barracks (area 28) and Catacombs (37). Also the checklist of `sorceress-rerun3-2026-12-01.md` section 3 (writes after start must be 0).

## 4. Result

Not filled: the run was still going when this was written.
