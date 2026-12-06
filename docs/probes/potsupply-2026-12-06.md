# potsupply: pack potion drink window (card potsupply, 2026-12-06)

Author: Claude (agent potsupply, TASK-2463). Setup is CHEATED (level, kit, potions, Rogue merc): mechanics and direction only.

## Change (V, offline tests)
`combat.packDrinkPct` (55; 0 = old window). With no healing or rejuvenation potion in the belt, a fight drinks the strongest pack potion below this life percent, where it was only below `combat.drinkRejuvPct` (35), a window a crowd crosses in one tick above the chicken line (25). Class-agnostic (`packDrinkLine`, `internal/combat/packdrink.go`); tests `TestPackDrinkWindowKnob`, `TestPackDrinkLines` on Amazon and Sorceress. Ships ON (no dark-launch row). The in-fight belt refill (moving several potions in one panel visit) and a better potion grade by level were NOT done.

## Measurement (V counts, bot logs)
`d2scenario bossarena plan -class Barbarian -axis level -values 22 -build barbarian_melee_normal30 -gear auto -merc on -retreat on -belt hp1,hp1,mp1,mp1 -from-town -budget 45`, runner-judged `boss_killed`, writes after start 0, seeds registered before any run (`data/seeds/heldout.d/potsupply.json`). Arms differ only by `-knob combat.packDrinkPct=0`.
| arm | lab | seeds | valid | kills | chickens | pack drinks |
|---|---|---|---|---|---|---|
| A (0, old window) | M4 | 2400-2407 | 8 | 1 | 15 | 16 |
| B (55) | M4 | 2400-2407 | 8 | 2 | 15 | 20 |
| A/A (0) | M1 | 2408-2415 | 6 (2 void) | 0 | 17 | 23 |
Paladin clvl 18 sanity (default table, B only, seeds 2416-2423, M4): 8 of 8 kills, 0 deaths (the earlier kit-solid cell was 10 of 10). Its A arm (M1, slow) was cancelled unfinished; the Windows lab run was killed by its watchdog (4 blocked) and is not counted.

## Reading (I)
No effect measurable at n=8: kills 1 against 2 sit inside the A/A spread, chickens 15 against 15 (A/A 17). Pack drinks rose only from 16 to 20, so the pack drink is not the limiting factor: each costs a panel visit of about 1.2 s for a 12 percent Minor Healing, less than the crowd takes. The flat chicken count says the potion supply lever is a stronger grade (Light/Greater Healing) or an in-fight refill, not the window. The knob stays at 55 (no regression seen on the Paladin) but is not evidence of a Barbarian gain.
