# bosspurse: vendor gear buys leave the boss-trip purse alone

`ChorePlan.BossPurse` is the gold a boss trip leaves town with. The weapon buy (`weaponShopReserve`, 1000, U) took about
1000 of it. `Town.purseFloor` (set from `plan.BossPurse` at the start of `Chores`) now raises both `weaponReserve()` and
`gearReserve()`, so no vendor gear buy leaves the pack below the purse. Class-agnostic (no class check; build data
unchanged). `TestBossPurseStaysInThePack` (Paladin, Sorceress) runs at the default `GearDecisions` again.
Status: merged, not verified live; the live box (earned G1 row) stays open.
