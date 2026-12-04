# barbshouts: Barbarian buff uptime on the Mac lab, default table before and after (2026-12-04)

Author: Claude (agent barbshouts, TASK-1654). Exploratory, CHEATED setup (level, gold, items, field start, spawn; mechanics only, never balance). NO skill write: the played hero spends its points as the build table does.

## Registered before any run
- Key `barbshouts`, seeds 900 to 904 (never used before: V grep of data/seeds and docs/probes), Barbarian, scenario `rc.buffs-stay-up.barbarian.table` (the readycombat row without its two `skills` writes, build `barbarian_melee_normal30`, `combat.deliveryUpkeep=2`, 12 virtual minutes, ten Fallen in the Blood Moor).
- Arms: BEFORE = the default table of origin/main (no shout, no Frenzy); AFTER = agent/barbshouts. Same seeds, same row (copied with `--sc`), same engine.
- Judge: the runner's own verdict and tools/provingground/readycombat_stats.py (uptime = any buff state on, a lower bound of the union).

## Results
(filled after the runs)
