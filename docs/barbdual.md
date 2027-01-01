# Barbarian dual wield (card barbdual, TASK-76224)

Stand-in seat only (ADR 0036 item 7); player runs unchanged. Tags: V verified (read), S secondary, U unverified.

## SoloLeveling (G1 closed)
Paths below are under `~/d2d-lab/priorart/SoloLeveling/libs`.
- V `config/Barbarian.SoloLeveling.js:141`: the weapon line takes a Magic+ Mace or Scepter, or a runeword sword or mace, str req <= 118, `[tier] == tierscore(item)`.
- V `SoloLeveling/Functions/ItemOverrides.js:110` and `:120`: Barbarian one-hand weapon types get `bodyLoc = [4, 5]` (right then left hand). Swap slots `[11, 12]` at `:195`.
- V `ItemOverrides.js:283`: the equip loop equips when `tier > getEquippedItem(bodyLoc[j]).tier`, slot 4 first, then 5.
- V `ItemOverrides.js:39`: an empty slot reports `tier: -1`.
- U (newer Kolbot core, not SL's own copy): an item with no tier line scores -1 (`NTItemParser.js:186-194`). Then a shield and the starting axe score -1, and a second qualifying weapon beats the shield. SL holds two weapons.

## Why ours never did (V, reading code and the G1 retry log)
- V: `gear.NeedsPair` read only `main_attack` rows. `build-sololeveling_barbarian_start.json` has none, and it is not in `gear.buildNames`, so `leveler.pairOffhand` (already wired in equip.go and shop.go) never fired for the SL tables. The shield stayed and Double Swing stayed uncastable.
- Fix (this card): `internal/gear/dualwield.go` and `dualwield.json`. A build outside `buildNames` takes the pair skill from its class row (`bar` -> Double Swing) from the skill's reqlevel (skills.txt, 6). No class check in Go. Builds with `main_attack` behave as before.
- Data home: the brief asked for a field in `profiles.json`. `combat` imports `gear`, so `gear` cannot read it. The field is `internal/gear/dualwield.json`. `profiles.json` is untouched.
- V (scratch leveler test with real tables, not committed): `ChooseGearFor("sololeveling_barbarian_start", 9, ...)` with a worn axe and buckler and a Scepter and Mace in the pack gives Scepter in the right hand and Mace in the left. With one pack weapon it gives the Scepter as main and keeps the shield.

## Main weapon never upgrades (explained, outside this card's owns)
- V gear score: a Scepter-size weapon outscores the Hand Axe (27 against 72 at 12 average damage), so scoring is not the cause.
- V log (G1 retry, lines 13128 and following): the loot rule `g-junk` (`internal/lootrules/starter.json:46`, `internal/loot/pickit_starter.json:48`) drops low, normal and superior items, e.g. "Left alone: plain or inferior item: superior Scepter". No candidate reaches the pack. `g-empty-slot` only keeps a weapon for an empty slot. The log also shows `gearshop (not needed)`, so the vendor path buys no weapon.
- Patch for the hero lane (a separate card, owns internal/lootrules): a ground rule that keeps a one-hand weapon whose base average damage beats the worn one (need = "weaponupgrade"), tier B. For the shop, let the gear-shop need test also fire on a weapon slot whose best vendor base beats the worn one.

## Live check
Earned G1 Barbarian row: zone-entry lines show a weapon better than the starting one and Double Swing casts with two weapons held. Not run (no live work in this lane).

## Why it did not fire on the G1 attempt 3 arms (card barbdual2)
- V (arm logs, exp-g1-bar-2027-01-01, bot.log.zst): the plan DID fire. `leveler: equipped ... Short Sword -> lArm (was Small Shield)` appears 17, 10 and 13 times in arms 129547, 129548, 129549.
- V: each swap was undone by town. `equip: found gear worn slot=shield item=Small Shield` appears 18, 12 and 13 times (plus 2 Bucklers in 129549), right after the leveler swap, at the next town visit. `town.foundGear` (internal/town/rebuy.go) scored the worn off-hand sword at 0 armor, so the pack shield beat it. The hero left town with the shield again, hence class 329 in slot 5 at 97+ percent of zone entries.
- Fix: `foundGear` and `stockUpgrade` (shop.go) leave the off-hand slot alone while it holds a weapon (data `Kind == weapon`, no class check). Test `internal/town/offhand_weapon_test.go` (Barbarian and Assassin); it needs the game tables and skips here (U: not run).
- Not the cause (V, log): candidates (a) a second weapon was carried, (b) the leveler equip step swaps, (c) and (d) the plan fired, so the flag and NeedsPair answer yes.
- Live read: earned Barb arm, zone-entry `worn at zone entry` shows slot 5 with a weapon class (not 329) in most entries.
