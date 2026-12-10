# Why the linuxsoak2 Sorceress has no body armour (2026-12-09)

Author: research agent (read-only: logs and code, nothing started or stopped). Tags: V = read in the log or code (file:line or quoted line), U = unverified or from memory. Soak: `~/.cache/linuxsoak2/run-20261209-1029/` (bundle didle-0.1.6, bot commit fae84d620, an ancestor of origin/main), bot log `bundle-x/didle-0.1.6/data/instances/main/logs/bot.log` plus `.log.1`, `out/samples.log`.

## Short answer

The hero never had body armour, and the bot cannot buy or wear any because its Strength is 10 and the cheapest body armour (Quilted Armor) needs 12. The gear shop is not the blocker (it bought nothing even with budgets up to 300 gold); the stat plan never moved 2 points into Strength. The earned and arena numbers used a setup-written armour kit, so they do not apply to this hero.

## (1) What the hero wears (V)

`worn at zone entry` lines carry `slot:itemClass/...`. First line of the run (14:36) and the last (15:25) show slots 1 (head), 4 (right hand), 8 (belt), 9 (boots), 10 (gloves): `1:4/306 4:5/63 8:6/344 9:7/339 10:8/334`. Slot 3 (body) is absent in every line, from the first one in the retained logs to now; the `sell: worn before` line at 15:23 names `1:Cap 4:Short Staff 9:Boots 10:Leather Gloves 8:Sash`. Body armour missing: yes, since the start of the retained log (rotated logs begin 11:05; no line ever shows slot 3). Shield and left hand also empty.

## (2) The gear shop

- Budget (V `internal/bot/leveling.go:117-135`): clvl 11 is below `resource.earlyGearMax` (15, `docs/knobs.md:540`), so `early` is true and the budget is `earlyShopBudget` (`internal/bot/povertyfarm.go:181`): `(gold - bot.gearReserve 100) * earlyShop.surplusPct 60 / 100` (`internal/plandata/povertyfarm.json:8`), and 0 unless the kit is met (potions at the kit floor and a portal). Gold 270 gives (270-100)*60% = ~100; the log shows 66 to 300 (`gear shop` lines 11:05 to 15:19: 103, 115, 111, 114, 178, 300, 163, 66). `Shop` additionally caps by the kit reserve (`internal/leveler/shop.go:119`, log `kit reserve reserve 60 ... capped` = no cut).
- Order (V `leveling.go:140-147`): `scrollFirst` (the g2g S1 rule) buys the portal scroll before the shop only when scrolls are short; potions come from the separate town chores, which run before the gear pass in a visit. So potions do eat the gold: every gear pass saw a small budget.
- Eight `gear shop ... bought null spent 0` lines in the retained logs, none ever `buying` (`shop.go:166`). The shop plans per item with `ChooseGear` over candidates whose `Slots != nil`, i.e. wearable (V `shop.go:151-153`, `leveler/equip.go:106` `Candidate`). Quilted needs Str 12; the hero has Str 10 (V, `rebuy: stock seen ... "str":10,"dex":25,"clvl":11`, 15:04). So no armour is a candidate (Leather Armor Str 15 and Hard Leather Str 20 are worse; U, from the item tables as recalled and `docs/research/sorceress-stats-2026-12-03.md:44`).
- Armour price: not available in the repo (no armor.txt here); U: Quilted Armor is cheap, tens of gold at Charsi (the budget of 66 to 300 would cover it). `docs/g1-log.md:65` (V) records the same dead end from attempt 7: "Soaky (Sorceress, fallback table has Str 0) has Str 10, Quilted Armor needs 12 ... STATALLOC 77e245d adds a class Str floor".
- Class table: `data/gearTiers/sorceress.json` has a torso entry (Greyform on a Quilted base, str 12, `qui`) but only for the fixed kit tiers (setup writes), not for shop logic. The shop has no class armour list: it scores whatever the vendor stocks and the hero can wear.

## (3) Equip: why `swaps null` (V and U)

`gear equip swaps null` = `PendingSwaps` found no item in the pack that improves a slot (`leveling.go:127`). The Boots (the hero already wears Boots in slot 9) and the Hand Axe (weapon slot holds a Short Staff; a Sorceress needs no melee weapon, `docs/sme/early-gear-policy.md`) are not upgrades. The `loot shadow: sell ... today=sell rules=keep` lines are log only: `bot.lootShadow` (`docs/knobs.md:305`, default 1) says "it never changes what the bot does", and `loot.rulesEngine` stage 3 (sell decisions) is off in the early default (`loot.rulesEngineLate` 0, dark-launch, `docs/knobs.md:270`). So today's sell code runs; nothing is held back by the preset. The app preset already sets `resource.gearDecisions 1` and `leveler.gearScore 1` (V `internal/apppreset/apppreset.go:45-47`; the bundle's `cmd/d2bot/ladder.go` at fae84d6 has the gearScore key), so equip is not in player mode. The preset does not touch loot knobs and need not.

## (4) gate_torso (V)

`internal/plandata/actgates.json:14`: Sorceress, Andariel, Normal: `"torso": true`, level 18, 6 potions; `internal/plandata/actgates.go:111` yields `gate_torso: have no body armour on` when `Equipped(BodyTorso) == nil` (`internal/bot/actgate.go:135`). It holds back only the quest `sisters_to_the_slaughter` (Andariel), log 14:54 and 14:59: `gate_torso ...; gate_potions ...; gate_level: are 8 under the level 18`. It does not hold back Blood Raven (actgates.json has only an `andariel` entry). Plainly: the Andariel quest can never start until a body armour is worn, even at clvl 18, and the Strength-10 hero cannot wear one unless stat points go to Strength (or a magic armour with lower or no Str need drops and is wearable). The level gate (8 short) binds first for now. This contradicts `docs/sme/early-gear-policy.md` ("never gate a quest for armour"; that doc says quest blocking for a naked Sorceress in Normal is gone): the 2026-12-02 gate row (`actgates.json:24`, reason: a clvl 23 proof hero with an empty torso) put it back for Andariel only.

## (5) What the earned runs do (V/U)

- Arena and held-out checks used the T18 kit written at SETUP: Greyform with Strength raised to 12 by moving points from Energy (V `data/gearTiers/sorceress.json:5` note, `docs/probes/andariel-heldout-sorceress-2026-12-03.md:25`): CHEATED, mechanics only.
- The earned levelfresh rows (`tools/provingground/scenarios/levelfresh.json`, `leveler.gearScore 1`, `resource.gearDecisions 1`; the slgear note records a clvl 19-20 Paladin hero with "no torso, no belt, defence 5" whose gate read `gate_torso` and that could not start Andariel until gearDecisions was set) show the same failure when equip is off, but what an earned Sorceress wears at clvl 11 is not shown by anything I read (U; `docs/probes/sorc-earned-2026-12-07.md` has no worn list I could match). So `earned numbers do not apply to the app` is true for the kit-staged runs and unproven for the earned ones.

## (6) Minimal fixes (not implemented; sizes are guesses, U)

1. Make the Strength floor bite: `classFloor["sorceress"] = {Str: 12}` (`internal/leveler/leveler.go:207`) should force 2 points to Strength before the table (`plan.go:113`), yet the hero is at Str 10 at clvl 11 with stat points spent (`samples.log` shows stat=0, so points went elsewhere). Find why the floor is not applied under `pointsDecisions 1` (the log also shows the `lightning_chain` fallback table, `build-drift` warnings); likely the actual defect. Small to medium (a test with two builds), highest value.
2. When the body slot is empty and Str is known short, buy one Quilted Armor as soon as Str 12 - small, follows from 1.
3. Drop `torso` for caster Normal rows or make the gate say "wear any body armour you can": a data-only edit of `actgates.json:14` (owner decision, the row carries a user note); small.
4. Raise the early shop budget when a slot is empty (`earlyShop.surplusPct` 60 is not the limit: budgets of 100-300 went unused): not needed.
5. Turning loot rules out of shadow does not touch armour: not needed.

## Open questions
- Why are the stat points not in Strength despite `classFloor` (which table spends them: log shows `lightning_chain`, samples say `sorceress_normal30`)? Needs the points-spend log lines (none retained).
- Real Quilted Armor price at Charsi and rarity of wearable armour in stock (the log shows 60 stock items rejected only for the belt slot probe).
