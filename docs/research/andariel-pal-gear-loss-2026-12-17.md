# Why the clvl 15-17 Paladin fought Andariel in a dagger and a belt (card gearB, 2026-12-17)

> status: finding, docs only. No code changed, no game. Companion of `docs/research/andariel-pal-retreat-2026-12-17.md` (branch agent/andinv, which called the gear a gap). Tags: V = counted in the bot log of run `level.fresh-andariel-b-recert` seed 6123 (read only) or read in code; S = secondary; U = inference.

## Answer
The hero did find, wear and buy gear. It lost it again by dying, and the body was almost never taken back. It is not a scoring, requirement or slot problem and not a loot/shop gap against SoloLeveling.

## Evidence (V, bot log, 972k lines)
- Found and worn: 190 `equip: found gear worn` lines (Cap, Leather Armor, Sash, Targe, Boots, Gloves, Dagger, Wand, Spiked Club, Quilted Armor); `leveler.gearScore` 1 and `resource.gearDecisions` 1 were on. Shop bought Sash 14, Belt 3, Quilted Armor 2, Spiked Club 2, Short Sword 1.
- Lost: 45 `character died` lines in the run (clvl 7 to 17). Each death leaves the worn set on the body (`worn set changed ... now ""`).
- Bodies: 45 `corpse decision` lines, 14 retrieve, 31 not (no goal 9, crowd/area took a death in 12 h 9, killed by a boss 4, gave up after 3 corpse runs 4, death spiral 3, second death 2). Of 34 field attempts, 0 retrieved. "Abandoned, resetting" 42 times starts a fresh game so the game moves the body to town (V d2d per docs/d2d-spike.md): `corpse: recovered in town` happened ONCE (13:44:50, worn 0 to 7) against 41 `not found in town, giving up`.
- The failing shape (12:29:02 to 12:29:27): the pending try counter reaches 3 within about 2 s of the new game (`giving up tries 3`), then the standing sweep logs `found in town at start` 478 times in the run and the equip count never rises. `TakeCorpse` (`cmd/d2bot/corpsewire.go`) returns found=true as soon as a corpse with items is listed, whether or not the interact took it, so a click that did not land counts as a try. Why the interact fails in 40 of 41 cases is U (the one success gives no timing difference in the log).
- Rebuy: 67 `poverty rebuy` lines, 7 spent anything. `rebuy: stock seen` 261 times, viable 0 for most (rejected mostly "wrong body slot", "over the price cap", strength/dex). The gold goes to potions and scrolls: shop bought Minor Healing Potion 1016 (30 gold each), Town Portal 449, Antidote 97. Gold at the end 7.
- Final state (results.json): dagger and belt worn, 17 pack pieces (rings, amulets, jewels, charms) not wearable at clvl 17 or not better.

## SoloLeveling parity (S, docs/research/death-is-inevitable-act1-2026-12-11.md:56)
SL ends the game on death and the next game's first act is the corpse pickup in town (Kolbot routine, retry rules U). SL buys potions, scrolls and keys, not vendor armour. So SL does not out-buy us; it out-recovers us: it always takes the body, we mostly do not.

## Fix proposal (not done: outside this card's lane)
1. Lab lane (`cmd/d2bot/corpsewire.go`, d2d interact): make `TakeCorpse` report taken only when the corpse's item count drops or the worn set grows, and verify why the interact misses in town (distance to the corpse, load timing). Needs a live check: new game after a field death with gear on the body, log `debug corpses` before and after the interact.
2. Bot lane (`internal/bot/corpsereset.go`, `corpseTownStep`): do not spend the 3 tries inside the first seconds; count a try only after the grace and after a successful move to the corpse cell, and keep the pending state until the corpse list is empty or 15 min. Test with `fakeTaker` for Paladin and Sorceress (existing `corpsereset_test.go`).
3. Policy (owner call): `retrievalDecision` abandons "killed by a boss" (champion/unique packs count) and "crowd killed it here" bodies; with item 1 fixed the reset path costs nothing, so those rules need not skip the town pickup (they only forbid walking back in).

No default moved; no knob involved.
