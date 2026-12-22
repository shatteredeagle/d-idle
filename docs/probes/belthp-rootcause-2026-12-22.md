Author: Claude (agent beltrootcause)

# Why a Necromancer reaches the Andariel door with 0 healing potions (2026-12-22)

> Evidence: the bot log of arm SXNB2863 (`~/.cache/andyrecert/night-2026-12-18-L`, `bot.log.zst`, 1.12 M lines) read with a script, plus the files named. Offline only. V = read in a line named here, S = from a card's own text, U = not proven. Card `belthprootcause`.

## Answer

The premise "0 potions with gold available" is false for 11 of the 12 zero-potion decisions (V). The hero is gold-starved the whole run: each boss-retreat loop spends the few coins on town-portal scrolls, mana and antidotes, and healing is 30-gold Minor potions.

## Numbers (V, 2863 log; `boss decision`, `minute`, `shop: visit` lines)

- 12 of 50 `boss decision` lines read `potions 0` (the 6-of-18 in the necrogate probe counts only lines with a full kit read). The `gold` of the last `minute` line before each: 25, 12, 12, 216, 17, 17, 17, 45, 28, 28, 0, 0 (clvl 13 to 19). 11 are under 50 gold, one reads 216.
- `shop: visit` 796 times, `broke:true` 388 (49 percent), `gold >= 100` in 329. Total bought: Minor Healing 1082, Minor Mana 853, Town Portal scroll 769, Antidote 458; 168069 gold spent. Final purse 140 at clvl 20.
- Example (log line 200564, 10:17): visit with gold 25, `wantHP 2`, `bought {}`, `broke true`, `town: no withdrawal for the shop, stash gold reads 0`; the fight that follows drinks the last two potions (`belt=hp=0`), reflex guard `no healing potion in the belt`, boss decision `potions 0`.
- Price read in single-item visits: Minor Healing 30 gold; scrolls and mana are priced per visit (U for unit prices).
- The one case with gold (line 608810, gold 216): `escape ... hasTP false`; the visit before bought 3 scrolls yet logged `portal source still empty after restocking` and `tp 0`. That is a portal-source read problem, not a potion one (U, no card; out of scope).

## Cause chain

1. The board gate asks 1 potion and no gold (`internal/plandata/actgates.json` necromancer row line 20, slgate-none, owner decision D1), so the boss script starts with a near-empty purse (V).
2. Every staged retreat is a portal round trip: a scroll per trip, `trip n/4` per run (`boss decision` lines). Restarts after "cancelled from outside" rebuild the runner and the count (S, TASK-75428).
3. The "emergency" trip fires on `Belt.HP == 0` (`internal/bot/goal.go:561` resource trip, `:569` kit trip, `:593` healing floor). It is a no-potion trip, not a life-critical one, and with 25 gold the shop buys nothing (`internal/town/shop.go:239-285`, `broke`).
4. So the run loops: no gold, no potion, retreat, trip, no purchase, die or time out, restart.

## Existing cards against it (V = read in the diff or card, nothing here ran live)

| card | covers | verdict |
|---|---|---|
| 75351 manasupply (agent/manasupply, unmerged) | kit gate counts pack mana, class data carries spare mana | mana only (S: its card); moves a classtraits row (CFG for a changed row) |
| 75393 kitcountmp (agent/kitcountmp, unmerged) | `kitRead` counts pack mana (`internal/bot/kitgate.go` kitRead, MP from the belt only on main) | mana only, no effect on healing or gold |
| 75319 slsmall-town (agent/slsmall-town, unmerged, CFG: release/gates.json) | heal/stash thresholds at SoloLeveling values | stash withdrawal 100 per clvl may help the broke visits; stash gold reads 0 in 2863 so it buys nothing here (V line 200564) |
| 75337 beltmp (merged) | belt repair frees a mana column | no |
| 75268 manatripgate (merged) | mana trip on the SoloLeveling rule | no |
| actgates slgate-none | board gate 1 potion | the cause of step 1, deliberately (D1) |
| 75389 necrogate (merged) | `pullMinPotions` 1 to 4 (V `internal/boss/encounters.json:151` necromancer row reads 4 on main; arm 2863 ran before it); `carryAntidotes` already 8 | at 25 gold the door check cannot be met, so it turns the empty kit into a hold only if the hold is gold-aware (U) |
| 75428 tripcancel (agent/tripcancel, unmerged) | stops the guard cancelling a run while the staging portal is open | fixes the restart reset, not the purse |

## Not covered: filed as card `bossgold` (TASK-75434)

No card makes the door or a restart gold-aware: nothing asks "can this purse buy one healing potion and one scroll" before the boss script (re)starts. TASK-75434 proposes that check after a retreat or death only, as a `needs_gold_farm` hold, so D1 (no new board gate) stands. Wiring touches `internal/bot/goal.go` (hot file): it goes to the integrator as a patch.

## Live check

A necro Andariel arm shows no `boss decision` with `potions 0` and gold below 60; a `needs_gold_farm` hold line instead.
