# Sorceress clvl 16 plateau: why the farm never takes the Catacombs walk

Author: Claude (internal research run, card sorcplateau). Date: 2026-11-30. Docs only: no Go change, no live game.

Tags: V = read in the logs or code below (the worker host, `sorcproof3/fresh`, seeds 11 to 13) or in the repo; S = derived from V lines by counting; U = unverified or judgment.

## Question

`docs/probes/sorceress-proof-2026-11-29.md` section 9 (branch agent/sorcrerun): three fresh Sorceress seeds ran 1800 virtual minutes after the route-guard fix (#1793, `hopGuardWhy`). clvl 15 at minute 760 to 920, clvl 16 at 1275 to 1650, then about 60 xp per minute. Nobody reached clvl 17, Catacombs 4 (area 37) was never entered, and seed 12 died eight times. Why does a clvl 16 Sorceress keep farming the fields (areas 4, 5, 6, 9) instead of taking the Catacombs walk?

## Short answer

The picker is fine: it chooses Catacombs 4 (area 37) first, again and again (V). Three downstream mechanisms turn that choice into a field visit, and one root condition feeds all of them: a mana-starved caster with a 2-potion kit.

1. Kit gate (V): of the 137 farm-picker lines in seed 11, the Catacombs choice is followed by `area skipped ... Catacombs Level 4 ... 150 s reason=gate` 21 times, the one inspected (01:14:30) with `step refused need=route_closed ... route guard (0 mana potions < 2 (caster))`.
2. Dark Wood route ban (V): a crowd-abandon in Dark Wood (stale pack of 20 to 24 hostiles) bans Dark Wood for 600 s with reason `route`. `routeBan` then rejects EVERY target whose static walk crosses Dark Wood, which is every Catacombs, Cloister, Jail and Tamoe target, even though the hero holds the Black Marsh and Outer Cloister waypoints (`target skipped: the route crosses a banned area`, 43 lines, banned = Dark Wood 35, Stony Field 8).
3. Walks that do start die in Cloister or Barracks (V): the hero loses 100 to 190 of about 190 life within seconds of arriving in area 27 or 28 and is sent home by a kit trigger. Nothing reaches Catacombs 2 to 4.

Not the cause: the tome-id bug (S, section 5), the plan rows (section 4) and the picker (section 3).

## 1. What the three logs show (V unless marked)

Logs: `<lab dir>/sorcproof3/fresh/loadout.sorceress-example-fresh_Sorceress_{11,12,13}.bot.log` (133 MB each, JSON lines), read with grep and a small Python pass on the worker host. The bot predates the tome-id fix (agent/tomeid, merged 2026-11-30 08:37 EST).

Seed 11, minutes spent per area while clvl >= 16 (`minute` lines, S): Dark Wood 182, Stony Field 88, Black Marsh 59, town 55, Cave Level 1 45, Cold Plains 37, Blood Moor 23, Barracks 15, Outer Cloister 10, Cave 2 5. Catacombs: 0.

Seed 11 town trips: 1030 arrivals (`arrival` lines), 1341 at the end counter. Reasons for leaving a field for town (`state ... activity`, S): 141 `kit: mana potions 0/2`, 58 heal chores, 49 emergency portal, 46 `low on mana potions`, 37 `Leaving a guarded area (0 mana potions < 1)`, plus about 75 more mana-kit variants. The mana kit is the top cause of every trip.

`combat out of mana: backing off`: 9922 lines in the last 400k lines of seed 11 alone (V, a Sorceress with 63 to 65 mana casting Ice Blast, `mpbelt` 0 to 2 and `packMP` 0 to 1 in nearly every `minute` line).

## 2. The guard chain on the Catacombs walk (V, code and log)

Pick order at clvl 15 to 16 (farm picker line, seed 11, 01:42:06 EST): candidates list the progression-normal Sorceress steps with windows (Outer Cloister 12-16, Jail 1 13-16, Catacombs 2 13-17, Catacombs 3 14-18, Catacombs 4 14-18); it chooses 37 (`level plan: clvl 15 -> area 37 Catacombs 4 (in window 14-18)`, planner why: Andariel gate `boss.andarielMinLevel`).

What happens next, per pick, in the order of `internal/bot/goal.go` `target`:

- a. `routeBan(s, a)` (`goal.go` around line 955): walks `Mover.Route(cur, target)` hops and returns the first hop for which `routeBanned` is true. `Navigator.Route` (`internal/nav/route.go` line 261) is a plain door graph: it never uses waypoints. From town the Catacombs hop list always contains Stony Field and Dark Wood, although the bot uses waypoints (254 `wp: used` lines, e.g. 6 -> 1 from Black Marsh) and the Outer Cloister waypoint (activated 01:36:37) make the real walk skip both.
- b. `routeBanned(h, target)` (`goal.go` line 909) exempts only bans with reason `whyUnreachable`, `whyNavStuck`, `whyBorderLoop` (the nav-fault skips, codereview3 C1 comment). A `route` ban, set by `crowd: walk abandoned` (`areaskip.go`, 600 s), is not exempt. So one crowd-abandon in Dark Wood makes 37, 36, 35, 29, 27 and 7 each "cross a banned area" and `target` re-picks until the picker lands on a cleared field (cascade at 01:42:06: 37, 36, 29, 35, 27, 7 skipped, then 6). Each skipped target also receives the Dark Wood ban end as its own avoid time (`r.avoid[a] = until`), so they stay unavailable until 600 s after the crowd event (`area ban lifted` bursts at 00:51:52, 01:28:15, 01:42:43, 02:17:08, V).
- c. Even with no route ban, `guardedAreasNoFarm` / `areaGuardWhy` close the Monastery road when `task.RouteWhy` says `N mana potions < 2 (caster)`. That reason appears in 725 `route guard: blocked monastery` lines of seed 11 (467 plus 258) against 272 plus 160 `route guard: open` lines (S): the road is closed about 63 percent of the evaluations. The arrival burst is the worst moment: the save-point relaunch at each level-up hour runs before the chores (`xp at risk ... save point` right after `arrival`, 01:14:28 and 01:42:05), so the hero stands in town with the kit as it came back from the field (0 mana potions) and the first pick is refused with `gate`. The 150 s skip then keeps 37 out until after the chores have run once, which is a short loss; the damage is the repetition (21 gate skips of 37).
- d. `hopGuardWhy` (#1793) is only reached when a walk is under way. It does what its comment says: a hero already in a field uses the mid-route verdict. The `Walking to Catacombs Level 4` minute lines at 02:18 (area 28), 02:30, 02:40 (area 27) show walks that cross it. So the fix works: walks start (V), but they end in the Cloister or Barracks (point 3 in the short answer).

## 3. Why walks that start end in Cloister or Barracks (V, S)

`area summary` for areas 27 to 30 in seed 11 after clvl 15 (about 100 lines, S): minutes 0 to 2 per visit, xp 0 to 800, `lifeLost` 5 to 193 per visit. Area 28 (Barracks) visits cost 43 to 193 life in 1 minute or less each, with 3 to 14 kills. The `death` list of seed 12 (V, `death report`): 8 deaths, 6 of them in Barracks (area 28), 1 Dark Wood (clvl 10), 1 Underground Passage (clvl 13). The brief said the cluster was in Outer Cloister (area 27); the death report names Barracks (28) as the death area, 27 being the area of entry.

Death `why` fields in seed 12 (V): `route guard closed (1 mana potions < 2 (caster))` and `route guard closed (3 healing potions < 4)`: the Barracks floor and kit guard fire while the hero is already deep in the level (`areaLeaveWhy` / `BarracksWhy` give a mid-route verdict that still asks 4 healing potions in the Barracks), so it turns back through a level full of Black Rogue archers with Ice Blast and 0 mana.

Seed 11 reached area 29 and 30 twice (02:34, 02:45): the walk is not blocked, it is expensive.

## 4. Plan rows are not the cause (V)

- `internal/plandata/levelplan-normal.json`: the `sorceress` class has `active: false` (build `sorceress_normal30`), so the v3 slices (`catacombs` 13-18, `catacombs_late` 15-24 with `no_merc_add` 2, `forgotten_cellars` 15-24) are NOT in use for the Sorceress; only the `paladin` class is active. The picker uses the progression-normal rows (the candidate list in the farm picker line). If someone activates the Sorceress rows, note `catacombs_late` enters at 15 + 2 = 17 without a merc (the run has no merc), so a clvl 16 hero still would not qualify.
- `Plan.Pick` (`internal/bot/plan.go` line 504): with 37 not excluded it returns Catacombs 4 (best in window 14-18 at clvl 14 to 18). When 37 is excluded it falls to 36, 29, 35, 27, 7, 6, 5, 4 in that order (the cascade in section 2b), and the last step is "past every window, last eligible", `level plan: clvl 16 -> area 5 Dark Wood (past every window ...)`. That is the plateau farm: fields whose windows ended at 12 to 14.
- `windowExcluded` / `Floor` only matter when the last step is past its window (`Floor` > 0 and a cleared step still has the level in its window); the log shows `cleared` sets of [4,5,6,9,13] which are cleared fields, so the picker does not start a fresh game; it keeps farming leftover packs (about 60 xp per minute, S from the sorcproof doc).

## 5. The tome-id hypothesis (S)

`inv-tp-dump` lines, seed 11: `hastp` true in 1287 `area` dumps, false in 47 `area` plus 34 `verdict` dumps (6 percent). In 66 of the false lines the dump reads `tome class=518 where=inventory counted=0 raw70=no70`, i.e. a tome the reader counts as empty; 15 more list no portal item. The `no town portal` route-guard reason appears once in seed 11 (and once in seed 13, 4 times in seed 12) against 725 mana-potion blocks. Scroll purchases (`shop: bought Scroll of Town Portal`: 705) show the bot restocks, so the tome is plausibly really empty at those moments. U: whether `counted=0` is ever a false negative of the old tome reader cannot be told from these logs (needs the `raw70` field under the fixed bot). Verdict: the tome-id bug is a minor, separate effect, at most 6 percent of the town visits; it does not explain a 0 Catacombs result.

## 6. Why the kit is always short (S, U)

- Gold: the pack holds 100 to 900 gold at the arrival, the stash 4000 to 13000 (`minute` lines). `town: withdrew gold for the kit` appears 49 times, `town: no withdrawal for the shop, stash gold reads 0` 8 times (early game). Mean `town budget` in is 447 gold, spent 303; `goldFloor` 300; `trip budget` emergency trips 117.
- Shop: only `Minor Mana Potion/60` and `Minor Healing Potion/30` are offered (`shop: potion stock`, 978 visits): 2 mana potions restore about 60 mana, about one Ice Blast volley, so the kit empties in seconds at clvl 16 (U: Ice Blast mana cost and potion size not read from tables here).
- The planner shadow says it itself: `warnings=unsupported_points,mana_starved,tourist` at every clvl 15 and 16 line (520 plus 466 lines). The skill plan (`Ice Blast/4`) leaves 63 to 65 mana for the entire run, with no Energy Shield, no mana gear.

So the kit guard (`N mana potions < 2 (caster)`) is not a bug; it correctly says this hero cannot survive the road. The defect is that the Sorceress never fixes the kit: the combat plan has no mana economy at clvl 15 and 16.

## 7. Root cause and what is not known

Verdict (S from V lines): the plateau is the product of (A) a mana-starved build that cannot hold a 2-potion kit, which closes the Monastery road for most of the time (gate skips, kit trips), (B) a 600 s `route` ban on Dark Wood that blocks every Catacombs target by the static door graph even though waypoints skip Dark Wood, and (C) a Cloister and Barracks leg that costs most of the life bar in seconds (the 8 deaths of seed 12 follow from (C) with (A)'s empty kit).

Measured (V): 21 gate skips of area 37 and 5 plus 1 route bans (Dark Wood, Stony Field) leading to 43 target skips, seed 11.

Unknown (U):
- whether the Dark Wood ban was a genuine hazard or a stale pack that the hero never needed to cross (the hero was farming Dark Wood itself when the crowd formed; the ban reason is `route` and the walk was the farm walk).
- whether A alone suffices: with the kit open, the 01:42 cascade still blocked 37 because of B (V). So B alone also suffices to block it for 10 minutes, repeatedly.
- area 29 to 37 life loss under a fixed kit is not measured (no run had 2 mana potions in the Barracks).

## 8. Extra logging that would settle it

All small, in the places named, no behaviour change:
1. `target`: log the route hops and each hop's ban reason when it skips (`avoidWhy[b]`, ban end), so the log says `banned Dark Wood reason=route until ...` instead of only `banned: Dark Wood`.
2. `routeBan` caller: log whether a waypoint in the route list would have skipped the banned hop (`Mover.Route` plus waypoint set), to prove (b).
3. Step refusal: log the kit (mana belt, mana pack, healing, tp) next to `step refused need=route_closed`, and when the save-point relaunch ran relative to the chores.
4. A per-visit line for areas 27 and 28: life at entry, mana at entry, first-pack ids, time to leave and the trigger (the `state ... activity` text already holds the trigger).
5. `inv-tp-dump` keep `raw70` and the tome quantity stat for every `hastp:false` line, to close the tome question under the fixed bot.

## 9. Fix candidates for the owners (not done here)

Ordered by confidence; each is a proposal for the leveler or farming owner, none verified:
1. `routeBanned`: treat a `route` ban of a hop as passable when a waypoint within the route skips it (the codereview3 C1 exemption extended to the crowd ban). V that the static graph ignores waypoints; U that the walk can actually skip Dark Wood from the Black Marsh or Outer Cloister waypoint at that moment.
2. A build row for the Sorceress that fixes mana (more mana potions in the caster kit above 2, the kit size scaling with clvl, a mana-gear or Energy Shield step) before the Cloister; otherwise the guard keeps the road closed for good. This is a plan-table change (build flexibility rule), not a skill-id literal.
3. Bound the Barracks leg: the mid-route verdict should not demand 4 healing potions after the hero has entered the Barracks; today it turns a started walk into a retreat through the worst level. U.
4. A fresh-game rule or a longer `Floor` is not the fix: the pickers `cleared` sets show the fields are known to be cleared, and the xp is simply low there.

## Dead ends

- Plan windows and `Pick`: correct (section 4).
- Tome id: minor (section 5).
- Longer rows: the sorcproof doc already says a longer row is no fix.
