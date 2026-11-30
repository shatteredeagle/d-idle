# Why the Paladin clone row stays at clvl 20 (loadout.paladin-example-clone)

> status: current diagnosis (agent paladinstall, branch agent/paladinstall, 2026-11-30). Docs only: no Go change, no game. Author: Claude (agent paladinstall).
> Tags: V = read in a recorded log line or in code in this worktree (named); S = read in another doc; U = unverified or inferred.

## 1. Answer in one paragraph

The hero does not stall because of the level plan. In all three seeds of the last recorded rerun the town portal supply reads as EMPTY after one of the fresh-game cycles (V), the route guard then closes every Act 1 road and the Tower (`no town portal`), the picker excludes areas 20 to 37 as GUARDED (not cleared), and `Plan.Pick` takes the old "last eligible, past every window" fallback: Black Marsh, Stony Field, Cave 1, Cold Plains, Blood Moor at clvl 20 (15 to 30 XP/min). The hero buys town portal scrolls (V, three per visit, four visits) but the reader keeps saying empty, so the guard never reopens. `windowExcluded` and plateau2 look only at CLEARED fields, so they cannot help. Most likely cause of the false empty (U): `d2denv.Reader.UnitStats` answers the PLAYER's stat vector when the item id equals the player id, and after the fresh game the tome's id (`addr`) is 0x1 instead of 0x2. One extra log field confirms or kills this (section 6).

## 2. What evidence exists (and what does not)

- Only one record covers this row after TASK-1322: section 7 of [paladin-late-proof-2026-11-29.md](../probes/paladin-late-proof-2026-11-29.md) (V, read). It says "stopped, not judged" and blames "cleared fields not re-farmed".
- Raw logs of that rerun, V (worker host, lab dir `paladinrerun/out1`): `loadout.paladin-example-clone_Paladin_{11,12,13}.bot.log`, 17 to 22 MB each, last write 22:38 EST 2026-11-29; no result JSON. I read seed 11 in full detail and checked seeds 12 and 13 for the same signature.
- NO record exists of a run AFTER plateau2 (commit f3fd7e004, 22:50 EST): the lab dir has no later output, and plateau2's own card says "lab rerun pending" (V, TASK-1341 result line). If a post-plateau2 run was made elsewhere, its logs were not available to me; the stall I explain is the one in these logs. Plateau2 cannot change it either way (section 5).

## 3. Timeline, seed 11 (V, bot log, EST, wall clock of the lab host)

| time | line | meaning |
|---|---|---|
| 21:48:07 | `level plan: clvl 20 -> area 35 Catacombs 2 (in window 15-24)` | TASK-1322 row `catacombs_late` works |
| 21:49 to 21:56 | planner alternates Catacombs 2/3 and Tower Cellars 1 to 4; `farm picker ... "cleared":[23,35,36]` | one visit clears each field |
| 21:56:02, 21:59:27, 22:00:42, 22:02:11 | `new game requested` (`from=farmreset.go:283`), then the same six fields again | fresh-game loop DOES run and re-farms (so the clvl 20 "cleared fields not re-farmed" reading of section 7 is not what the logs show up to 22:03). XP 601k to 604k over four cycles, one Catacombs visit gave +8.8k (604,569 to 613,397 at 22:03:19) |
| 22:03:45 | `inv-tp-dump ... tome class=518 addr=0x2 counted=4 raw70=4` | last good read |
| 22:03:48 | `new game requested` (5th), first dump after re-entry: `hastp:false ... tome class=518 addr=0x1 counted=0 raw70=no70` | tome now at addr 0x1 and reads empty |
| 22:03:50 | planner still picks Catacombs 2, `farm picker excluded:[8] cleared:[]` | the plan itself is fine |
| 22:04:07 | `tp-debounce-flip verdict:false raw:false looks:4303 held_s:120`, `step refused needs_potions: kit trip held back: town portal missing, no way home` | 120 virtual seconds of "empty" confirmed |
| 22:04:10 | `route guard: blocked monastery (no town portal); route guard: blocked tower (no town portal)`, `guard: leaving guarded area 24 first (no town portal)`, `invariant field-entry-no-kit missing=town portal area=24 gold=296966` | the road and tower guards close |
| 22:04:10 | `farm picker chose 6 excluded:[5,7,8,10,20..37] cleared:[]`; `level plan: clvl 20 -> area 6 Black Marsh (past every window, last eligible (leaves at 11))` | areas 20 to 37 are EXCLUDED, NOT CLEARED: the Floor rule of `Pick` does not apply, the old fallback runs |
| 22:06:04, 22:07:58, 22:26:08 | `shop: bought Scroll of Town Portal` x3 each, `shop: visit ... "tp":0,"tome":true` | the bot buys scrolls; dump still `hastp:false counted=0 raw70=no70` (22:06:05, 22:07:56, 22:26:04) |
| 22:14 to 22:38 | minute line `"tp":5` while `inv-tp-dump` says `hastp:false` and `kitgate ... kit trip cap reached, missing town portal` | the two readers disagree for 25 minutes |
| 22:38 | end | clvl 20, +39k XP (162/min average, about 20/min after 22:04) |

Fallback lines in the whole seed 11 log (V, `grep`): areas 6, 4, 9, 13, 3, 2 chosen with `past every window`; refusals `area not allowed now: Underground Passage Level 1 (10): route guard (no town portal for the underground_passage road)` repeated (code `earlyroute.go:124`).

## 4. The same signature in seeds 12 and 13 (V)

| seed | last good tome read | first `hastp:false` (tome addr 0x1, `raw70=no70`) | first `past every window` | `no town portal for` refusals in log |
|---|---|---|---|---|
| 11 | 22:03:45 `counted=4` | 22:03:48, right after fresh game 5 | 22:04:10 | see section 3 |
| 12 | 22:00:08 `counted=5` | 22:01:54, right after fresh games 10 and 11 | 22:02:19 | 33 |
| 13 | 21:55:50 `counted=5` | 21:55:55, after fresh game 3 | 21:56:10 | 32 |

None of the three recovers: every later `inv-tp-dump` of every seed keeps `addr=0x1 counted=0 raw70=no70` until the stop, through further fresh games (seed 11: 8 in total, seed 12: 13, seed 13: 6) and through repeated scroll purchases. XP 6.5k to 65k gained, deaths 0 to 4, matches the section 7 table.

## 5. Why the fixes so far could not touch it

- TASK-1322 (`catacombs_late` row, V `docs/plan/data/levelplan-normal.json`): data only; it works while the guard is open (section 3, 21:48 to 22:03).
- plateau2 (`windowExcluded`, V `internal/bot/plan.go:615-632`): counts `o.Cleared` (or `o.Exclude`) when no `Cleared` set is given, and the `Floor` refusal only fires when a CLEARED field covers the level. In this stall `farm picker` shows `"cleared":[]` with 22 areas in `excluded` (V, 22:04:10, 22:05:20 lines): the guard fills `excluded` through `guardedAreasNoFarm` (V `internal/bot/routeguard.go:300-315`: the road and Cellar guards add areas 7 to 37; `earlyRouteWhy` adds 5 and 10; `barracksGuardWhy` adds 28 to 37). plateau2's doc already says "guarded roads ... keep the old fallback on purpose" (V `docs/levelplan3.md` section 11) and "the lab fallback came from fields excluded but not cleared, U which" - this log answers the U: the guard.
- `hopGuardWhy` (V `routeguard.go:215`) only softens the potion floors in the field; it has no verdict for a missing portal.
- Barracks floor: not the cause here (the hero is clvl 20, `route.barracksMinLevel` 11, V knobs.md; no `Barracks` refusal in the log).

## 6. Root cause chain and what is still U

1. V: tome reads empty (`counted=0 raw70=no70`) from the first dump after a fresh game, in three seeds, and stays so. The same instant the tome item's `addr` changes from 0x2 to 0x1 (V, all three seeds; every earlier good read has 0x2).
2. V (code): `combat.PortalQty` returns 0 when stat 70 is absent (`internal/combat/portal.go`, per [tomefix.md](../tomefix.md) table row 1); `Reader.UnitStats` returns the PLAYER's stat vector when `id == p.ID || id == p.Addr` BEFORE looking at `Extras.Items[id]` (V `internal/d2denv/reader.go:~145-160`). The player's vector has no stat 70, so a carried item whose id equals the player id reads `no70`.
3. U: the player id is 1 in the lab d2d and the re-entered game numbers the tome 1. Not shown because no log line prints the player id (I grepped the seed 11 log: none). Alternative explanations still open (U): (a) the tome really is empty and bought scrolls vanish (shop logs say bought, V, but no scroll item ever appears in `portal_items`); (b) `Extras.Items` for id 1 loses `Qty` through another producer path (tomefix rows 9/10); (c) the id -1 "not yet numbered" sharing (tomestat "Left").
4. V: the guard reads `hasPortalSource` (resource.go:460), the minute line `tp` and the shop's `TPCount` read `town.scrollCount` (shop.go:1094): two code paths, and they disagree for 25 minutes (V, 22:14 `tp 5` against `hastp false`). Whichever is right, the road guard trusts the one that says empty, with 296,000 gold in the stash (V `stashGold:295666`).
5. V: `kit trip held back: town portal missing, no way home` then `kit trip cap reached` (kitgate.go:157): the resupply loop gives up after 2 trips, so the hero never repairs the reading and the Catacombs stay shut for the rest of the run.

## 7. Extra logging needed to close the U (no code written here)

Smallest set, all log-only, in the next lab rerun:
1. In `dumpTP` (internal/bot/tpdump.go): add `player_id` (`s.Player.ID`, `s.Player.Addr`) and, for each portal item, the unit id AND the raw `Extras.Items[id]` entry (`Qty`, present or absent). If `player_id == tome addr` the section 6 item 3 hypothesis is confirmed; if not, the Extras entry says whether Qty is missing at the producer.
2. Log the tome and every scroll found by `dump items` at the shop visit end (`shop: visit`), with unit id and `Qty`: tells whether the three scrolls bought actually exist after purchase.
3. Add `hastp` and the source of the minute line `tp` to the same minute line (one field each), so the two readers can be compared per minute instead of by hand.
4. In `farm picker`, log the reason each excluded area is excluded (guard name or cleared), so a guarded fallback is visible at once.

Offline check, no game: a unit test with a `Snapshot` whose player id and a tome id are equal and `Extras.Items[id].Qty > 0`, asserting `UnitStats(id)` returns stat 70. If it fails (it should, by the code read), the fix is to resolve the id against the item map first or to key the player separately; that is an owner decision (`internal/d2denv`), not made here.

## 8. Not-causes ruled out (V)

- Planner window: `level plan` says `in window 15-24` until 22:03:50 (V).
- Clearing speed or deaths: seed 11 had 0 deaths, `reflex` potion lines normal.
- Gold: 1,030 to 1,300 on hand, 295k stashed (V); scrolls cost 90 each and were bought.
- plateau2: no run exists after it (section 2), and its rule is orthogonal (section 5).
- Secondary, V: the fresh-game cycles give little XP when a field is respawned thin (`area summary xp 8 to 56` per cellar); the first Catacombs visit after a new game gave the large gains. Worth checking once the guard stays open, not before.
