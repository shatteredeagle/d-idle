# Amazon broke-start melee exit (card amameleeexit, TASK-76128), 2026-12-29

> status: built dark, offline tests only; lab arms not run. Tags: V = read in code or a test in this branch, S = from the night-2 probe ([amazon-lever-night2-2026-12-28.md](amazon-lever-night2-2026-12-28.md)), U = unverified.

## What it does (knob `town.ammoMeleeExit`, default 0)

Stall state (S, arms 129444, 129447, control 129437/129438): ammo 0, gold 19 to 27, under the 81 gold arrows; the bow in hand makes `gear.WeaponProblem` return "launcher without quiver", `gearFilter` drops every skill, the basic swing with a bow and no arrow hits nothing, so no kills, no gold, no arrows for 700+ vmin.

With the knob on, in the town ammo chore (V `internal/town/ammo.go`):
1. `meleeExitDue`: class row `meleeExit` true in `internal/town/supplypolicy.json` (data, Amazon only; no class literal in Go), bow path, bot-decided gear, right hand not pinned, launcher worn, 0 rounds, no ammo for it in the pack, no thrown stack in the pack, and purse plus stash under the price of the restock lines at the act's vendor (`purchaseCost`, 81 gold at Charsi, V `TestAmmoFirstNeed`).
2. `buyAmmo` then calls `stowLauncher` instead of buying: it clicks the right-hand slot, waits for the bow on the cursor and clears the cursor into the pack (same click pattern as `shelveOffhand`). The weapon hand is empty; combat already swings the basic attack with an empty hand (`WeaponProblem` "amazon has no weapon equipped" empties the skill list, V `gearcheck.go`). No combat code changed.
3. `meleeExitHeld` (knob on, empty weapon hand, a launcher in the pack) makes every later visit run the ammo chore (`Chores`, one line). When the purse covers the arrows, the existing path buys them (`AmmoPlan`: launcher in pack means arrows only), and `wearRanged` puts bow and quiver on (`equipTodo`).
4. Off: every added branch is gated by `t.tune().AmmoMeleeExit != 0` (the existing `ammoTodo` and `buyAmmo` run the old code); the existing tests pass unchanged (V).

Tests (V, `go test -p 1 ./internal/town`): `TestAmmoMeleeExit` (Amazon broke off, on, rich on; Sorceress and Paladin with a stray bow and the knob on keep it) and `TestAmmoMeleeExitRewear` (stow at 40 gold, then 600 gold: arrows bought, bow worn again).

## Pin and arms

- config_hash after this change: `abf83a76d223` (`go run ./cmd/effcfg --app`, written to `release/gates.json`).
- flip_plan: bundle `ammo-melee-exit`, instance doofer, window 2h; ledger row `data/darklaunch/town.ammoMeleeExit.json`, review_by 2027-01-01.

Lane-lab pass criteria (row `level.fresh-andariel-amazon-b`, Earned, `town.ammoFirst` 1, `bot.deathPauseResumeMin` 30; control = night-1 ammoctl arms):
- 4 treatment seeds: no stretch at 0 arrows under 81 gold over 60 vmin; kills/h above 300 on at least 3 of 4; no arm flat at clvl 8 to 9 at 1000 vmin; deaths at most 18 on green arms.
- 2 forced-broke seeds (setup gold 0 and ammo 0 declared in the run record before the start): gold at least 81 and ammo above 0 by vmin 60.

## Caveats (all U)

- Bare-handed damage of an Amazon at clvl 8 to 9 against Blood Moor and Cold Plains monsters is unmeasured; it may be too low to earn 81 gold, and deaths may rise (Buckler in the left hand, no weapon).
- The stow click sequence and `ClearCursor` into a full pack are only run against the fake world; live client unverified. A full pack makes `stowLauncher` return an error each visit (the hero stays with the bow, as today).
- The hero must make a town visit with the knob state seen: the stow happens only in a town ammo chore. The bot trip that brings a broke hero to town was not changed.
- A thrown stack in the pack disables the exit (the javelin Jab fallback, card amajab, owns that case; it never engaged in the night-2 arms, S).
- Gold: purse plus stash is compared with the price; whether the gold chore withdraws stash gold for arrows was not traced.
- Not a melee weapon swap: no spare weapon is equipped (re-equip rules of `starterWeapon` would need a change), only bare hands.

## Needed from the bot lane (not done, `internal/bot` is not mine)

- The `saving_for` "a town portal scroll" (73 gold) loop (S: 106 and 153 decision-journal lines in arms 129444 and 129447) pulls the broke hero to town about every cycle and back to the Blood Moor. With the exit, each town visit is where the bow comes off and where it goes back on, so the loop is tolerated, but a broke hero should not trip for a scroll it cannot pay: gate the `saving_for` trip on gold at least the price, or skip the portal scroll step while `AmmoFirst(...).Empty` and gold is under the arrow price (`internal/bot/kitgate.go` `AmmoGold`).
- Wiring check: `town.AmmoFirst` into the poverty gate (card ammofirst) must be on for the "gold now at least the price" trip to fire; the exit alone only re-wears the bow on a visit the bot already makes.
