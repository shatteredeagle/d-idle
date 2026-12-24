# Why the town "resupplying" state never completes in Lut Gholein (Druid 6724, Assassin 6721), and what SoloLeveling does

> status: research (card slresupply, TASK-75733, branch agent/slresupply). Docs only: no Go, no data, no game, nothing pushed. Target classic 1.14d offline.

Tags: V = I read the file:line or the log line in this run; S = taken from a cited doc; U = not read, or my inference. Logs are the lane-lab Act 2 R1 arms of night 2026-12-23 (pin `2493e3510a`, V `ARM.txt`), read in place with grep and sed, nothing copied. Arms: Druid 6724 (`SXD26724`), Assassin 6721 (`SXX26721`), Amazon 6716 (`SXA26716`), plus the sibling Assassin 6722 (`SXX26722`) as the control that did reach the Lut Gholein NPCs. All are Proving Ground (d2d) runs, not the real game (V `pg-...` instance ids, `d2dworld:` lines).

## 1. Findings first

1. **Gold is not what stalls the state.** In both stalled arms the chores that fail are `heal` and `shop`, and they fail with `town: npc not found or not reachable: not in the unit table and no preset position` for the Act 2 healer (classes 178 Fara, 176 Atma) and the shop NPC (177 Drognan). The hero never reaches an NPC, so the purse is never consulted (V Druid log lines 224562-224564, 224568-224573 of the `.bot.log`; Assassin 128000-128583 region, same text). The healer costs no gold in D2 (U, game knowledge; SoloLeveling's `Town.heal` has no gold test, V section 5).
2. **The stall is a life problem the hero cannot fix.** Both heroes arrived in Lut Gholein at about 24 percent life (V Druid `Life 24% in town and healing did not help`, Assassin `Life 25% ...`), with 0 potions and 0 town portal scrolls, so nothing but the healer can lift life. The low-life gate then holds the hero in town forever (section 3).
3. **The hold is silent to the watchdog.** `lowLifeWait` keeps `StateResupplying` and makes no progress mark, so the 240 s per-state clock for `resupplying` fires: ladder rung 5, area skip, pause with `retrying in 5m`, later `1h` (V Druid 258230, 690496; `internal/bot/config.go:98`). Restarts do not help because the cause (no NPC found) comes back on every arrival. Druid ended with 61 pauses and 16 restarts, life 40/166, gold 126 (V `.bot.log` 690496 and the last `minute` line).
4. **Gold does shape what the visit could do, but only after the NPC problem is fixed.** At 126 gold the kit shop wanted 320 and stash gold read 0, so no withdrawal (V `town: no withdrawal for the shop, stash gold reads 0 ... "gold":126,"need":320`). A healer visit would still have run first and restored life.
5. **Why the NPC is missing is not established (U).** Control: Assassin 6722 reached Lut Gholein, talked to Atma (176) and Fara (178), and finished `heal` and `repair` and `shop` chores at 05:23:50 to 05:23:54 (V `SXX26722` log lines 365867, 366418, `chores done ... "done":["bulkid","repair","belt","shop"...]`). Its walk failures start later, at 05:26:21 (V 383939), so the same code both works and fails in Lut Gholein. The preset path (`town.NPCPresets` in `internal/d2dworld/world.go:766`) is wired and `LayoutRead` is always on (V `internal/d2denv/env.go:111`), and the probe says Fara is a monster preset of level 40 (S `docs/probes/town-npc-presets-2026-12-04.md`). So either the `levelmonsters` reply of this d2d build lacks those presets, or the merge drops them on re-read; the log does not say, because only the object-preset count is logged (V `world.go:761`).
6. **Amazon 6716 is a different stall, not this one.** It paused in Stony Field (area 4) with the reason `sweep Blood Moor (bot: no progress)`, 0 `npc: walk failed` and 0 `wait_heal` lines (V). It shares the empty kit (gold 13, 0 potions, 0 tp, life 57/134) but not the resupplying state. I did not read why it made no progress (U).
7. **SoloLeveling would not stall here.** Its town loop runs every step in sequence, each step gives up quietly when it cannot afford or find something, and a broke hero is sent to farm gold, not to wait (section 5).

## 2. What the "resupplying" state needs to finish

`StateResupplying` is a state label for the whole town leg: portal home, chores, portal back (V `internal/bot/state.go:18`). The leg is `advanceTrip` (V `internal/bot/goal.go:677-855`):

| Stage | Needs | Source |
|---|---|---|
| 0 go home | a way to town: portal scroll or tome charge, a walk fallback, or a waypoint. Without it the trip is abandoned after 1 failure (`town trip abandoned`) | V goal.go:699-716; the Druid's `action failed ... town: no town portal available` x5 at 04:30:58 |
| 1 chores | `Town.Chores` runs the steps in a fixed or routed order and swallows a failed step: it logs `town chore failed` and carries on, so a trip with failed heal and shop still reports `chores done` and moves to stage 2 | V `internal/town/chores.go:486-491`, Druid log `chores done ... "shop: town: npc not found..."` |
| 2 settle | wait `PortalSettleMs`, then end the trip or set `returnTo` | V goal.go:792-812 |
| 3 back to field | life at or above the resume line, else the trip ends and the low-life gate takes over | V goal.go:813-833 |

The gold gates inside the chores (V `internal/town/chores.go:36-135`): potion trips are not raised below `TripMinGold` (60, `internal/env/tuning_resource.go:103`), the empty-belt trip needs `KitPotionGold` (30, :105) or the belt trigger, the shop's kit wants more than 126 at clvl 15 (`need 320` in the log), `mercrevive` skips on gold (V `merc revive skipped: gold`). None of these block the trip from ending; they only make it buy less.

What does block it from ending well is stage 3's resume line: `belowResume` is `LifePct < EngageLifePct` (V goal.go:2255-2258). A hero at 24 to 40 percent life never leaves town. The only thing that raises life in town is the healer or a potion (goal.go:2250-2252 comment, S "life does not regenerate by itself in D2", not checked live).

## 3. Why it cannot finish at 70 to 126 gold, 0 potions, 0 tp (the loop, V)

`lowLifeGate` (goal.go:2262-2289) in town with life under the resume line and no trip running:

1. `healFails++`; at `healFailLimit` (3, goal.go:2244) it calls `lowLifeWait` and returns true.
2. `lowLifeWait` (goal.go:2344-2358) holds for `lowLifeRetry` (2 minutes), logs `low life and no way to heal: waiting before retrying` (V Druid 04:31:08), sets `StateResupplying` with the reason, and pauses `WatchMs`.
3. After 2 minutes it clears `healFails` and a new heal trip runs (`life below the resume line`, `GoldFloor` 300). The healer is not found again, the chore fails, `chores done` ends the trip, and step 1 repeats.
4. The watchdog (`stuckCheck`, observe.go:451-490) counts no progress in `resupplying` for 240 s, which is less than the two-minute cycles can break. Ladder: rung 1 skips the target (here Sewers Level 2 or Rocky Waste, "nav-stuck"), rung 2 needs the field, rung 3 leaves and re-enters the game (V loop.go:768), rung 4 restarts, rung 5 pauses (Druid 04:32:17 first pause, 61 pauses by 05:37).
5. Re-entering the game does not heal (the character keeps its saved life, V Druid zone entry `life 166/166` then `Life 24%` six seconds later at 04:31:08 in the same town visit; U on why the first reading differs). The g2e comment "a new game starts in town, which heals" (goal.go:2320) does not hold here.

The count at 70 to 126 gold is incidental. The same loop would hold a rich hero in this state. What makes gold matter is the second half of the kit: with 0 potions and 0 portal scrolls the hero has no way to leave and come back, no belt, and `GoldFloor` 300 and `RecoveryKitGold` 500 (V `tuning_resource.go:110`) are above the purse, so the recovery rules also stand by (S `docs/research/sl-andariel-retreat-2026-12-24.md` finding 7: the hero reaches the door with no potions, no TP and almost no gold).

## 4. How the Act 2 hero got there (V, brief)

- Druid: farmed Act 1 to Andariel with 0 potions and 0 tp, hit `no town portal available` five times in the Catacombs (04:30:58), failsafe rung 3 started a new game, the quest board then took the Warriv boat (`handed in act1_done/sail_east`, 04:31:02), arrival Lut Gholein `life 166/166`; the planner at once chose `clear:48 Sewers 2` for the Radament skill book at clvl 15 with `zone shadow ... word=too hard`, walked out, and came back at 24 percent (V lines 223779-224561).
- Assassin: arrived at 04:48:55 with gold 70, 3 potions, no tp; the planner chose `farm band rocky_dry_hills ... Rocky Waste`, took the waypoint to Stony Field (area 4, Act 1, `wp: used 40 -> 4`), fought, came back to Lut Gholein at 25 percent and hit the same NPC failure (V 93969-94075, 128000-128583).
- Both were `Unverified` runs stopped by lane-lab; the arms are earned (`writes after start: 0`, V Druid `run.log` result line) but VOID, so none of this is a gate reading.

## 5. What SoloLeveling does in town with no gold

Paths: `SL` = `~/d2d-lab/priorart/SoloLeveling`, `KS` = `~/d2d-lab/priorart/Kolbot-SoloPlay` at `6ce7462` (V `git log`).

- **Town loop is unconditional and in fixed order.** `Town.townTasks` runs: unfinished quests, runewords, cubing, `heal`, identify, clear inventory, buy book, `buyPotions`, tome, `shopItems`, keys, `repair`, merc revive, gamble, equip, stash, junk (V SL `libs/SoloLeveling/Functions/TownOverrides.js:25-100`). Nothing waits on gold or on life; a step that cannot do its work returns and the next step runs.
- **Heal is first, free, and failure-tolerant.** `Town.heal` is `if (!this.needHealing()) return true; if (!this.initNPC("Heal","heal")) return false; return true` (V KS `TownOverrides.js:81-86`); the caller ignores the return. The main script also heals itself at the top of the loop when `hp/hpmax < 1` (V SL `libs/bots/SoloLeveling.js:29-32`). SL has no state named "resupplying" and no stall timer on the town leg (U, absence not proven beyond these files).
- **Potions and repair are gated on can-afford, not on a trip.** `buyPotions` returns false with no tome (V TownOverrides.js:357-361); `needRepair` computes `canAfford = me.gold >= me.getRepairCost()` and skips the repair action if not (V :1295-1302, :1342).
- **A broke hero farms gold, it does not wait.** `Check.brokeAf()` is true at clvl 15 and above when gold is under 10 000 / 25 000 / 50 000 (Normal / NM / Hell) unless gold is over 1000 with a working weapon, and it adds the pickit line `[name] == gold # [gold] >= 1` (V KS `Functions/Globals.js:747-759`). It is read by the script chooser: Blood Raven when `!me.summoner && brokeAf`, Tristram `|| brokeAf`, Countess `|| brokeAf` (V Globals.js:436, 456, 468). Under clvl 15 there is no broke rule and a poor hero keeps clearing the same list of scripts (V Globals.js:752 `me.charlvl < 15`).
- **Normal gold floor before Act 3 style repeat farms** is `Check.Gold` 25 000 (V Globals.js:733-742); not relevant to the stall.
- SL has no analogue of our two-minute town hold. The nearest idea is its "town chicken": `Town.heal` after a potion-less fight and `Town.goToTown` (S audit T/G rows, `sololeveling-alignment-audit-2026-12-23.md` G12-G14). Whether it ever heals a hero that lost its NPC is U.

## 6. Ranked change list (all NEEDS OWNER; I changed no code)

1. **Make the healer reachable in Lut Gholein, and say why when it is not.** NEEDS OWNER. First step is a diagnostic: log the NPC preset count and the missing classes from `mergeMonsterPresets` (`internal/d2dworld/world.go:732-775`), and when `npc: walk failed ... no preset position` fires in a town, dump the unit table classes and the preset list once. Then fix the cause: if the `levelmonsters` reply lacks the monster presets, take Fara's and Atma's positions from a second source (the `debug presets` named rows, S probe doc); if a re-read drops them, keep the merged presets across a game re-entry. Table: `internal/town/acts.go:44` Act 2 row (`Heal: {178,176}`), data not code. Lane: bot (town, d2dworld is navbot's file, so a nav card for the world side).
2. **Give the town hold a way out that does not need an NPC.** NEEDS OWNER. When `healFails >= healFailLimit` and the healer is unreachable, buy or take a healing potion, or walk to the waypoint and use the Act 1 healer (Akara) via the waypoint or the boat, or accept a low-life leave with a fixed margin instead of holding. Knobs: `healFailLimit` (3, goal.go:2244, a const today), `lowLifeRetry` (2 min). Lane: bot (`internal/bot/goal.go` is a hot file: one integrator per day).
3. **Make the hold count as progress, or let the failsafe skip it.** NEEDS OWNER. `lowLifeWait` should call the same progress mark a chore does (or the 240 s `StateStuckSec["resupplying"]`, `internal/bot/config.go:98`, should be raised for the `wait_heal` reason), so the hero does not burn restarts, new games and 61 pauses on a cause they cannot change. Lane: bot (`observe.go`, `loop.go`).
4. **Do not leave the safe town for a hard zone with an empty kit.** NEEDS OWNER. At arrival the Druid walked to Sewers 2 with 3 potions at clvl 15 (`zone shadow: word=too hard`, planner reason `Radament quest: skill book`) and the Assassin went to Act 1 Stony Field on a "copied from the shipped Paladin level plan" band. Gate the quest and farm planner on the kit (the cards TASK-75545 bosskitbudget and TASK-75547 potiontier) and on the stash/withdraw state before the first walk out. Tables: `internal/plandata/levelplan-normal.json`, `internal/plandata/progression-normal.json`, `internal/env/tuning_resource.go` (`KitMinHP 4`, `RecoveryKitGold 500`, `KitGateLevel 8`). Lane: bot (planner) and hero (kit).
5. **Broke rule like SoloLeveling's `brokeAf`.** NEEDS OWNER. Under the purse line at clvl 15 and above, pick the gold farm (Blood Raven, Tristram, Countess in Act 1; the Act 2 equivalent is U) instead of the quest or level plan, and add the low-gold pickit. Already proposed as M17 and M18 of the audit (S `sololeveling-alignment-audit-2026-12-23.md` rows G12, G13, M17, M18). Tables: `internal/plandata/farm-runs.json`, `internal/loot/rules.go` (`goldfloor`, TASK-1907). Lane: bot and hero.
6. **Let a failed healer visit end the trip as failed.** NEEDS OWNER. `Town.Chores` returns nil even when `heal` failed (chores.go:486-491), so the trip reads as done and `noteTownFutile` and the budget treat it as spent (V `trip budget: trip done ... spent 0`). A failed `heal` with life below the resume line should return a typed error so `advanceTrip` can switch to item 2 at once. Lane: hero (town).

Order of value for the Act 2 night: 1, 3, 2, then 4 and 5. Item 1 may make 2 and 3 unnecessary for this seed, but the loop (section 3) stays reachable for any other missing NPC, so I would still do 3.

## 7. What I did not read

- Why Amazon 6716 made no progress in Blood Moor (U); its arm is a different stall.
- The Druid's and Assassin's `.jnl` files (158 MB), the `taps.log` and the board files. I used `.bot.log` only.
- Whether the d2d build in these arms differs from the one the NPC-preset probe used (S probe says 34 monster presets in level 40; the arms log only the object count).
- Real-game (non-d2d) behaviour of the healer in Lut Gholein: not part of this question and not tested.

## 8. Glossary suggestions (for the report, not written here)

- "town hold" or "wait_heal": the `lowLifeWait` state where a hero stays in town below the resume line.
- "broke rule": SoloLeveling's `Check.brokeAf`, the purse line that switches the script list to gold farms.
