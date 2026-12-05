# Necromancer build comparison: Andariel arena, table A against table B (2026-12-05)

> status: PHASE 1 only (offline data and registration). The sweeps have NOT run. Cards TASK-1711 to TASK-1714, branch agent/necroready2.

## Question
Which Necromancer table is the default for the first Andariel kill: (A) `necromancer_leveling_normal30` (Teeth, then Bone Spear from clvl 18, profile `bonespear`, plus one Iron Maiden point) or (B) `necromancer_summoner_normal30` (the current default, profile `summoner`)? Not decided; this probe only measures.

## Done (offline, V by unit test, not live)
- Iron Maiden is a curse row with `when eliteOrBoss`, first in the list so it outranks Amplify Damage on a boss, key f7 (bonespear) and f9 (summoner); table A buys the point at clvl 12 (Teeth ends at 13). Test `TestIronMaidenRowsAreData` (bonespear, summoner, Paladin).
- Necromancer Andariel encounter row (data, enabled, off by default, kite none, stage at arrival); provisional gate row 18 (U). Tests in `internal/boss/encclass_test.go` and `internal/plandata/actgates_test.go`.
- Seeds registered before any run in `data/seeds/heldout.json`: `necro_compare_a` 1100-1139 (8 per level, levels 14, 16, 18, 20, 22), `necro_compare_b` 1200-1239, `necro_compare_aa` 1300-1307 (table A again at clvl 18). No earlier entry used a seed at or above 1000.

## Blocked
- necroneeds (read.minions in generated arena rows): the edit of `cmd/d2scenario/bossarena.go` was refused; without it the bot census is blind on d2d and the golem is recast every tick, so a cell would not measure the build. Needs the owner's go or the palexp merge.

## Results
None yet. Controls, writes after start and kills of 8 per cell are filled when the sweeps run.
