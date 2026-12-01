# Sorceress energy trial (F1), 2026-12-01

> status: energy run finished (RED on skill asserts, as expected); baseline sorcnew3 still running when read, so the comparison is at the same minute count, not final. Card sorcenergy (task-1456).

User approved trying F1 of `docs/research/sorceress-stall-clvl16-2026-12-01.md`.

## 1. What changed

- New data table `internal/plandata/build-sorceress_normal30_energy.json` (selector `sorceress_normal30_energy`): the default table with, at clvl 5 to 16, 2 Energy and 3 Vitality per level (24 Energy points; base Energy 35, 2 mana per point, so about 65 to about 115 mana by clvl 16). Skills and rows are identical (test `TestSorcNormal30EnergyVariant`). The default `sorceress_normal30` is untouched. Rule source: kolbot buys Energy interleaved with Vitality (S, `docs/research/awesome-diablo-mining-2-2026-11-12.md`); that it beats Vitality for this hero is U.
- Selector: the scenario field `trigger.build` already existed (written as `levelerBuild`). New row `loadout.sorceress-energy-fresh` in `tools/provingground/scenarios/loadout-energy.json` is a copy of the fresh row with `trigger.build` set, seed 12 only; tier line added to `tiers.json`; the catalog lists the table as uncovered (opt-in).

## 2. Run

`D2SCEN_KNOBS=route.manaKitFit=1 PG_DIR=<lab>/sorcenergy/w nice -n 19 tools/provingground/run.sh -id loadout.sorceress-energy-fresh -class Sorceress -seed 12 -parallel 1 -out <lab>/sorcenergy/out` (script `<lab>/sorcenergy/run.sh`, under `tools/agentrun.sh sorcenergy`), same d2d binary, data and knob as the baseline `sorcnew2/runseed-now.sh`. Started 06:23 EST at load 10; the baseline began 06:17.

## 3. Compare

`python3 <lab>/sorcenergy/an.py <bot.log>` on both logs prints clvl timeline, maxMana, deaths, potionsUsed, Teleport lines, minutes in Barracks (area 28) and Catacombs (37). Also the checklist of `sorceress-rerun3-2026-12-01.md` section 3 (writes after start must be 0).

## 4. Result

Energy run done 09:51 EST (rc 0, 3 h 28 min wall). Seed 12, one seed, so do not generalise. Writes after start: 0 (V, results row). Status RED only because the Ice Bolt kill assertion found 0 lines (clvl 17 never reached the Ice Bolt row); the build-name assertion passed (levelerBuild=sorceress_normal30_energy, V).

The baseline (`sorcnew2/fresh`, sorcnew3) had not finished when read: 1645 minute lines vs 1613 for the energy run, so the columns below compare about the same virtual minute, not final results.

| measure | baseline (partial) | energy |
|---|---|---|
| first minute at clvl 12 / 13 / 14 / 15 / 16 / 17 | 247 / 330 / 436 / 544 / 985 / 1595 | 203 / 236 / 275 / 471 / 700 / 1221 |
| max mana at clvl 8 / 12 / 16 | 49 / 57 / 65 | 61 / 85 / 109 |
| max life at end | 212 | 164 |
| deaths | 1 | 2 |
| potions drunk | 1245 | 1221 |
| "mana potions < 2" blocks | 330 (444 in the earlier run) | 370 |
| Teleport lines | 0 | 0 |
| Barracks minutes (area 28) | 44 | 45 |
| Catacombs (area 37) | not entered | not entered |
| areas 29 to 33 minutes | 13/16/1/1/1 | 3/3 (29, 30 only) |
| final clvl | 17 | 17 |

Reading (S, one seed): Energy reached the 100+ mana goal (109 at clvl 16) and levelled about 25 percent faster from clvl 12 to 17 (clvl 17 at minute 1221 vs 1595), at a cost of about 50 max life, but the mana-potion blocks did not fall (370 vs 330) and the hero still never reached Catacombs or Teleport, so F1 alone does not remove the clvl 16 to 18 stall. Deaths 2 vs 1 is within noise for one seed. Re-read the baseline final numbers when sorcnew3 ends.
