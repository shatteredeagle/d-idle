# Necromancer build comparison: Andariel arena, table A against table B (2026-12-05)

> status: INTERIM. Phase 1 merged (agent/necroready2); necroneeds landed on agent/necroready3; the Phase 2 sweep is partly run (table below). Cards TASK-1711 to TASK-1714.

## Question
Which Necromancer table is the default for the first Andariel kill: (A) `necromancer_leveling_normal30` (Teeth, then Bone Spear from clvl 18, profile `bonespear`, plus one Iron Maiden point) or (B) `necromancer_summoner_normal30` (the current default, profile `summoner`)? Not decided; this probe only measures.

## Done (offline, V by unit test, not live)
- Iron Maiden is a curse row with `when eliteOrBoss`, first in the list so it outranks Amplify Damage on a boss, key f7 (bonespear) and f9 (summoner); table A buys the point at clvl 12 (Teeth ends at 13). Test `TestIronMaidenRowsAreData` (bonespear, summoner, Paladin).
- Necromancer Andariel encounter row (data, enabled, off by default, kite none, stage at arrival); provisional gate row 18 (U). Tests in `internal/boss/encclass_test.go` and `internal/plandata/actgates_test.go`.
- Seeds registered before any run in `data/seeds/heldout.json`: `necro_compare_a` 1100-1139 (8 per level, levels 14, 16, 18, 20, 22), `necro_compare_b` 1200-1239, `necro_compare_aa` 1300-1307 (table A again at clvl 18). No earlier entry used a seed at or above 1000.

## necroneeds
Done after the palexp merge: `arenaNeeds` puts `read.minions` on every cell whose combat profile has a necro or minions block (test `TestArenaNeedsReadMinions`: both Necromancer tables yes, Paladin and Sorceress no). V: the generated scenario carries `needs: read.minions`; bot logs show the census read (`combat minion census differs`).

## Method (V, M4 Mac lab, lab engine d7e6d7769, accelerated lockstep, runner-judged, writes after start 0 on every run)
`d2scenario bossarena plan -class Necromancer -axis level -values L -build TABLE -gear auto -merc on -retreat on -belt hp1,hp1,mp1,mp1 -from-town -budget 45 -seeds S`; one job per table and level, one attempt per seed, hero dressed from data/gearTiers/necromancer.json (equipment read back at start and end: worn_start_ok true), CHEATED setup (level, tier, potions, merc), so mechanics and direction only. Deviations: `-goal reach:L` ends the run at once (not used); budget 20 vmin gave voids, 45 used; the board refuses the chunk at clvl 14 (route guard on potions) so those cells are mostly VOID.

## Results so far (kills of n valid runs; void runs, which have no boss decision, are not counted)
```
arm lvl n kills died void  95%CI(kill rate)  merc_alive potions
A 14 4 0 4 4 0-60% 2 2.5
A 18 6 0 0 2 0-46% 4 49.5
A 20 6 0 3 2 0-46% 4 39.7
B 14 0 0 0 8 0-100% 0 0.0
B 18 7 7 0 1 59-100% 5 24.7
```
A = necromancer_leveling_normal30 (Teeth, Bone Spear, one Iron Maiden), B = necromancer_summoner_normal30 (current default). M4 Mac lab; M4 disk then filled by other jobs and the M1 was busy, so the cells for clvl 16, 20 (B), 22, the A/A and B at 18 seed 1216 are NOT run (a driver on the dev host waits for a free host). No A/A noise estimate exists. Gate proposal below is therefore direction only.

Behaviour seen: table A at clvl 18 and 20 did not kill Andariel in 45 virtual minutes (clvl 20: 3 of 6 died); it used 40 to 79 potions, mana hit 0 in the fight, Bone Spear 105 casts and plain Attack 41 against her. Table B killed 7 of 7 valid seeds at clvl 18. Iron Maiden is cast at elites and bosses (stateReadable false). Log noise: `combat minion census differs` about 10,000 lines per run on the bonespear profile (read golem 1, snapshot none). Clvl 14 cells are mostly void: the board refuses the chunk on route-guard potion minimums and the provisional gate 18.

## Recommendation (owner decides; no default changed here)
Keep table B (the summoner table, the current default) as the Necromancer default: 7 of 7 against 0 of 6 at clvl 18 is far outside noise even without an A/A, and table A also fails at clvl 20. Gate proposal for actgates.json (coordinator decides): the provisional 18/18 row stays; B's first clean level is at or below 18 (not measured lower: clvl 16 cells not run). Not tested: Iron Maiden plus Clay Golem on table B (it buys no Iron Maiden point; an arm needs a table copy), the poisonmage scaffold.
