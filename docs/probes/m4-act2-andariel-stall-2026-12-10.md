# M4 earned Act 2 runs, seeds 2800 and 3800: why no split after before_andariel (2026-12-10)

Evidence: lab jobs 20261210-180707-23c3de-6b99fa (seed 2800, row `level.fresh-act2`) and 20261210-181655-2c2c2a-031efe (seed 3800, row `level.fresh-act2-nostaffx`), fetched with `tools/labmac.sh fetch` while both were still running (copy at about 20:11 EST, logs read locally, read-only). Everything below is V from those bot logs unless marked U. Tag: both runs EARNED label, no merc, Paladin.

## Verdict

| run | class | verdict |
|---|---|---|
| 2800 | Paladin | DEAD LOOP of a resource spiral (held by the route guard, not stuck, not dead): Andariel attempts fail at the chicken line and the hero cannot restock |
| 3800 | Paladin | same, and worse (8 attempts) |

Neither run is PROGRESSING toward a kill and neither is a navigation stall (no navstuck bursts: the hero walks and fights all the time; log tail at 20:11 shows Zeal kills in Catacombs 4 / Black Marsh walking legs).

## What each run is doing (V)

- Both are alive, clvl 18, area changes every few seconds of wall time (about 99x speed): Rogue Encampment, Cathedral/Catacombs 1 to 4, Cold Plains, Stony Field, Underground Passage, Black Marsh. This is the "needs_gold_farm" / "needs_potions" loop plus Andariel attempts, not a hold on one spot.
- Guard reasons seen over and over (counts from the whole log): `not ready: route guard (N healing potions < 5..7); needs 150-210 more gold for healing: sell, then recovery` (step `needs_gold_farm`: 360 times in 2800, 165 in 3800), `not_ready` 3804 / 2766 times, `needs_potions` 94 / 38.
- Gold is the bottleneck: the `minute` line shows gold 22 (2800, 19:40) and 26 (3800, 20:06) after reaching 3000 at clvl 16. potionsUsed: 880 / 990. The hero spends all gold on Minor Healing potions and burns them in Andariel's lair.
- Andariel attempts (`boss run ... killed:false`): 2800 has 3 (19:57, 20:01, 20:01), 3800 has 8 (19:56 to 20:10). Phases show `restock-visit, outer-clear, hold-ring, pull-hold, locate, attack, hazard:adds, stage-retreat` repeated; they end with `retreat n/5 at 55 to 70% life`, `stage goto: context canceled`, or `boss run cancelled from outside, cause: bot: safety chicken`. Lowest Andariel lifePct seen: 93 (2800), 48 (3800). Never near a kill.
- Chickens: `Save and Exit requested (chicken / leave game)` 272 lines in 2800, 222 in 3800; the last ones (20:10:16, 20:11:17, 20:11:37 for 2800; 20:10:10, 20:10:28 for 3800) log `potion: not drinking because chose chicken first life=4..22% belt=hp=0..6`. Deaths: 4 in 2800 (xp 378k, 13998 kills), 0 in 3800 (xp 410k, 10527 kills). Both grind Catacombs/Cathedral adds for XP and gold between attempts.
- Andariel is visible at area 37 (poison false, mode 1/4), the hero reaches her room (playerX 96,126 vs her 93,126) at 20:11:37 in 2800 and is chickened at life 4%.

## The merc=dead question (V)

The guard line is not a hold. It is a log of the admission floor per quest: `route guard: andariel floor=11 (merc=none)` at 18:07, `andariel floor=10 (merc=alive)` at 18:13, `monastery floor=10 (merc=dead)` at 18:13:59. The `merc=` value only picks which floor (11 without a living merc, 10 with one) applies; it is a parameter, not a gate on its own. The current hold is the potion/gold floor (`needs_gold_farm`, `route_closed`: `1 healing potions < 4: the first field only (area 2) unless a tier opens more`). The `merc: "none"` in `zone entry` means no merc at all, so the 11 floor applies and the potion count is what blocks. (U: whether a merc hire is part of the plan for this row; the run has no merc since the first Act 2 hire window passed.)

## Expected time-to-kill (earlier evidence)

`docs/probes/earned-sorc-andariel-2710-2026-12-07.md`: 3 attempts, 2 deaths, clvl 18 to 19, never a kill; same shape (standing at distance 3 inside 8 to 27 adds, about 30 life per second, belt empty). So there is no earlier earned Andariel kill to compare against in that doc; these two runs are 40+ wall minutes (about 70 game hours at 99x) after before_andariel with 11 failed attempts total. I did not find a g1ready file in `docs/probes` (none listed). Time-to-kill from before_andariel is therefore not established by earlier runs (U).

## Recommendation (owner/coordinator, not done)

1. Treat both as FAILED to reach Andariel with the current kit, not as slow. Do not wait; they will keep looping (attempt, chicken, gold farm, retry).
2. Cancel them (coordinator, `tools/labmac.sh cancel`) and fetch the result dirs with `--prune` once the attempts are counted; record both as "no kill, 11 attempts" in the Andariel table.
3. Owner of the route guard/restock: the hero reaches the lair with 4 to 9 potions of 6 and no merc, then drains them in seconds against 8 to 27 adds; gold never recovers (22 to 26). Candidates (U, not tested): a gold-refill rule before retry, a stricter lair-entry floor (the 11 floor with merc=none seems not to hold), or hiring the merc first.
