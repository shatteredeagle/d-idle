# Amazon stall exit: options, costs, A/B spec (2026-12-28)

> status: design note, card amastall. No play code changed; implementation cards follow the lab verdict. Tags: V = read in code, a test or a log; U = my estimate or unverified. Builds on [amazon-arrow-floor-2026-12-28.md](amazon-arrow-floor-2026-12-28.md) and [amazon-ammo-gate-2026-12-28.md](amazon-ammo-gate-2026-12-28.md).

## The state to exit

Quiver at 0, gold under the arrow price (81, V test comment `internal/town/ammofirst_test.go`), stash empty (V: no stall minute with stash of 81 or more), nothing to sell because the hero kills nothing (V: arm 129379, kills flat 736 from age 91 to 709). Lab result 2026-12-28: plain `town.ammoFirst=1` freed 1 of 4 arms; `ammoFirstQty` 140 failed on arm 129429. Thresholds do not remove the state; they only move when the purse is lost.

Two facts that shape the options:
- The Amazon starts with a Javelin and a Buckler, no bow (V `docs/earlygame.md:12`, charstats). The bot buys a bow and quiver (`internal/town/ammo.go`, `equipTodo`: bow path wears the bow once its ammo is in the pack).
- Jab accepts a javelin (V `internal/gear/gear_test.go:37-39`: Jab is true with a spear type, false with a bow; "jave is a spea per Equiv2"). Jab costs no ammo.

## Option 3 first: a non-ammo fallback attack (the only option that does not need gold)

Keep the starter Javelin and use it when the quiver is empty and gold is under the arrow price. The attack list then holds Jab (the profile bands already name Jab in the multishot row, V `classdata/profiles.json`), so the hero kills again, earns, and pays the arrows.
- Cost: play code in the hero lane. A weapon-choice rule in `equipTodo`/`wear` (`internal/town/ammo.go`): swap the right hand to the javelin when `AmmoEmpty` and gold under price, swap back when the quiver is bought; plus the loot rule must not sell the starter javelin while the bow path is active (U: I did not find where the javelin leaves the pack; "the Javelin is gone" in the `ammo.go:189` comment says it is not kept). Estimate U: 150 to 300 lines with tests, one card, two classes in the test (Amazon plus Paladin as a non-launcher control).
- Data part: the class and path table says which weapon is the fallback (a field in the Amazon build row, not a Go literal, per the build-flexibility rule).
- Risk: the swap is a UI click sequence (`wear` is verified by reading memory, V comment) and the javelin Jab is melee, so the hero fights in melee at clvl 1 to 10 with a Buckler (U: dies more; deaths per hour are 0.00 to 0.12 for the stalled Amazon, so there is room). A swap loop at the quiver boundary needs a hysteresis (swap back only when rounds are above the reserve).

## Option 1: hard arrow reserve at the first trips

Arrows before potions and Town Portal scrolls until the quiver is above N, whatever the gold: this is what `town.ammoFirst` does at or under `ammoFirstQty` (V). The failed 140 arm shows the order alone is not enough when the first purse is under 81.
- What it adds: a bootstrap hold, the starting gold set aside for two arrow buys (U: starting gold of a fresh character is not recorded in the repo, `docs/basics-audit.md:55`).
- Cost: data plus a small gate. A `SupplyRow` field (for example a gold hold per class) in `supplypolicy.json` (hero-lane data) and one condition in the potion and scroll buy (`internal/town`), about 40 to 80 lines (U). Cheap, and it is the only lever that acts before the first stall.
- Risk: the early kit (potions, portal scroll) goes unbought, so early deaths rise (U); the arm's death rate is the measure.
- Unknown (U): whether the vendor sells arrows in quantities below a full stack. The log has no quantity per buy (lane-lab). If it does, a partial buy at 30 gold would remove the 81 threshold entirely; a one-card probe (a fake-vendor read of `purchaseCost`) answers it offline.

## Option 2: empty-pack rule, sell everything sellable, keep selling each trip

- Already built behind `town.ammoFirst` (V `PovertyAdvice`: `AmmoEmpty && AmmoGold > Gold` sets sellMin 1). What remains is widening what counts as sellable: the worn Buckler or armor, spare potions, the portal scroll, the identify scroll.
- Cost: play code in the loot or town sell rules, 50 to 120 lines (U). Yield is small: arm 129379 left its stall only on a 141-gold Sash sale (V lane-lab). Selling worn gear lowers defence for a few gold.
- Verdict: weak alone; fine as a supplement to option 3. "Walk to the nearest monsters with a spare weapon" is option 3.

## Costed order and A/B spec

Rank (U): option 3 removes the state; option 1 prevents it; option 2 is a supplement. Smallest first test is option 1, because it is mostly data, and its quantity probe may remove the price floor by itself.

A/B for lane-lab (one change per night; Earned; row `level.fresh-andariel-amazon-b`; seeds 129378 to 129381 and the next four; `town.ammoFirst=1` on in both arms; `bot.deathPauseResumeMin=30`):
- Night 1: control `town.ammoFirst=1` vs option 1 (gold hold for two arrow buys at the first trips).
- Night 2: control vs option 3 (javelin Jab when quiver empty and gold under price).
- Pass for each: no run at 0 arrows under 81 gold for more than 60 vmin; kills per hour above 300 in the first 1000 vmin; at least 3 of 4 in the green band at 1000 vmin (the plain `ammoFirst=1` result is 1 of 4); deaths per hour not above the green arms (0.5 to 1.8).
- Stop-loss as for the Barbarian arm.

## Not examined

Where the starter javelin leaves the pack; starting gold of a fresh Amazon; the vendor's partial-stack buy; the first 90 minutes of the failed 129429 arm; Option 3's equip click sequence on the live client. Nothing was run in the game.
