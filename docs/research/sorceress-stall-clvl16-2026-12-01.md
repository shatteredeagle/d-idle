# Why the fresh Sorceress stalls at clvl 16 to 17: diagnosis of two proof runs

Author: Claude (internal research run, card sorcstall). Date: 2026-12-01. Docs only: no Go change, no live game, logs read-only.

Tags: V = read in a log or in code at the named place; S = counted or derived from V lines; U = unverified or judgment. Classic 1.14d (offline lab d2d), not D2R.

Follows `docs/research/sorc-clvl16-plateau.md` (older plan, seeds 11 to 13, before the link-wait, floor and sorcstd changes) and the two run records (`docs/probes/sorceress-proof-2026-11-29.md` section 10, branch agent/sorcproof4; `docs/probes/sorceress-newbuild-2026-11-30.md`, branch agent/sorcnew2, commit 6483b80c8). The old-build logs (`sorcproof4`) were not re-read in full: the old build is used only through the figures in section 10 of the proof doc (S). The detailed evidence below is the NEW-build log, seed 12: `<lab dir>/sorcnew/fresh/loadout.sorceress-example-fresh_Sorceress_12.bot.log` (498148 lines, bot `348b791b2`, 1643 minute lines).

## Short answer

The hero does not stall on one bug. It stalls because three things multiply:

1. The xp it can safely earn at clvl 16 is about 77 xp per minute and falling, while the remaining need is 6 thousand xp to clvl 17 and 75 thousand to clvl 18 (S, section 1). The only places that pay 200 to 1700 xp per minute (Outer Cloister, Barracks, Jail 1, Tamoe Highland, Underground Passage 1) are the ones the hero cannot hold: they cost 100 to 190 life per minute of a 201 life bar (V).
2. A mana-starved Charged Bolt build (65 max mana, 0 energy, one 30 mana Minor Mana Potion at 60 gold) burns 933 mana potions in the run and is gold-limited; the route guard `N mana potions < 2 (caster)` therefore closes the Monastery road and Tamoe Highland most of the time, so the picker is pushed to cleared fields (V, section 3).
3. The Catacombs walk that does start (127 `Walking to Catacombs Level N` states) is a Cloister, Barracks, Jail transit with no waypoint shortcut until Jail 1, and it ends in Barracks flee, a link-wait abort or death (V, section 4). Catacombs was never entered.

Plus a measuring problem: the scenario row asserts skills that the shipped table spends points on only at clvl 18 to 24 (and Energy Shield, which the table deliberately does not buy), so the row cannot pass at clvl 16 and may not pass in 1800 virtual minutes at all (V, section 5).

## 1. The numbers that frame it (V from `minute` lines, S for the sums)

| clvl | first minute line | minutes at that clvl | xp gained per minute |
|---|---|---|---|
| 13 | 329 | 119 | about 240 |
| 14 | 448 | 212 | about 160 |
| 15 | 660 | 347 | about 127 |
| 16 | 1007 | 636 (to the end, 1643) | about 77 |

- End state (V, last `minute` line): clvl 16, xp 269068, maxLife 201, maxMana 65, deaths 2, `potionsUsed` 1445, `arrivals` 1225, `relaunches` 117 (chicken 33, leave 28, newgame 13, savepoint 43).
- Next level thresholds (U, from memory of the D2 experience table; the log's first clvl 16 xp, 220277, matches the table's 220165 to within one kill): clvl 17 at 275206 (6138 short, about 80 minutes at the clvl 16 rate), clvl 18 at 344007 (74939 short, about 970 minutes at 77 per minute). So even one more hour would have shown clvl 17 but Teleport (clvl 18) is more than a day of this pace away. The old build's best seed (13) reached clvl 17 at line 1586 with 276852 xp (S, proof doc section 10); at that pace clvl 18 lies near line 2100, beyond the 1800 virtual minute budget (`loadout.json` row budget, V): the Teleport assertion is out of reach for this row unless the pace changes, not just the stall.
- xp per minute by area at clvl 16 and above vs before it (V, `area summary` sums; first minute at clvl 16 is 01:06:44 EST):

| area | min at clvl 16+ | xp per min at 16+ | life lost per min | xp per min before 16 |
|---|---|---|---|---|
| 27 Outer Cloister | 93 | 196 | 45 | 291 |
| 28 Barracks | 25 | 265 | 99 | 448 |
| 6 Black Marsh | 81 | 91 | 19 | 84 |
| 5 Dark Wood | 70 | 82 | 20 | 231 |
| 4 Stony Field | 68 | 75 | 14 | 261 |
| 17 Burial Grounds | 63 | 38 | 9 | 54 |
| 3 Cold Plains | 64 | 9 | 5 | 183 |
| 2 Blood Moor | 52 | 5 | 0 | 84 |
| 29 Jail 1 | 0 | n/a | n/a | 1105 (3 min) |
| 7 Tamoe Highland | 0 | n/a | n/a | 1679 (5 min) |
| 10 Underground Passage 1 | 0 | n/a | n/a | 781 (31 min) |

The fields at clvl 16 pay 5 to 90 xp per minute (leftover packs of a game that is already cleared: the farm picker lines show `cleared` [5,6,19] and `stalepack=27/28`). The only areas that pay more are Cloister and Barracks, at a life cost of 45 to 99 per minute.

## 2. Why Charged Bolt and not Ice Bolt: it is the table, not a bug (V)

- `example-fresh` is the shipped example: the row `loadout.sorceress-example-fresh` (`tools/provingground/scenarios/loadout.json`) asserts the class default table, V from the run's `class-aware start` line: `combatProfile=sorceress/cold levelerBuild=sorceress_normal30`. `leveler.SelectBuild` returns `sorceress_normal30` for a fresh Sorceress (V, `internal/leveler/build.go` const `SorceressNormal30`; build-catalog `sorceress_blizzard` has `defaultVariant sorceress_normal30`).
- The table `internal/plandata/build-sorceress_normal30.json` at the run's commit is the community order from the user decision 2026-11-30 (Option A, sorcstd #1865; its `note` says so): Charged Bolt clvl 2 to 5 plus the Den point, Frost Nova 6, Static Field 7, Charged Bolt 8 to 10, Telekinesis 11, Frozen Armor 12, Charged Bolt 13 to 17 (and 19, 20, "main attack to clvl 20"), Teleport 18, Ice Bolt 21, Ice Blast 22, Glacial Spike 23, Blizzard 24 on, no Energy Shield, vitality 5 per level and energy 0 on every row.
- So the 12 Charged Bolt, 1 Frost Nova, 1 Frozen Armor, 1 Static Field and 1 Telekinesis the log shows (V, 16 `skills: allocated` lines, `points not spent` 0) are exactly the rows up to clvl 16. Ice Bolt is a clvl 21 row. `Ice Bolt kills = 0` is therefore by design at clvl 16 (V by the table), not a leveling defect. This is the plan table doing what it was told: no fix applies there, only the pace to clvl 21 matters.
- One more detail (V): the card sorcfloor (TASK-1367, `agent/sorcfloor`, in the run's history) put a second Frost Nova point at clvl 15; the run's table has Charged Bolt at row 15 and a single Frost Nova (V, rows at `348b791b2`), so that small change was overwritten by the sorcstd rewrite (U whether on purpose).
- `planner shadow` at clvl 16 (V): `plan=Charged Bolt/12 ... warnings=unsupported_points,mana_starved via=act1:too_hard`: the planner itself flags that part of the points (Static Field, Telekinesis, Frozen Armor) are not played by the profile and that the build is mana starved.

## 3. Mana and gold: the kit never holds (V unless marked)

- The `mana potions < 2 (caster)` text: 444 lines in the log, produced by `kitWhyAt` (`internal/task/route.go` lines about 245 to 266) via `RouteLine` as `route guard: blocked monastery (N mana potions < 2 (caster))` (385 lines) and `blocked tower` (252). The minimum is `routeMana` = 2 (const, `internal/task/route.go`, tagged U judgment in the source), counted over belt plus pack; a hero already on the road is asked half (`RouteLeaveWhy`, mana/2 = 1).
- The farm picker at clvl 15 and above (106 lines, S): Catacombs 35/36/37 is excluded in 81 of them. The `guards` field names the cause in the ones that carry it: `route=0 mana potions < 2 (caster); forgotten=0 ...` (14), `route=1 ...` (10), and `stalepack=27/28` (22). The picker still CHOSE a Catacombs target 38 times (37: 26, 36: 10, 35: 2) and Crypt (18) 23 times, Dark Wood and Black Marsh 19 times. `area not allowed now: Tamoe Highland (7): route guard (N mana potions < 2 (caster))` appears 17 times in `state` lines, while Tamoe paid 1679 xp per minute in its 5 minutes.
- Where the trips come from (V, `state` activities): `Going to town ([kit: mana potions N/N low on mana potions])` 152, plus four more mana variants (21, 20, 14, 7), against 23 pack-full, 23 emergency portal and 8 healing-only. The mana kit is the top cause of leaving a field, as in the older research doc.
- Why the kit empties (V): the hero has 65 max mana at clvl 16 (`maxMana` 35 at clvl 1, +2 per level, energy 0: vitality 5 per level in every table row). The shop sells only `Minor Mana Potion/60` and `Minor Healing Potion/30` (`shop: potion stock`, same text at the last visit; 0 stock lines carry a Light potion). 933 mana potions drunk (`combat potion kind=mana`) against 458 healing and 54 rejuvenation. `combat out of mana: backing off` 6391 times and `back-off cap, melee` 1688 times; `Attack` (melee) is the second killer after Charged Bolt (2664 kills vs 11155).
- Gold (V, `town budget` sums by clvl band; S): the hero is in net gold deficit from clvl 12 on. Bands clvl 12 to 15 and 16+: shop spend 41540 and 32470 gold, withdrawals 22737 and 11082, sales 29305 and 22684, banking 16636 and 7577. Stash gold fell from 10 to 11 thousand (clvl 7 to 9) to 1386 average at clvl 16 and 648 at the last line; the log shows `no withdrawal for the shop, stash gold reads 0` 22 times. Purchases over the run: 571 Minor Mana Potion at 60 (about 34 thousand), 251 Minor Healing Potion, 208 Scroll of Town Portal at 100 (about 21 thousand). The shop spend is the largest single outflow, so potions and portal scrolls are what the hero's income buys (U: how much of the gold shortfall is the 1225 arrivals, each needing a portal scroll or a walk).
- Not the cause: gold sitting unspent. The pack shows 300 to 500 gold at the clvl 16 visits and the shop buys what it can afford (`shop: potion plan`, `wantMP` lines). The older research doc's point (kit short because the guard asks a thing the build cannot pay for) still holds, and it is now visible as a gold economy, not as a missing shop step.
- `potion-not-drunk` invariant, 2 hits (V): both at `Walking to Catacombs Level 4` / `Level 3` with 22 hostiles and life 50 to 52 percent, `line=55%`, belt hp 2 to 3, 8 s without a drink (01:14:43 and 01:21:49 EST). 451 `potion: not drinking because no rule asks for a drink life=53% belt=hp=6 mp=0 rv=0` info lines exist. U: the rule threshold or the mana-first ordering (the hero was drinking 933 mana against 458 healing) is the cause; not read in code in this run (`internal/combat` potion rules, owner for a follow-up).

## 4. The Catacombs walk: starts, never arrives (V)

- `Walking to Catacombs Level N`: 127 state lines. The map never shows the hero past Jail 2: `Entered` counts (V): Outer Cloister 105, Barracks 47, Monastery Gate 7, Jail 1 2, Jail 2 1, Catacombs 0.
- Both deaths are on guarded transits (V `death autopsy`): clvl 12, Black Marsh, killed by a Carver while going to town on `[kit: mana potions 0/2 0 healing potions]`, 9 hostiles, mana 8 percent, belt empty, 1 portal scroll; clvl 15, Barracks, `Walking to Catacombs Level 4`, killed by a Black Rogue, 15 hostiles, mana 88 percent, belt 4 hp 1 mp, `route guard: blocked monastery (1 mana potions < 2)` in the verdict (the hero was on the road and the halved floor admitted it).
- Barracks visits at clvl 16: 25 minutes, 19 visits, 2468 life lost (99 per minute) for 265 xp per minute. Outer Cloister: 93 minutes, 4196 life lost.
- Link wait (V, 149 lines): `d2dworld: link wait over ... ended by` linked 103, hostile near 41, life low 4, timeout 1. The `hostile near` endings are on the first arrival in Outer Cloister or Barracks (`pending 3, linked [27]`): the hero cannot read the adjacent exits of an unlinked level while a pack stands on it, aborts the wait and falls back to the picker (U whether the abort is the best answer; code `internal/d2dworld/world.go`, link wait, not changed here).
- Routing facts (V from code, same as the older doc): `Navigator.Route` (`internal/nav/route.go`) is a plain door graph with no waypoints, `routeBan` rejects a target whose static hops cross a banned area (reason `route`, 600 s). The run's `area skipped` lines (122): reasons `route` and `nav-stuck`, plus 126 `gate` skips.
- The ordering (V from the floor rows): Outer Cloister and Jail 1 farm entry is 18 for casters (card sorcfloor, `progression-normal.json`), Catacombs entry 13 to 14. A clvl 16 Sorceress is allowed to WALK to Catacombs 4 through Cloister and Barracks, where the farm floor says she should not stand (the data disagree with themselves: transit enters at 13, farming at 18). Hero life 201 is the Barracks problem: Black Rogue archers plus Death Clan packs against 201 life and no merc (V, the clvl 15 death autopsy lists 15 hostiles near, nearest Black Rogue and Death Clan; monster levels are U).
- The Andariel gate (V from knobs and `andarielfloor.go`): `boss.andarielMinLevel` 0 means the class row (Paladin 16, recommended 17; the Sorceress row is in `internal/plandata/boss_levels.go`, not read here), `boss.andarielHold` 1 holds the unattended boss. The picker's Catacombs window is 14 to 18; the hero would farm Catacombs 2 to 3, not meet Andariel (Catacombs 4) at clvl 16. The gate is not what stops the hero (V: 0 Catacombs entries, 0 `boss: held for andariel` lines needed to explain it).

## 5. The scenario cannot pass at clvl 16 (V)

`loadout.sorceress-example-fresh` (`tools/provingground/scenarios/loadout.json`) asserts Ice Bolt, Ice Blast, Glacial Spike, Energy Shield and Teleport casts with `reach:30` and 1800 virtual minutes. The table buys Ice Bolt at 21, Ice Blast 22, Glacial Spike 23, Teleport 18 and NO Energy Shield (V, note: "no Energy Shield"), so the Energy Shield assertion contradicts the table and can never pass. For the others the pace in section 1 says clvl 21 to 23 is beyond the budget even if the hero did not die. The row status RED therefore does not mean the combat or the bot is wrong for the skills the hero owns; it is a plan-versus-budget mismatch (the same reading applies to the old build: section 10 of the proof doc, three seeds, best clvl 17).

## 6. Ranked root causes

| rank | cause | evidence | tag |
|---|---|---|---|
| 1 | Pace: at clvl 16 the hero can hold only worn-out fields (about 5 to 90 xp per minute); everything above 190 xp per minute costs 45 to 100 life per minute and the hero has 201 life, 65 mana and no merc | section 1 tables; `area summary` sums; Barracks 2468 life in 25 min | V |
| 2 | Mana economy: 65 mana, 0 energy, Minor Mana only (60 gold for about 30 mana, U size), 933 mana drunk; kit gate `< 2 (caster)` closes the road and Tamoe for most of the run; potion and portal buying drains stash from 11 thousand to under 700 | section 3 | V (counts), U (potion size) |
| 3 | The Catacombs walk crosses Cloister, Barracks and Jail with a thin kit and no pack-clearing power; link-wait aborts and flee-to-town loops restart it (127 walks, 0 arrivals, 2 deaths) | section 4 | V |
| 4 | Data disagree: transit floor for Catacombs 13 to 14 vs farm floor for Cloister and Jail 18 (casters) vs the Barracks caster floor knob 11 vs a clvl 16 hero with 201 life | section 4; `route.barracksMinLevelCaster` 11 (V, `tuning_route.go`) | V |
| 5 | The proof row asks for skills the table buys at 21 to 24 and for Energy Shield that the table does not buy, within 1800 virtual minutes | section 5 | V |
| 6 | Minor: `potion-not-drunk` (2), planner `unsupported_points` (Static Field, Telekinesis, Frozen Armor points never cast: 26 Static Field kills, 0 Telekinesis), `town-thrash` invariant (404 lines: entries 17 per 3600 s) | log | V (counts), U (cause) |

## 7. Smallest set of fixes

All sizes are the card sizes of `docs/backlog-howto.md` (S about an hour, M a few hours, L a day). Plan-data changes are the ones the user must approve (build-catalog leveling defaults per class); nothing here is applied.

| # | fix | owner file | size | risk | note |
|---|---|---|---|---|---|
| F1 | NEEDS USER APPROVAL (plan data): put energy points into the Sorceress table from clvl about 8, or a one-time Energy bump at clvl 12 to 16, so a Charged Bolt caster has 100+ mana; or buy Light Mana when the shop offers it | `internal/plandata/build-sorceress_normal30.json` (rows `energy`), test `sorcnormal30_test.go` | S | medium: less life, more pots saved; U that energy beats vitality for this hero (community guides are D2R tables, the table note says classic is U) | the single change with the best expected effect on cause 2 |
| F2 | NEEDS USER APPROVAL (plan data): move Teleport earlier than 18 or add a second Frost Nova row (sorcfloor had it, sorcstd overwrote it); Teleport itself would make the Barracks transit cheap | same file | S | low | decision for the user; Teleport at clvl 18 is community-standard, so it is a deviation from Option A |
| F3 | The route guard's mana minimum for a Sorceress with a 65 mana pool: ask a fraction of mana (e.g. potions that restore at least one full bar) instead of a flat 2 Minor potions, or never block Tamoe Highland (a field near Black Marsh, 1679 xp per minute) on the mana kit | `internal/task/route.go` (`routeMana`, `kitWhyAt`) and `internal/bot/goal.go` (`guardedAreasNoFarm`) | S | medium: a thinner kit on the road, deaths rise (2 so far); `route.*` knob form keeps it tunable | exclusive: none; test with two classes (build flexibility rule) |
| F4 | Make the transit rule agree with the farm rule: do not walk to Catacombs 2 to 4 through Outer Cloister, Barracks and Jail 1 below the casters' Cloister and Jail entry floor (18) unless a Jail 1 or Cloister waypoint is already owned; alternative: use the owned Outer Cloister waypoint only to go to the Cloister waypoint trip and stay there | `internal/bot/goal.go` target and `routeGuard` code, `progression-normal.json` data for the floor | M | medium: removes the Catacombs 2 to 3 xp for clvl 13 to 17 casters; the pace question then becomes F6 | resolves the data contradiction in cause 4 |
| F5 | Gold economy: stop paying 100 gold per Scroll of Town Portal by hand 208 times; check whether a Tome of Town Portal (holds scrolls cheaper per use, U) is in use (the log shows `tp` 5 at the last line) and reserve gold for mana before TP scrolls | `internal/bot` town chores (`kitPlanOf`, `taskActs.Chores`) | M | low | U how much of the 21 thousand is avoidable; check `inv-tp-dump` first |
| F6 | Scenario row: split `loadout.sorceress-example-fresh` into a pace row (assert clvl 18 within a budget sized to the plan, or `reach:20`) and per-skill rows that start from a fixture at the unlock level; drop the Energy Shield assertion until the table buys it | `tools/provingground/scenarios/loadout.json` | S | low | owns: the scenario owner (not this card); makes the verdict mean something |
| F7 | `potion-not-drunk` follow-up: read the combat potion rule when 22 hostiles stand at life 50 to 52 percent and the hero is out of mana | `internal/combat` potion rule | S | low | U cause; a drill, not a guess |
| F8 | A merc: the hero never has one (no merc in either death autopsy: `merc none`); Normal Act 1 merc from Kashya would put about 200 to 400 hit points between the hero and the Barracks archers | merc policy (`merc.enabled=1` is on, V start line; why no merc is hired is U, `mercReserve` 0 in the town budget lines read) | M | low | the single largest survivability item; check why `mercReserve` is 0 in the town budget lines read (the first 3; not counted over the run) and whether gold or the policy blocks it |

Recommended order (smallest set that changes the outcome): F8 and F3 first (a merc and a mana guard that fits a 65 mana hero), then F1 (needs the user), then F6 so the next run is judged against a row it can pass. F4 and F2 only if F1 to F3 do not move the pace.

## 8. What is not known

- Whether the hero is gold-limited because the shop only offers 60 gold Minor Mana Potions, or because the income per minute at clvl 16 (cleared fields) is low: both show in `town budget`; a drill with a large gold fixture would separate them (U).
- Exact potion sizes and prices (Minor Mana restore, 60 gold buy price vs the shop line `Minor Mana Potion/60`): U, not read from tables.
- Why no merc was ever hired (`merc none`, `mercReserve` 0): not traced in code in this run.
- The old-build seed 12 and seed 13 logs (`sorcproof4`) were not read; the claim that the old and new runs stall for the same reasons rests on the proof doc counts (S): 27 vs 41 `hostile near`, Barracks 39 vs 47 arrivals, Catacombs 0 vs 0 for seed 12, only old seed 13 entered Catacombs and reached clvl 17.
- Whether Teleport changes this at all: it needs clvl 18 first (U).
- One seed per build; do not generalise.
