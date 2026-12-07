# Gear score equip (card slgear, opt-in experiment)

> status: experiment, default off. Knob `leveler.gearScore` (0 default). Not a dark-launch row: it is an owner-run comparison, not a rollout; it never graduates without a decision.

With the knob at 1 the leveler's equip step (`leveler.Equip`, `SwapsFor`) and the shop's stock (`PlanBuys`) rate worn items, pack items and vendor stock with `internal/gearscore` (resist-capped weighted sum, weights in `internal/gearscore/weights.json`, class to role by data) instead of `scoreOf`. `ChooseGear`, its 10 percent plus 1 margin, usable checks, bad-swap backoff and pinned slots stay unchanged. Applies only where the bot decides gear (`resource.gearDecisions` 1, which every measured run sets). No hint text is produced.

Known limits (U): an unidentified item is rated from its base alone (no hidden-affix guess); damage is the base average (no enhanced damage); rings use the first worn ring as the replaced piece; on an empty weapon set (the `w` swap) the alt-slot copies keep the old score; the margin constants were tuned for `scoreOf`. Max resist bonus uses the lowest of the four element bonuses.

Tests: `internal/leveler` TestGearScoreEquipTwoClasses (Paladin and Sorceress, knob 0 and 1), TestGearScoreKnobDefaultOff.

## Measurement (rows level.fresh-andariel-a and -b, seeds 2600 to 2605, data/seeds/heldout.d/slgear.json)
Arm A: default Paladin table, default equip. Arm B: `trigger.build sololeveling_paladin_start` plus `leveler.gearScore 1`. Fresh earned hero, kit earned, zero setup writes, Mac lab m4 (`tools/labmac.sh`), the run stops 90 game seconds after the Andariel kill or at 4000 virtual minutes (RED, censored). Read per-run bot logs with `tools/provingground/levelfresh.sh report DIR...`.

Lessons so far (2026-12-06):
- First attempt (jobs 20261206-102552-2c3f61-245a7f arm A, 20261206-111536-709c0-f6946b arm B, seed 2600) used `tap_quest act1_done`, which the board keeps locked until Sisters to the Slaughter; the hero farmed to clvl 20 (A: clvl 19 at game minute about 1250, B: clvl 20 about 1450, 0 deaths) and never started Blood Raven or Andariel. Both cancelled at about 13:05 EST. Fixed by tapping the Act 1 quests in board order (`tap_quest` comma list).
- `labrun` runs one job per mirrored tree: each concurrent run needs its own worktree (A and B of one seed need two).
- Relaunched with the fix: arm A job 20261206-130258-15146c-f330f8 (m4, started 13:03 EST), arm B job 20261206-133218-1759e0-5a395e (m4, started 13:32 EST), seed 2600. Seeds 2601 to 2605 not launched (m4 slots shared with other agents, 5 of 4 at times).

Results, seed 2600, UNDECIDED (one seed per arm, no Andariel fight started, the A/B is not a verdict):

| | arm A (default build, default equip) | arm B (sololeveling_paladin_start, gearScore 1) |
|---|---|---|
| job | 20261206-130258-15146c-f330f8 | 20261206-133218-1759e0-5a395e |
| game minute at clvl 10 / 14 / 18 | 110 / 290 / 1099 | 123 / 266 / 718 |
| first at clvl 19 / 20 | 1950 / not reached | 882 / 1177 |
| state when cancelled (15:05 EST) | game minute 2015, clvl 19, 1 death, gold 188 | game minute 1508, clvl 20, 2 deaths, gold 2623 plus 6644 stash |
| Andariel | never started | never started |
| writes after start | 0 (no setup writes) | 0 |

Both runs looped on the early-route potion guard (`route guard: blocked tower (N healing potions < 6)`, `< 5` for arm B, with 3 to 5 potions in the pack) from about game minute 1100 (A) and 700 (B), farming Dark Wood and Stony Field while burning potions (A used 509, B 422; 15 and 37 bot restarts). A had no gold; B had gold and did not refill. Cancelled at 15:05 EST to free the Mac slots. The fix is card earnpath (potion floor); seeds 2600 to 2605 are to be relaunched on the fixed tip, both arms, one worktree per concurrent job. Full bot logs, journals and board files are kept in ~/.cache/slgear/evidence/<job>/out (not in git).


Earned A/B on seeds 2600 to 2603 (partial, UNDECIDED, n small): docs/probes/slgear-earned-2026-12-07.md.
