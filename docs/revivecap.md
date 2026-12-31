# revivecap: the revive keeps the FULL kit floor

Card revivecap (TASK-76230). Evidence: run 129527, 76 revives = 53,520 gold, 326 skips with need-price=310.

- Gap 1: `Ctx.KitFloor` went through `reserve()`, which applies `merc.kitReservePctFullKit` (50) once the kit is full. A hero that had just shopped therefore kept half a kit after a revive and paid for potions again at the next trip. Now the floor is always `Kit x merc.kitReservePct x merc.reviveKitPct` (100 x 100 by default). V: `TestReviveKeepsFullKitFloor` (Barbarian, Sorceress).
- Gap 2: with `Ctx.Kit` unknown (0) the floor was 0. Now it falls back to the default kit price (`env.DefaultResourceTuning`: TP + minHP + minMP potions). V: same test.
- Not changed: knob defaults, `merc.kitReservePctFullKit` still applies to the hire and replace bars (`need`), the player's own revive (`reviveKitPct` forced to 0). No contract Numbers table touched.
- Side effect: a purse between price+50 and price+310 (Kit 310) no longer revives; `TestShouldRevivePurseShare` fixture gold raised 1000 -> 1100.
- Live: not verified (U). Check: earned G1 row, revive spend per hour under the cap, kit floor line shows the full kit.
