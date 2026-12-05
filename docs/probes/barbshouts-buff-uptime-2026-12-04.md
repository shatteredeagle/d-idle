# barbshouts: Barbarian buff uptime on the Mac lab, default table before and after (2026-12-04)

Author: Claude (agent barbshouts, TASK-1654). Exploratory, CHEATED setup (level, gold, items, field start, spawn; mechanics only, never balance). NO skill write: the played hero spends its points as the build table does.

## Registered before any run
- Key `barbshouts`, seeds 900 to 904 (never used before: V grep of data/seeds and docs/probes), Barbarian, scenario `rc.buffs-stay-up.barbarian.table` (the readycombat row without its two `skills` writes, build `barbarian_melee_normal30`, `combat.deliveryUpkeep=2`, 12 virtual minutes, ten Fallen in the Blood Moor).
- Arms: BEFORE = the default table of origin/main (no shout, no Frenzy); AFTER = agent/barbshouts. Same seeds, same row (copied with `--sc`), same engine.
- Judge: the runner's own verdict and tools/provingground/readycombat_stats.py (uptime = any buff state on, a lower bound of the union).

## Results
Host: the M1 mini (the M4 refused admission: swap grew 1186 MB in 563 s), lab engine of the installed bundle, jobs 20261204-154030-11ce93-8e0b5f (AFTER) and 20261204-154415-12fbe3-e63ce6 (BEFORE), one slot, bot built from each tree by `tools/labmac.sh` of agent/maclab (its d2dslot, agentreap and run.sh overlaid untracked; not part of this branch). Runner-judged. Every ledger line: setup CHEATED, writes after start 0 (V ledger.jsonl, 10 of 10 runs). Seeds 900 to 904, 12 virtual minutes.

| arm | runs | runner verdict | `combat buff` casts per run | state uptime (whole run) | uptime in the fighting window | deaths | potions |
|---|---|---|---|---|---|---|---|
| BEFORE (origin/main table) | 5 | 5 RED (assert: at least one buff cast) | 0, 0, 0, 0, 0 | 0.00 | none (no fight window: no buff cast) | 0 | 0 |
| AFTER (this branch) | 5 | 5 GREEN | 4, 5, 4, 5, 4 | median 0.13 (0.06 to 0.18) | median 0.38 (0.21 to 0.58) | 0 | 0 |

AFTER casts Battle Orders and Shout in pairs (V bot logs); Frenzy was not cast as a buff (it is an attack: the main attack at clvl 30 is Frenzy per the setup golden). Kills 104 to 156 (AFTER) against 61 to 155 (BEFORE), damage taken median 163 against 3, minimum life 98 to 99 percent in both arms.

Reading: the hero now owns and casts both shouts with no skill write (V: the row has no `skills`, 0 writes after start); before, it cast none. The uptime is low (any-state proxy, a lower bound of the union), below the 0.62 of the old setup that wrote one extra point into each shout: the table buys one point each (40 to 50 s of state) and in a fight the driver spends one upkeep cast in four except for the vital Battle Orders. More points in Shout and Battle Orders, or a vital Shout, is the lever; not tried (U). Not done: hero equipment was not asserted from the live container (the row gives potions and scrolls only, no gear), so this is a mechanics result, never evidence about balance or play.
