# Barbarian keeps and buys a better one-hand weapon (card barbweapon, TASK-76227)

Tags: V verified (read or offline test), S secondary, U unverified.

## Cause (V, from docs/barbdual.md on agent/barbdual and the code)
- `g-junk` (starter.json) and the pickit `junk` row dropped every low, normal or superior item, so a superior Scepter stayed on the ground while the hero swung the starting Hand Axe (3-6).
- `town.stockUpgrade` skipped every melee weapon ("only a launcher is upgraded here"), and `ShopUpgrades` returned early under the armor reserve (10000 gold in Normal), which a clvl 9 to 12 hero never holds.

## What changed
- New need `weaponupgrade` (`lootrules` need kinds, the rules adapter). Wanted when the item is a one-hand melee base (`loot.MeleeOneHand`: no two-hander, launcher, thrown or missile weapon) that the hero can wear now (class, strength, dexterity, level) and whose base average damage beats the worn weapon by `loot.MinMeleeGain` (2, same bar as `MinLauncherGain`).
- Worn weapon = the weakest one-hand melee weapon held in the main or pair hand (`Ctx.WornMelee`), so a Barbarian holding one good weapon and one poor one keeps another good one. Zero (rule off) when the main hand holds a two-hander, a launcher or nothing, and under the player gear policy (`resource.gearDecisions` 0, the default): nothing would wear what is kept.
- Ground rules: `g-weapon-upgrade` (rules engine) and `weapon upgrade` (pickit), keep, tier B, prio 50, qualities normal, superior, magic. Both engines agree (V `TestBarbarianKeepsBetterOneHandWeapon` judges each case twice).
- Gear shop: `stockUpgrade` buys the best vendor one-hand melee base with more base damage than a worn one-hander, and uses `weaponShopReserve` (1000 gold, or the merc revive reserve when higher; U) instead of the armor reserve for it, because a vendor weapon is a few hundred gold. `NeedShopUpgrade` and the early return of `ShopUpgrades` also pass when `weaponShopPossible` finds a base in the item table that beats the worn weapon and is affordable (the vendor stock is unknown until it is open; the visit buys only what the stock holds).
- No class check in Go: the rule reads the worn base and the item table. Two classes in the tests (Barbarian and Paladin, plus a Sorceress and an Amazon case for the class-neutral and launcher paths).

## Not done here
- Wearing the kept weapon is the leveler's job (`gear.ChooseGearFor`, agent/barbdual). Nothing in `internal/bot` or `cmd/d2bot` is needed for the pickit and the shop.
- U: the armor reserve is untouched; only the weapon slot uses the lower reserve.

## Live check (open)
Earned G1 Barbarian row: zone-entry lines show weapon damage above the starting 3-6 by clvl 9, and the log has "Left alone" lines for no superior Scepter. Not run (no live work in this lane).
