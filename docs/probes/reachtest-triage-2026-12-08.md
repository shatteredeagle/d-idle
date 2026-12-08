# Reach flags triage (card reachtriage, 2026-12-08)

> status: current. Follow-up to card `reachtest` (`internal/reach`, `internal/reach/known_flags.txt`). Offline; nothing in the plan data is changed here.

## 1. How the planner enforces the floor (V by reading)

- `admit.Rows.MayEnter` (`internal/admit/admit.go:139`) refuses an area when `v.MaxLife < rd.MinMaxLife[archetype]`. `v.MaxLife` is the live player's max life (`internal/bot/admission.go:40`, `p.MaxLife`, a game stat that already contains gear, charms, vitality from items and Golden Bird). It is never the bare class-plus-stat-rows figure.
- So a floor is meant to be met WITH gear. `internal/reach` ignores items by construction, which is why 131 pairs flag. `admission.json` says its life floors are SME ballparks (S, U): "needs seed set".
- Exception that makes a flag a real defect: the floor is so far above class base plus the table's own vitality that no plausible gear closes it. The old Sorceress table (51 life at clvl 12 against 100, no vitality) was that case.

## 2. Verdict rule (U: the allowance is a judgment, change `A` and re-run)

Gear allowance `A` = **60 life** at the wanted clvl (Normal, clvl at most 30: a few life or vitality rares, one life charm, Golden Bird; S/U, not measured). Deficit = floor minus table life at the wanted clvl (from `go run ./cmd/reachcheck`).
- deficit at most 60: **GEAR-DEPENDENT** (false flag: gear closes it).
- deficit above 60: **REAL** (the table under-invests in vitality for its own roads).
- UNKNOWN: none among the 131 (a pair whose table rows end before the wanted clvl is already UNKNOWN in the check and is not listed in known_flags).

Result: 39 of 131 pairs REAL, 92 GEAR-DEPENDENT, 0 UNKNOWN. Caveat for every row: whether a hero in that table really holds the gear is a live question; the allowance is a ballpark.

## 3. Floor rows that are themselves suspect (U)

`underground_passage` melee 180 at clvl 7 (`admission.json`): the most vitality-heavy melee table reaches 157 at clvl 7 (sololeveling_paladin_hammerdin, paladin_holyfire_first) and a Barbarian putting all 30 earned points into vitality would reach 187 (55 + 12 per level + 120 vitality, arithmetic from the charstats gains); the caster row is 100 at clvl 8. 180 at clvl 7 is not a gear gap, it is a data defect of the road row (melee 180 is 1.8 times the caster number at one level more). Proposed card: `admitfloors`, owns `internal/plandata/admission.json`: lower `underground_passage.minMaxLife.melee` to the level 7 figure the best tables reach with the allowance (about 110 to 120; needs the seed-set rule in the admission comment, not a one-death change). This one row accounts for 43 of the flags below, 14 of them REAL; those REAL verdicts hold only while the row stays at 180: lowered to about 120 most turn GEAR-DEPENDENT, so fix the row first and re-triage.

## 4. Table of all flags

| table | road | clvl | floor | table life | deficit | first met | verdict | evidence |
|---|---|---|---|---|---|---|---|---|
| amazon_bow_normal30 | underground_passage (melee) | 7 | 180 | 152 | 28 | 9 | GEAR-DEPENDENT | life 152 vs 180 (-28), vit 50, met at clvl 9; within the 60 allowance |
| amazon_javelin_normal30 | underground_passage (melee) | 7 | 180 | 152 | 28 | 9 | GEAR-DEPENDENT | life 152 vs 180 (-28), vit 50, met at clvl 9; within the 60 allowance |
| amazon_multishot_endgame90 | act2_ancient_tunnels (melee) | 19 | 200 | 182 | 18 | 28 | GEAR-DEPENDENT | life 182 vs 200 (-18), vit 52, met at clvl 28; within the 60 allowance |
| amazon_multishot_endgame90 | act2_arcane_sanctuary (melee) | 20 | 220 | 184 | 36 | 36 | GEAR-DEPENDENT | life 184 vs 220 (-36), vit 52, met at clvl 36; within the 60 allowance |
| amazon_multishot_endgame90 | act2_duriel_lair (melee) | 24 | 220 | 192 | 28 | 36 | GEAR-DEPENDENT | life 192 vs 220 (-28), vit 52, met at clvl 36; within the 60 allowance |
| amazon_multishot_endgame90 | act2_tombs (melee) | 24 | 220 | 192 | 28 | 36 | GEAR-DEPENDENT | life 192 vs 220 (-28), vit 52, met at clvl 36; within the 60 allowance |
| amazon_multishot_endgame90 | underground_passage (melee) | 7 | 180 | 62 | 118 | 18 | REAL | life 62 vs 180 (-118), vit 20, met at clvl 18 |
| assassin_fireblast_normal30 | underground_passage (melee) | 7 | 180 | 122 | 58 | 12 | GEAR-DEPENDENT | life 122 vs 180 (-58), vit 40, met at clvl 12; within the 60 allowance |
| assassin_sentry_endgame90 | underground_passage (melee) | 7 | 180 | 62 | 118 | 15 | REAL | life 62 vs 180 (-118), vit 20, met at clvl 15 |
| barbarian_frenzy_guide | underground_passage (melee) | 7 | 180 | 115 | 65 | 14 | REAL | life 115 vs 180 (-65), vit 37, met at clvl 14 |
| barbarian_warcry_endgame90 | underground_passage (melee) | 7 | 180 | 135 | 45 | 10 | GEAR-DEPENDENT | life 135 vs 180 (-45), vit 42, met at clvl 10; within the 60 allowance |
| druid_tornado_endgame90 | underground_passage (caster) | 8 | 100 | 79 | 21 | 10 | GEAR-DEPENDENT | life 79 vs 100 (-21), vit 32, met at clvl 10; within the 60 allowance |
| lightning_chain | act2_duriel_lair (caster) | 26 | 220 | 191 | 29 | 33 | GEAR-DEPENDENT | life 191 vs 220 (-29), vit 73, met at clvl 33; within the 60 allowance |
| lightning_chain | act2_sewers (caster) | 16 | 130 | 129 | 1 | 17 | GEAR-DEPENDENT | life 129 vs 130 (-1), vit 47, met at clvl 17; within the 60 allowance |
| lightning_chain | underground_passage (caster) | 8 | 100 | 89 | 11 | 10 | GEAR-DEPENDENT | life 89 vs 100 (-11), vit 31, met at clvl 10; within the 60 allowance |
| necromancer_poison_nova_sme | act2_duriel_lair (caster) | 26 | 220 | 206 | 14 | 28 | GEAR-DEPENDENT | life 206 vs 220 (-14), vit 77, met at clvl 28; within the 60 allowance |
| necromancer_poison_nova_sme | underground_passage (caster) | 8 | 100 | 71 | 29 | 12 | GEAR-DEPENDENT | life 71 vs 100 (-29), vit 23, met at clvl 12; within the 60 allowance |
| necromancer_summoner_endgame90 | underground_passage (caster) | 8 | 100 | 69 | 31 | 11 | GEAR-DEPENDENT | life 69 vs 100 (-31), vit 22, met at clvl 11; within the 60 allowance |
| necromancer_summoner_guide | underground_passage (caster) | 8 | 100 | 65 | 35 | 11 | GEAR-DEPENDENT | life 65 vs 100 (-35), vit 20, met at clvl 11; within the 60 allowance |
| necromancer_summoner_sme | underground_passage (caster) | 8 | 100 | 85 | 15 | 10 | GEAR-DEPENDENT | life 85 vs 100 (-15), vit 30, met at clvl 10; within the 60 allowance |
| paladin_hammerdin_endgame90 | underground_passage (melee) | 7 | 180 | 103 | 77 | 12 | REAL | life 103 vs 180 (-77), vit 37, met at clvl 12 |
| paladin_hammerdin_guide | act2_ancient_tunnels (melee) | 19 | 200 | 148 | 52 | 24 | GEAR-DEPENDENT | life 148 vs 200 (-52), vit 44, met at clvl 24; within the 60 allowance |
| paladin_hammerdin_guide | act2_arcane_sanctuary (melee) | 20 | 220 | 159 | 61 | 26 | REAL | life 159 vs 220 (-61), vit 47, met at clvl 26 |
| paladin_hammerdin_guide | act2_claw_viper_temple (melee) | 18 | 180 | 137 | 43 | 22 | GEAR-DEPENDENT | life 137 vs 180 (-43), vit 41, met at clvl 22; within the 60 allowance |
| paladin_hammerdin_guide | act2_duriel_lair (melee) | 24 | 220 | 203 | 17 | 26 | GEAR-DEPENDENT | life 203 vs 220 (-17), vit 59, met at clvl 26; within the 60 allowance |
| paladin_hammerdin_guide | act2_halls_of_the_dead (melee) | 20 | 160 | 159 | 1 | 21 | GEAR-DEPENDENT | life 159 vs 160 (-1), vit 47, met at clvl 21; within the 60 allowance |
| paladin_hammerdin_guide | act2_maggot_lair (melee) | 20 | 160 | 159 | 1 | 21 | GEAR-DEPENDENT | life 159 vs 160 (-1), vit 47, met at clvl 21; within the 60 allowance |
| paladin_hammerdin_guide | act2_palace_cellar (melee) | 20 | 160 | 159 | 1 | 21 | GEAR-DEPENDENT | life 159 vs 160 (-1), vit 47, met at clvl 21; within the 60 allowance |
| paladin_hammerdin_guide | act2_sewers (melee) | 14 | 120 | 93 | 27 | 17 | GEAR-DEPENDENT | life 93 vs 120 (-27), vit 29, met at clvl 17; within the 60 allowance |
| paladin_hammerdin_guide | act2_tombs (melee) | 24 | 220 | 203 | 17 | 26 | GEAR-DEPENDENT | life 203 vs 220 (-17), vit 59, met at clvl 26; within the 60 allowance |
| paladin_hammerdin_guide | underground_passage (melee) | 7 | 180 | 67 | 113 | 22 | REAL | life 67 vs 180 (-113), vit 25, met at clvl 22 |
| paladin_hammerdin_zeal_endgame90 | underground_passage (melee) | 7 | 180 | 103 | 77 | 12 | REAL | life 103 vs 180 (-77), vit 37, met at clvl 12 |
| paladin_holyfire_first | underground_passage (melee) | 7 | 180 | 157 | 23 | 9 | GEAR-DEPENDENT | life 157 vs 180 (-23), vit 55, met at clvl 9; within the 60 allowance |
| paladin_normal30 | underground_passage (melee) | 7 | 180 | 121 | 59 | 13 | GEAR-DEPENDENT | life 121 vs 180 (-59), vit 43, met at clvl 13; within the 60 allowance |
| paladin_normal30_v2 | underground_passage (melee) | 7 | 180 | 121 | 59 | 13 | GEAR-DEPENDENT | life 121 vs 180 (-59), vit 43, met at clvl 13; within the 60 allowance |
| paladin_v2_pts | underground_passage (melee) | 7 | 180 | 121 | 59 | 13 | GEAR-DEPENDENT | life 121 vs 180 (-59), vit 43, met at clvl 13; within the 60 allowance |
| paladin_v2_sac | underground_passage (melee) | 7 | 180 | 121 | 59 | 13 | GEAR-DEPENDENT | life 121 vs 180 (-59), vit 43, met at clvl 13; within the 60 allowance |
| paladin_v2_sacpts | underground_passage (melee) | 7 | 180 | 121 | 59 | 13 | GEAR-DEPENDENT | life 121 vs 180 (-59), vit 43, met at clvl 13; within the 60 allowance |
| paladin_zealot_lite | underground_passage (melee) | 7 | 180 | 121 | 59 | 13 | GEAR-DEPENDENT | life 121 vs 180 (-59), vit 43, met at clvl 13; within the 60 allowance |
| sololeveling_amazon_javazon | underground_passage (melee) | 7 | 180 | 137 | 43 | 14 | GEAR-DEPENDENT | life 137 vs 180 (-43), vit 45, met at clvl 14; within the 60 allowance |
| sololeveling_amazon_leveling | underground_passage (melee) | 7 | 180 | 62 | 118 | 17 | REAL | life 62 vs 180 (-118), vit 20, met at clvl 17 |
| sololeveling_amazon_start | underground_passage (melee) | 7 | 180 | 107 | 73 | 16 | REAL | life 107 vs 180 (-73), vit 35, met at clvl 16 |
| sololeveling_amazon_witchyzon | act2_ancient_tunnels (melee) | 19 | 200 | 149 | 51 | 22 | GEAR-DEPENDENT | life 149 vs 200 (-51), vit 41, met at clvl 22; within the 60 allowance |
| sololeveling_amazon_witchyzon | act2_arcane_sanctuary (melee) | 20 | 220 | 166 | 54 | 24 | GEAR-DEPENDENT | life 166 vs 220 (-54), vit 46, met at clvl 24; within the 60 allowance |
| sololeveling_amazon_witchyzon | act2_claw_viper_temple (melee) | 18 | 180 | 132 | 48 | 21 | GEAR-DEPENDENT | life 132 vs 180 (-48), vit 36, met at clvl 21; within the 60 allowance |
| sololeveling_amazon_witchyzon | act2_sewers (melee) | 14 | 120 | 76 | 44 | 18 | GEAR-DEPENDENT | life 76 vs 120 (-44), vit 20, met at clvl 18; within the 60 allowance |
| sololeveling_amazon_witchyzon | underground_passage (melee) | 7 | 180 | 62 | 118 | 21 | REAL | life 62 vs 180 (-118), vit 20, met at clvl 21 |
| sololeveling_assassin_leveling | act2_ancient_tunnels (melee) | 19 | 200 | 197 | 3 | 20 | GEAR-DEPENDENT | life 197 vs 200 (-3), vit 57, met at clvl 20; within the 60 allowance |
| sololeveling_assassin_leveling | act2_arcane_sanctuary (melee) | 20 | 220 | 214 | 6 | 21 | GEAR-DEPENDENT | life 214 vs 220 (-6), vit 62, met at clvl 21; within the 60 allowance |
| sololeveling_assassin_leveling | act2_sewers (melee) | 14 | 120 | 112 | 8 | 15 | GEAR-DEPENDENT | life 112 vs 120 (-8), vit 32, met at clvl 15; within the 60 allowance |
| sololeveling_assassin_leveling | underground_passage (melee) | 7 | 180 | 62 | 118 | 18 | REAL | life 62 vs 180 (-118), vit 20, met at clvl 18 |
| sololeveling_assassin_start | underground_passage (melee) | 7 | 180 | 152 | 28 | 9 | GEAR-DEPENDENT | life 152 vs 180 (-28), vit 50, met at clvl 9; within the 60 allowance |
| sololeveling_assassin_trapsin | act2_ancient_tunnels (melee) | 19 | 200 | 197 | 3 | 20 | GEAR-DEPENDENT | life 197 vs 200 (-3), vit 57, met at clvl 20; within the 60 allowance |
| sololeveling_assassin_trapsin | act2_arcane_sanctuary (melee) | 20 | 220 | 214 | 6 | 21 | GEAR-DEPENDENT | life 214 vs 220 (-6), vit 62, met at clvl 21; within the 60 allowance |
| sololeveling_assassin_trapsin | act2_sewers (melee) | 14 | 120 | 112 | 8 | 15 | GEAR-DEPENDENT | life 112 vs 120 (-8), vit 32, met at clvl 15; within the 60 allowance |
| sololeveling_assassin_trapsin | underground_passage (melee) | 7 | 180 | 62 | 118 | 18 | REAL | life 62 vs 180 (-118), vit 20, met at clvl 18 |
| sololeveling_barbarian_frenzy | underground_passage (melee) | 7 | 180 | 127 | 53 | 13 | GEAR-DEPENDENT | life 127 vs 180 (-53), vit 40, met at clvl 13; within the 60 allowance |
| sololeveling_barbarian_leveling | underground_passage (melee) | 7 | 180 | 67 | 113 | 16 | REAL | life 67 vs 180 (-113), vit 25, met at clvl 16 |
| sololeveling_barbarian_singer | underground_passage (melee) | 7 | 180 | 127 | 53 | 13 | GEAR-DEPENDENT | life 127 vs 180 (-53), vit 40, met at clvl 13; within the 60 allowance |
| sololeveling_barbarian_whirlwind | act2_ancient_tunnels (melee) | 19 | 200 | 91 | 109 | 74 | REAL | life 91 vs 200 (-109), vit 25, met at clvl 74 |
| sololeveling_barbarian_whirlwind | act2_arcane_sanctuary (melee) | 20 | 220 | 93 | 127 | 84 | REAL | life 93 vs 220 (-127), vit 25, met at clvl 84 |
| sololeveling_barbarian_whirlwind | act2_claw_viper_temple (melee) | 18 | 180 | 89 | 91 | 64 | REAL | life 89 vs 180 (-91), vit 25, met at clvl 64 |
| sololeveling_barbarian_whirlwind | act2_duriel_lair (melee) | 24 | 220 | 101 | 119 | 84 | REAL | life 101 vs 220 (-119), vit 25, met at clvl 84 |
| sololeveling_barbarian_whirlwind | act2_halls_of_the_dead (melee) | 20 | 160 | 93 | 67 | 54 | REAL | life 93 vs 160 (-67), vit 25, met at clvl 54 |
| sololeveling_barbarian_whirlwind | act2_maggot_lair (melee) | 20 | 160 | 93 | 67 | 54 | REAL | life 93 vs 160 (-67), vit 25, met at clvl 54 |
| sololeveling_barbarian_whirlwind | act2_palace_cellar (melee) | 20 | 160 | 93 | 67 | 54 | REAL | life 93 vs 160 (-67), vit 25, met at clvl 54 |
| sololeveling_barbarian_whirlwind | act2_sewers (melee) | 14 | 120 | 81 | 39 | 34 | GEAR-DEPENDENT | life 81 vs 120 (-39), vit 25, met at clvl 34; within the 60 allowance |
| sololeveling_barbarian_whirlwind | act2_tombs (melee) | 24 | 220 | 101 | 119 | 84 | REAL | life 101 vs 220 (-119), vit 25, met at clvl 84 |
| sololeveling_barbarian_whirlwind | underground_passage (melee) | 7 | 180 | 67 | 113 | 64 | REAL | life 67 vs 180 (-113), vit 25, met at clvl 64 |
| sololeveling_druid_elemental | underground_passage (caster) | 8 | 100 | 69 | 31 | 11 | GEAR-DEPENDENT | life 69 vs 100 (-31), vit 27, met at clvl 11; within the 60 allowance |
| sololeveling_druid_fury | act2_ancient_tunnels (caster) | 21 | 120 | 85 | 35 | 45 | GEAR-DEPENDENT | life 85 vs 120 (-35), vit 25, met at clvl 45; within the 60 allowance |
| sololeveling_druid_fury | act2_arcane_sanctuary (caster) | 22 | 150 | 86 | 64 | 65 | REAL | life 86 vs 150 (-64), vit 25, met at clvl 65 |
| sololeveling_druid_fury | act2_claw_viper_temple (caster) | 20 | 100 | 83 | 17 | 31 | GEAR-DEPENDENT | life 83 vs 100 (-17), vit 25, met at clvl 31; within the 60 allowance |
| sololeveling_druid_fury | act2_duriel_lair (caster) | 26 | 220 | 92 | 128 | never | REAL | life 92 vs 220 (-128), vit 25, met at clvl never |
| sololeveling_druid_fury | act2_halls_of_the_dead (caster) | 22 | 90 | 86 | 4 | 25 | GEAR-DEPENDENT | life 86 vs 90 (-4), vit 25, met at clvl 25; within the 60 allowance |
| sololeveling_druid_fury | act2_maggot_lair (caster) | 22 | 90 | 86 | 4 | 25 | GEAR-DEPENDENT | life 86 vs 90 (-4), vit 25, met at clvl 25; within the 60 allowance |
| sololeveling_druid_fury | act2_palace_cellar (caster) | 22 | 90 | 86 | 4 | 25 | GEAR-DEPENDENT | life 86 vs 90 (-4), vit 25, met at clvl 25; within the 60 allowance |
| sololeveling_druid_fury | act2_sewers (caster) | 16 | 130 | 77 | 53 | 51 | GEAR-DEPENDENT | life 77 vs 130 (-53), vit 25, met at clvl 51; within the 60 allowance |
| sololeveling_druid_fury | act2_tombs (caster) | 26 | 150 | 92 | 58 | 65 | GEAR-DEPENDENT | life 92 vs 150 (-58), vit 25, met at clvl 65; within the 60 allowance |
| sololeveling_druid_fury | underground_passage (caster) | 8 | 100 | 65 | 35 | 31 | GEAR-DEPENDENT | life 65 vs 100 (-35), vit 25, met at clvl 31; within the 60 allowance |
| sololeveling_druid_leveling | underground_passage (caster) | 8 | 100 | 69 | 31 | 11 | GEAR-DEPENDENT | life 69 vs 100 (-31), vit 27, met at clvl 11; within the 60 allowance |
| sololeveling_druid_rabies | act2_ancient_tunnels (caster) | 21 | 120 | 85 | 35 | 45 | GEAR-DEPENDENT | life 85 vs 120 (-35), vit 25, met at clvl 45; within the 60 allowance |
| sololeveling_druid_rabies | act2_arcane_sanctuary (caster) | 22 | 150 | 86 | 64 | 65 | REAL | life 86 vs 150 (-64), vit 25, met at clvl 65 |
| sololeveling_druid_rabies | act2_claw_viper_temple (caster) | 20 | 100 | 83 | 17 | 31 | GEAR-DEPENDENT | life 83 vs 100 (-17), vit 25, met at clvl 31; within the 60 allowance |
| sololeveling_druid_rabies | act2_duriel_lair (caster) | 26 | 220 | 92 | 128 | never | REAL | life 92 vs 220 (-128), vit 25, met at clvl never |
| sololeveling_druid_rabies | act2_halls_of_the_dead (caster) | 22 | 90 | 86 | 4 | 25 | GEAR-DEPENDENT | life 86 vs 90 (-4), vit 25, met at clvl 25; within the 60 allowance |
| sololeveling_druid_rabies | act2_maggot_lair (caster) | 22 | 90 | 86 | 4 | 25 | GEAR-DEPENDENT | life 86 vs 90 (-4), vit 25, met at clvl 25; within the 60 allowance |
| sololeveling_druid_rabies | act2_palace_cellar (caster) | 22 | 90 | 86 | 4 | 25 | GEAR-DEPENDENT | life 86 vs 90 (-4), vit 25, met at clvl 25; within the 60 allowance |
| sololeveling_druid_rabies | act2_sewers (caster) | 16 | 130 | 77 | 53 | 51 | GEAR-DEPENDENT | life 77 vs 130 (-53), vit 25, met at clvl 51; within the 60 allowance |
| sololeveling_druid_rabies | act2_tombs (caster) | 26 | 150 | 92 | 58 | 65 | GEAR-DEPENDENT | life 92 vs 150 (-58), vit 25, met at clvl 65; within the 60 allowance |
| sololeveling_druid_rabies | underground_passage (caster) | 8 | 100 | 65 | 35 | 31 | GEAR-DEPENDENT | life 65 vs 100 (-35), vit 25, met at clvl 31; within the 60 allowance |
| sololeveling_druid_start | act2_duriel_lair (caster) | 26 | 220 | 182 | 38 | 31 | GEAR-DEPENDENT | life 182 vs 220 (-38), vit 70, met at clvl 31; within the 60 allowance |
| sololeveling_druid_wind | underground_passage (caster) | 8 | 100 | 69 | 31 | 11 | GEAR-DEPENDENT | life 69 vs 100 (-31), vit 27, met at clvl 11; within the 60 allowance |
| sololeveling_necromancer_bone | underground_passage (caster) | 8 | 100 | 59 | 41 | 12 | GEAR-DEPENDENT | life 59 vs 100 (-41), vit 17, met at clvl 12; within the 60 allowance |
| sololeveling_necromancer_bonefinal | underground_passage (caster) | 8 | 100 | 59 | 41 | 12 | GEAR-DEPENDENT | life 59 vs 100 (-41), vit 17, met at clvl 12; within the 60 allowance |
| sololeveling_necromancer_poison | underground_passage (caster) | 8 | 100 | 59 | 41 | 12 | GEAR-DEPENDENT | life 59 vs 100 (-41), vit 17, met at clvl 12; within the 60 allowance |
| sololeveling_necromancer_start | act2_duriel_lair (caster) | 26 | 220 | 192 | 28 | 31 | GEAR-DEPENDENT | life 192 vs 220 (-28), vit 70, met at clvl 31; within the 60 allowance |
| sololeveling_necromancer_summon | underground_passage (caster) | 8 | 100 | 59 | 41 | 12 | GEAR-DEPENDENT | life 59 vs 100 (-41), vit 17, met at clvl 12; within the 60 allowance |
| sololeveling_paladin_hammerdin | underground_passage (melee) | 7 | 180 | 157 | 23 | 11 | GEAR-DEPENDENT | life 157 vs 180 (-23), vit 55, met at clvl 11; within the 60 allowance |
| sololeveling_paladin_smiter | act2_ancient_tunnels (melee) | 19 | 200 | 91 | 109 | 74 | REAL | life 91 vs 200 (-109), vit 25, met at clvl 74 |
| sololeveling_paladin_smiter | act2_arcane_sanctuary (melee) | 20 | 220 | 93 | 127 | 84 | REAL | life 93 vs 220 (-127), vit 25, met at clvl 84 |
| sololeveling_paladin_smiter | act2_claw_viper_temple (melee) | 18 | 180 | 89 | 91 | 64 | REAL | life 89 vs 180 (-91), vit 25, met at clvl 64 |
| sololeveling_paladin_smiter | act2_duriel_lair (melee) | 24 | 220 | 101 | 119 | 84 | REAL | life 101 vs 220 (-119), vit 25, met at clvl 84 |
| sololeveling_paladin_smiter | act2_halls_of_the_dead (melee) | 20 | 160 | 93 | 67 | 54 | REAL | life 93 vs 160 (-67), vit 25, met at clvl 54 |
| sololeveling_paladin_smiter | act2_maggot_lair (melee) | 20 | 160 | 93 | 67 | 54 | REAL | life 93 vs 160 (-67), vit 25, met at clvl 54 |
| sololeveling_paladin_smiter | act2_palace_cellar (melee) | 20 | 160 | 93 | 67 | 54 | REAL | life 93 vs 160 (-67), vit 25, met at clvl 54 |
| sololeveling_paladin_smiter | act2_sewers (melee) | 14 | 120 | 81 | 39 | 34 | GEAR-DEPENDENT | life 81 vs 120 (-39), vit 25, met at clvl 34; within the 60 allowance |
| sololeveling_paladin_smiter | act2_tombs (melee) | 24 | 220 | 101 | 119 | 84 | REAL | life 101 vs 220 (-119), vit 25, met at clvl 84 |
| sololeveling_paladin_smiter | underground_passage (melee) | 7 | 180 | 67 | 113 | 64 | REAL | life 67 vs 180 (-113), vit 25, met at clvl 64 |
| sololeveling_paladin_start | underground_passage (melee) | 7 | 180 | 157 | 23 | 9 | GEAR-DEPENDENT | life 157 vs 180 (-23), vit 55, met at clvl 9; within the 60 allowance |
| sololeveling_sorceress_blizzballer | act2_duriel_lair (caster) | 26 | 220 | 209 | 11 | 27 | GEAR-DEPENDENT | life 209 vs 220 (-11), vit 82, met at clvl 27; within the 60 allowance |
| sololeveling_sorceress_blizzballer | act2_sewers (caster) | 16 | 130 | 99 | 31 | 19 | GEAR-DEPENDENT | life 99 vs 130 (-31), vit 32, met at clvl 19; within the 60 allowance |
| sololeveling_sorceress_blizzballer | underground_passage (caster) | 8 | 100 | 47 | 53 | 17 | GEAR-DEPENDENT | life 47 vs 100 (-53), vit 10, met at clvl 17; within the 60 allowance |
| sololeveling_sorceress_blova | act2_ancient_tunnels (caster) | 21 | 120 | 60 | 60 | 81 | GEAR-DEPENDENT | life 60 vs 120 (-60), vit 10, met at clvl 81; within the 60 allowance |
| sololeveling_sorceress_blova | act2_arcane_sanctuary (caster) | 22 | 150 | 61 | 89 | never | REAL | life 61 vs 150 (-89), vit 10, met at clvl never |
| sololeveling_sorceress_blova | act2_claw_viper_temple (caster) | 20 | 100 | 59 | 41 | 61 | GEAR-DEPENDENT | life 59 vs 100 (-41), vit 10, met at clvl 61; within the 60 allowance |
| sololeveling_sorceress_blova | act2_duriel_lair (caster) | 26 | 220 | 65 | 155 | never | REAL | life 65 vs 220 (-155), vit 10, met at clvl never |
| sololeveling_sorceress_blova | act2_halls_of_the_dead (caster) | 22 | 90 | 61 | 29 | 51 | GEAR-DEPENDENT | life 61 vs 90 (-29), vit 10, met at clvl 51; within the 60 allowance |
| sololeveling_sorceress_blova | act2_maggot_lair (caster) | 22 | 90 | 61 | 29 | 51 | GEAR-DEPENDENT | life 61 vs 90 (-29), vit 10, met at clvl 51; within the 60 allowance |
| sololeveling_sorceress_blova | act2_palace_cellar (caster) | 22 | 90 | 61 | 29 | 51 | GEAR-DEPENDENT | life 61 vs 90 (-29), vit 10, met at clvl 51; within the 60 allowance |
| sololeveling_sorceress_blova | act2_sewers (caster) | 16 | 130 | 55 | 75 | 91 | REAL | life 55 vs 130 (-75), vit 10, met at clvl 91 |
| sololeveling_sorceress_blova | act2_tombs (caster) | 26 | 150 | 65 | 85 | never | REAL | life 65 vs 150 (-85), vit 10, met at clvl never |
| sololeveling_sorceress_blova | underground_passage (caster) | 8 | 100 | 47 | 53 | 61 | GEAR-DEPENDENT | life 47 vs 100 (-53), vit 10, met at clvl 61; within the 60 allowance |
| sololeveling_sorceress_cold | act2_sewers (caster) | 16 | 130 | 129 | 1 | 17 | GEAR-DEPENDENT | life 129 vs 130 (-1), vit 47, met at clvl 17; within the 60 allowance |
| sololeveling_sorceress_cold | underground_passage (caster) | 8 | 100 | 47 | 53 | 14 | GEAR-DEPENDENT | life 47 vs 100 (-53), vit 10, met at clvl 14; within the 60 allowance |
| sololeveling_sorceress_meteorb | act2_sewers (caster) | 16 | 130 | 129 | 1 | 17 | GEAR-DEPENDENT | life 129 vs 130 (-1), vit 47, met at clvl 17; within the 60 allowance |
| sololeveling_sorceress_meteorb | underground_passage (caster) | 8 | 100 | 47 | 53 | 14 | GEAR-DEPENDENT | life 47 vs 100 (-53), vit 10, met at clvl 14; within the 60 allowance |
| sololeveling_sorceress_start | act2_duriel_lair (caster) | 26 | 220 | 215 | 5 | 27 | GEAR-DEPENDENT | life 215 vs 220 (-5), vit 85, met at clvl 27; within the 60 allowance |
| sololeveling_sorceress_start | act2_sewers (caster) | 16 | 130 | 115 | 15 | 19 | GEAR-DEPENDENT | life 115 vs 130 (-15), vit 40, met at clvl 19; within the 60 allowance |
| sololeveling_sorceress_start | underground_passage (caster) | 8 | 100 | 77 | 23 | 12 | GEAR-DEPENDENT | life 77 vs 100 (-23), vit 25, met at clvl 12; within the 60 allowance |
| sorceress_blizzard_endgame90 | underground_passage (caster) | 8 | 100 | 51 | 49 | 13 | GEAR-DEPENDENT | life 51 vs 100 (-49), vit 12, met at clvl 13; within the 60 allowance |

## 5. REAL tables: proposed data fix (one card per table, NOT built)

Each fix is a stat-row change in `internal/plandata/build-<table>.json` (or the table file the leveler loads): move points from the damage stat to vitality in the early rows. Extra vitality points = (deficit - allowance) / life per point (Amazon, Paladin, Assassin 3; Barbarian 4; Sorceress, Necromancer, Druid 2), worst road of the table at its own clvl; `already vit` is vitality spent by the worst road clvl. Each card must keep the build viable (a vitality shift costs damage, so a two-build check and the reachcheck are its tests).

| card | table | worst road | extra vit points by clvl | already vit | spent by then | note |
|---|---|---|---|---|---|---|
| reachfix-amazon_multishot_endgame90 | amazon_multishot_endgame90 | underground_passage (melee) | 20 by clvl 7 | 0 | 30 | feasible inside the earned points |
| reachfix-assassin_sentry_endgame90 | assassin_sentry_endgame90 | underground_passage (melee) | 20 by clvl 7 | 0 | 30 | feasible inside the earned points |
| reachfix-barbarian_frenzy_guide | barbarian_frenzy_guide | underground_passage (melee) | 2 by clvl 7 | 12 | 30 | feasible inside the earned points |
| reachfix-paladin_hammerdin_endgame90 | paladin_hammerdin_endgame90 | underground_passage (melee) | 6 by clvl 7 | 12 | 30 | feasible inside the earned points |
| reachfix-paladin_hammerdin_guide | paladin_hammerdin_guide | underground_passage (melee) | 18 by clvl 7 | 0 | 30 | feasible inside the earned points |
| reachfix-paladin_hammerdin_zeal_endgame90 | paladin_hammerdin_zeal_endgame90 | underground_passage (melee) | 6 by clvl 7 | 12 | 30 | feasible inside the earned points |
| reachfix-sl_amazon_leveling | sololeveling_amazon_leveling | underground_passage (melee) | 20 by clvl 7 | 0 | 30 | feasible inside the earned points |
| reachfix-sl_amazon_start | sololeveling_amazon_start | underground_passage (melee) | 5 by clvl 7 | 15 | 30 | feasible inside the earned points |
| reachfix-sl_amazon_witchyzon | sololeveling_amazon_witchyzon | underground_passage (melee) | 20 by clvl 7 | 0 | 30 | feasible inside the earned points |
| reachfix-sl_assassin_leveling | sololeveling_assassin_leveling | underground_passage (melee) | 20 by clvl 7 | 0 | 30 | feasible inside the earned points |
| reachfix-sl_assassin_trapsin | sololeveling_assassin_trapsin | underground_passage (melee) | 20 by clvl 7 | 0 | 30 | feasible inside the earned points |
| reachfix-sl_barbarian_leveling | sololeveling_barbarian_leveling | underground_passage (melee) | 14 by clvl 7 | 0 | 30 | feasible inside the earned points |
| reachfix-sl_barbarian_whirlwind | sololeveling_barbarian_whirlwind | act2_arcane_sanctuary (melee) | 17 by clvl 20 | 0 | 95 | feasible inside the earned points |
| reachfix-sl_druid_fury | sololeveling_druid_fury | act2_duriel_lair (caster) | 34 by clvl 26 | 0 | 125 | feasible inside the earned points |
| reachfix-sl_druid_rabies | sololeveling_druid_rabies | act2_duriel_lair (caster) | 34 by clvl 26 | 0 | 125 | feasible inside the earned points |
| reachfix-sl_paladin_smiter | sololeveling_paladin_smiter | act2_arcane_sanctuary (melee) | 23 by clvl 20 | 0 | 95 | feasible inside the earned points |
| reachfix-sl_sorceress_blova | sololeveling_sorceress_blova | act2_duriel_lair (caster) | 48 by clvl 26 | 0 | 125 | feasible inside the earned points |
