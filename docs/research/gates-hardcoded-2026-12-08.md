# Hardcoded gates in Go that the gate registers do not list (2026-12-08)

> status: current (agent hardgates, branch agent/hardgates, TASK-22400). Docs only: no Go, no data, no knob changed, no run launched. Author: Claude (agent hardgates).
> Source tree: origin/main at 9f2b9db90. Registers: [A](gates-A-roads-campaign-2026-12-08.md), [B](gates-B-bosses-plan-2026-12-08.md), [C](gates-C-combat-safety-2026-12-08.md), [D](gates-D-town-economy-build-2026-12-08.md), [synthesis](gates-synthesis-2026-12-08.md). Prior art: [SoloLeveling](priorart-sololeveling-gates-2026-12-08.md) (SL), [Kolbot-SoloPlay](priorart-soloplay-gates-2026-12-08.md) (SP).
> Tags: V = I read the file and line in this worktree (and the reader of any knob named); S = taken from a register or prior-art doc without reading its source; U = my inference. Prior-art cells are S.

## 0. Summary

Method: grep of const blocks and numeric comparisons (level, life, mana, gold, potions, kit, resist, deaths, fails) over `internal/task`, `internal/goals`, `internal/bot`, `internal/leveler`, `internal/admit`, `internal/boss`, `internal/combat`, `cmd/d2bot` (non-test files), then a read of each hit's caller. `internal/resource` is outside the brief but `bot/geargate.go` and `bot/death.go` read it, so its one early-game constant is included (H06). Retry, timeout, render and log constants are ignored. The sweep is a grep plus reading, not a proof of completeness: a gate written as a data-derived expression or inside a helper with no numeric literal beside a level word can be missed (U).

Register check: a row is COVERED when a register row names the same file and value, PARTIAL when it names the concept or one use but not this constant, MISSING when the identifier and its value appear in none of the four registers, the synthesis or the conflicts list (V: grep of the six files for the identifier).

| count | what |
|---|---|
| 33 rows | hardcoded gates below (section 1) |
| 23 MISSING | no register row (H03-H06, H08-H11, H14, H15, H18-H30) |
| 4 PARTIAL | concept or one use listed, this constant or set not (H02, H07, H12, H13) |
| 6 COVERED | listed (H01, H16, H17, H31-H33; H01's verdict is wrong, see below) |

Counted by script from the id and register columns (V). Every MISSING row is a bare constant or literal with no knob reader (V per row, "override" column); where a knob exists nearby (H09, H23) the row says what it does and does not reach.

The one correction to the registers: `NoKitMinLevel` IS listed (B47, and in B39/A19 prose) but B47 says "never fired" and the synthesis row B47 says REMOVE "U, never fired". That is false (it floors the Den at clvl 5 for every kit-less hero, and a fresh hero is kit-less: U for the exact start kit per class). Its companion `kitMinPotions` 3 appears only inside B47's sentence. The registers' "UNKNOWN / REMOVE" for it hides a Den-blocking wall.

### The 10 most consequential for clvl 1 to Andariel

1. H01 `NoKitMinLevel` 5 (campaign.go:112): the Den quest waits for clvl 5 when the hero has no portal and under 3 healing potions. COVERED but mis-verdicted. SL runs the Den at clvl 1 (S: SL A6).
2. H03 `denPotionEntry` 2 / `denPotionStay` 1 (goal.go:308): the farm planner drops the Den from every pick below 2 belt potions in Normal. MISSING. A second, independent Den wall behind H01.
3. H04 the `healing >= 2` literal and `denYieldGap` 1 (goal.go:1224-1228): the only waiver of the Den floor needs 2 potions too. MISSING.
4. H05 `fullKitPotions` 4 (goal.go:329): the planner's "full kit" (4 potions plus a portal) gates every plan row that carries a `kit_clvl`; a hero without it is confined to the rows without one (Cold Plains and later). MISSING.
5. H06 `GearGateLevel` 5 (resource/gear.go:10): from clvl 5 no potions and no gold adds gear-gate risk points (high risk bans areas), below 5 it does not. MISSING.
6. H08 `minPotionPrice` 30 (goal.go:587,620): no potion trip below 30 gold. MISSING. Interacts with the SL rule "no potion buy under 450 gold".
7. H11 `worthFloor` 4 / `earlyGap` 2 (goal.go:1119, plan.go:658): how far below the hero an area may be and how far above its entry level it is refused. MISSING; decides which field a clvl 1 to 10 hero farms.
8. H07 `kitSafeTier` {Blood Moor, Cold Plains}, `dungeonMouths`, `safeTier` (kitgate.go:17-21, broke.go:36): the area sets that a recovering or poor hero is confined to. PARTIAL (A44 states the idea, not the sets).
9. H12 `minPotions` 4 (steps.go:161): the potion count of the Andariel gate (covered by B10), of every Act 2 to 5 step gate and of the chores aim without a kit plan. PARTIAL.
10. H18 boss `Hazards` thresholds in the Go script definitions, e.g. `NoPotionLowLife(30)` for Blood Raven, Countess and the Smith, `(35)` for Andariel, `CrowdedAndHurt(6,15,50)` for the Smith (boss/act1.go:101-173). MISSING; they end a boss run (escape) with no knob.

Next-ranked after the ten (all MISSING): H09 (poverty sell minimums 4/6), H10 (left-behind pack line 80), H13 (Act 2 to 5 step-gate level literals, a second home of the entry floors), H14 (merc hire gold 1000/1500/20000), H21 (re-entry pause 4 in 15 min).

## 1. One row per gate

Columns: id; where (file:line, V); value; what it blocks; override (V = I read the reader); register; prior art; treatment. Treatment words: EXPOSE = make it a knob whose default is today's value (no behaviour change, then a paired run may test other values); KEEP = leave (game rule, plumbing or a measured failure behind it); REMOVE-CAND = candidate to remove once a paired run (our lab, their rule) shows no loss. Nothing here is a change by this card.

### 1.1 Act 1 start: Den, kit, area choice

| id | where | value | blocks | override | register | prior art | treatment |
|---|---|---|---|---|---|---|---|
| H01 | task/campaign.go:112 (set), :61 (`noKitFloor`) | `NoKitMinLevel` 5 | Den quest floor becomes max(knob 3/5, 5) while `!HasTP && Potions < 3`; the quest waits ("den: waiting for clvl N") and the planner levels instead | none: a literal on the entry; `campaign.denMinLevel*` raise or lower only the other term of the max (V: baseFloor takes `max(w.DenMinLevel, e.MinLevel, e.noKitFloor(w))`); `nightmare.go:42` zeroes it for NM/Hell | COVERED B47, B39, A19 (verdict B47 REMOVE "never fired" is wrong) | SL A6: Den first at clvl 1. SP: Den skipped until clvl 8 and 1000 gold (S: synthesis A19), so the two sources split | EXPOSE `campaign.noKitMinLevel` (default 5), then paired run clvl 1 Den vs 5 (the register's own "false if" in B39); REMOVE-CAND under the SL directive |
| H02 | task/campaign.go:34 | `kitMinPotions` 3 | the "kit" test of H01 (portal OR 3 potions) | none | PARTIAL: only in B47 prose | none | EXPOSE with H01 |
| H03 | bot/goal.go:308-322; used at goal.go:1206, goldfarm.go:115, broke.go:178 | `denPotionEntry` 2, `denPotionStay` 1 | in Normal the Den is excluded from the farm pick, the gold-farm rung and the recovery pick while belt healing < 2 (< 1 once inside); unknown belt = allowed | none (V: consts, no knob) | MISSING | SL: no potion test before the Den (S: SL A6, B1) | EXPOSE; REMOVE-CAND (the 2-potion entry was a measured Den flip, docs/denshuttle.md cited in the comment) so keep the Stay gap, test only Entry |
| H04 | bot/goal.go:1224-1228, :326 | literal `healing >= 2`, `denYieldGap` 1 | the Den floor may be waived only one level below it and only with 2 potions | none | MISSING | as H03 | EXPOSE both; they move with H01/H03 |
| H05 | bot/goal.go:329-339 (`fullKit`); PickOptions.FullKit at goal.go:1210, resource.go:255, goldfarm.go:119, recoveryxp.go:120 | `fullKitPotions` 4 (+ a town portal) | plan rows with a `KitLvl` are skipped unless the belt holds 4 healing and a portal; unknown belt = full | none (the data rows' `kit_clvl` is a different knob: registers A32/A34/B33) | MISSING (data side covered) | SL D4 / SP: trip on an empty column, no count (S) | EXPOSE; compare with the `town.beltTrigger` treatment already in the registers (A21, C53) |
| H06 | resource/gear.go:10, used :132, bot/death.go:231 | `GearGateLevel` 5 | from clvl 5, 0 potions adds 2 risk points and 0 potions with 0 gold adds `HighAt`; high risk gates areas to the safe farm | none (V: const; `resource.gearGateMode` selects the model, not the level) | MISSING (A45, B40 cover `gearRebuyGold` only) | none (SL B1: no readiness test) | EXPOSE |
| H07 | bot/kitgate.go:17,21; bot/broke.go:36 | `kitSafeTier` {2,3}; `dungeonMouths` {Den, Caves 1/2, Burial, Crypt, Mausoleum}; `safeTier` {2,3,4,Den,9,13} | a recovering or poor Normal hero farms only these areas; kit-less hero keeps out of the dungeon mouths | none (the on/off and level are knobs `resource.recoveryKitGate`, `kitGateLevel` 8: C53) | PARTIAL C53, A44 | SL/SP: no area confinement | EXPOSE as data (admission-style area list) default unchanged |
| H08 | bot/leveling.go:24 const `minPotionPrice` 30; used goal.go:587,620,624 | 30 gold | no potion purchase or potion-driven trip below 30 gold (a Minor Healing Potion costs 30, V per the comment) | none | MISSING | SL C18: no potion buy under 450 gold; SP C19: potion check needs gold above 1000 (both S) | KEEP (it is the shop price: arithmetic, not a policy) |
| H09 | bot/goal.go:857-869 | `povertyWalkMinItems` 4, `povertyPortalMinItems` 6 | a poor hero with junk in the pack goes to sell only with at least 4 items (6 when it owns a portal scroll) | knob `resource.povertySellMin` only RAISES it (V: `povertySellOK` = `povertySellWorth(...) && sell >= min`) | MISSING | SL/SP: trip on empty belt, not on junk | EXPOSE (separate knobs), REMOVE-CAND |
| H10 | bot/goal.go:348, used :605 | `leftBehindPackPct` 80 | a trip for valuables left on the ground waits for a pack 80% full (or `makeRoomDue`) | `makeRoomDue` is a knob path (`town.makeRoomMin`); the 80 stays | MISSING | none | EXPOSE |
| H11 | bot/goal.go:1119 (`worthFloor`, used :1210); bot/plan.go:658 (`earlyGap`) | 4; 2 | a farm area whose leave level is more than 4 below the hero is not "worth"; a step more than 2 levels below its entry level is refused when a cleared step still covers | none | MISSING | SL B16: no level floor on areas; SP: upper XP windows (S) | EXPOSE both; the plan data (`progression-*.json`, B33) holds the windows, these two are the slack |
| H12 | task/steps.go:161 (`minPotions`), :147 (`healingMin`); task/gate.go:207; act2.go:381; act3.go:182,242,257; act4.go:99,126; act5.go:136,164,193 | 4 | the potion count of the Andariel gate, every Act 2 to 5 step gate and the chores aim when no kit plan is on | `KitPlan` (knob `town.plan` >= 2 or the quest board) replaces it for the chores aim and the road guards, NOT for `gatePotions` (V: act1.go:111 compares `w.Potions < minPots` with the literal) | PARTIAL B10 (Andariel only), A21 | SL B1: none | EXPOSE; make `gatePotions` read the plan like `kitWhyAt` does |
| H13 | task/act2.go:378 (Duriel 24); act3.go:182,231,242,257 (24, 24, 28, 28); act4.go:99,126,147 (30; Diablo 5 potions); act5.go:62-67,136-254 (25, 25, 25, 30, 36, 38; potion counts 6 and 5 at 240, 254) | clvl literals | Act 2 to 5 travel steps refuse below the level ("danger", the planner levels); `TryActive()` bypasses them | none; second home of the campaign entry floors `add(Q..., N)` (act2_campaign.go:21-32 etc., B27) and of the board `legacyFloor` (A39) | PARTIAL B27 (entry floors; the step-gate copies and `gatePotions` counts not listed) | SL A5/B16: no level test between acts | EXPOSE one table; the synthesis already lists the entry floors as REMOVE (B27), so these must follow |
| H14 | task/act2.go:439 (1000), act3.go:325 (1500), act5.go:275 (20000) | gold | the merc hire step faults "not enough gold" until the purse holds it (comment: 360 at merc level 9, U) | none | MISSING (A36 holds only `hireFromClvl` 12) | SP D7: no hire under ((clvl-1)^2/2)*7.5 gold (S); SL D10: act 2 reachable only | EXPOSE; REMOVE-CAND for 20000 (the Act 5 price is not 20000 at any clvl: U) |
| H15 | task/executor.go:134, used :575 | `kitRetryGold` 60 | a supply-blocked quest retries only after the hero earned 60 gold or gained a level | none | MISSING | none | KEEP (retry plumbing) |
| H16 | task/gate.go:87,91 | `antidoteGold` 150, `manaPotGold` 100 | the antidote and mana kit checks and the chores trigger apply only above these gold amounts | none | COVERED B10 | SL B2: 8 antidotes at the door (S) | KEEP |
| H17 | boss/act1.go:102,129,151,174 and act2-5 `MinLevel` | 6, 14, 8, 11 (NM 40.., Hell 60..) | `ErrTooWeak` in the script runner | Andariel only: knob `boss.andarielMinLevel` replaces the Normal term (V: run.go:1089) | COVERED B03 (corrected by gatefix), B14, B25 | SL B1: none | KEEP / see B-rows |
| H18 | boss/act1.go:101,128,150,173; act2.go:69,88,112; act3.go:64,121; act4.go:64,86,116; act5.go:94,131,153,283; farm_scripts.go:43,64 | `NoPotionLowLife(30\|35)`, `CrowdedAndHurt(6,15,50)`, `RaisedAdds(...)`, `PoisonCloud(6,10)`, `ColdAura(7,12,55)` | the boss run escapes or retreats on these life and crowd thresholds | none (Go literals in the Script; B12/B24 cover only `scriptlines.json` `minPotions`/`chickenPct`/`drinkPct`/`escapePct`, V: run.go:446,835) | MISSING (B13 covers one OuterClear value) | SL C1/C16: chicken at 10, no mid-fight life abort (S) | EXPOSE as `scriptlines.json` keys; then compare with the C-row ladder |

### 1.2 Planner loops, pauses and breakers (progress-delaying, not level gates)

| id | where | value | blocks | override | register | prior art | treatment |
|---|---|---|---|---|---|---|---|
| H19 | bot/task.go:1455 | `planBlockMax` 4, `planBlockWait` 2 min | a planning refusal waits in town 2 min, 4 in a row pause the bot for attention | none | MISSING | SL A3: 5 retries then next script | KEEP (plumbing), EXPOSE if a stall shows it |
| H20 | bot/goal.go:1072-1078 | `holdMin` 3 min, `holdMinFlappy` 10 min, `holdFlips` 3, `holdWindow` 10 min | a chosen farm area is held at least 3 min at the same level (10 after 3 flips) | none | MISSING | none | KEEP (live fix for a Blood Moor/Cold Plains flip) |
| H21 | bot/goal.go:1979-1982 | `healFailLimit` 3, `reentryLimit` 4 in `reentryWindow` 15 min, `lowLifeRetry` 2 min | 4 game re-entries in 15 min pause the goal ("Look at the character"); 3 failed heals escalate | none | MISSING (B42 covers `MaxDeaths` only) | SL C1: chicken leaves the game, no counter (S) | EXPOSE `bot.reentryLimit`; a pause is a stop-the-run gate |
| H22 | bot/goal.go:2112 | `gateRestocks` 2 | at most 2 extra shop rounds per town visit when the field gate asks for a restock, then the hero goes anyway | none | MISSING | none | KEEP |
| H23 | bot/farmreset.go:22-30 | `farmMinVisit` 4 min, `farmDeathHold` 180 s, `farmCapN` 3 per 30 min | the fresh-game farm loop cannot reset before 4 min in a zone, holds 3 min after a death, switches itself off after 3 resets in 30 min | knob `leveler.farmSchedule` turns the loop on (V: runner.go:417), these stay | MISSING | SL B22: game time 400 to 7200 s (S) | KEEP |
| H24 | bot/death.go:227, bot/goldsweep.go:62 | `m - clvl >= 3` | a death in an area 3+ levels above the hero is "unfavorable" (feeds the area ban); a gold sweep is refused there | none (the corpse knobs `corpseReachLvl` 2 etc. are different: C64) | MISSING | none | EXPOSE (same number twice) |
| H25 | bot/savepoint.go:20,83 | `savePointMinLife` 50 | a planned save-and-exit waits for 50% life | none | MISSING | none | KEEP |
| H26 | bot/drought.go:32 | literal 60% life | the kill/XP drought watchdog (knob `bot.droughtMin`) does nothing while life is under 60% | none | MISSING | none | KEEP |
| H27 | bot/broke.go:41, used :112, goal.go:1137 | `recoveryPackDanger` 1 | a recovering hero engages trash only (pack danger above 1 is refused) | none | MISSING | none | KEEP (live fix: poverty 0 refused every pack of Cave 1, G1 attempt 9) |
| H28 | bot/routeguard.go:144,350-351 | `minorManaRestore` 30, `guardCrowdN` 3, `guardCrowdRadius` 6 | the mana-kit arithmetic (potions needed for a bar) and the guarded-area exit (walk instead of portal with 3 hostiles within 6) | none | MISSING | none | KEEP |
| H29 | combat/minions.go:428; combat/packdrink.go:201; combat/resource.go:124 | 40% life; 2 pack potions; `weakPackMax` 8 | a pet is not summoned in a fight under 40% life; a pack-potion refill needs 2 pack potions; a staff-swing job is refused for a pack over 8 | none | MISSING | none | KEEP (combat micro-rules) |
| H30 | cmd/d2bot/mercwire.go:939, :1153 | `probeMinGold` 100, `claimFailLimit` 3 | no revive-price probe below 100 gold; the free-Rogue claim retries at most 3 times | none | MISSING | SP D6/D7 (S) | KEEP |

### 1.3 Covered by a register row (listed so the sweep is complete)

| id | where | value | register | note |
|---|---|---|---|---|
| H31 | leveler/resistgate.go:13-15 | NM 20, Hell 25, poison 0 | B31 | COVERED |
| H32 | combat/entrygate.go:17, combat/target.go:72,141-142 | Hell dungeon 75; avoid Hell below 75; champion group 3 below clvl 8 | B52, C41, C43 | COVERED |
| H33 | task/executor.go:139 (`strikeWindow` 90 min), goals/manager.go:451 (`gateFarmLevels` 3) | 90 min; 3 levels | A42, B43 | COVERED |

Not rows (ignored on purpose): `FightMinSec`, `noProgressMax`, `engageDist`, `castRingMax`, the bounce/border-loop/stall breakers (`borderLoopCrossings` 5, `bounceTrips` 3, `refusalStallMin` 3: loop plumbing that delays a route 3 min but only after a measured thrash), unit-class and area id constants in `boss/*`, and everything under `*_test.go`. `noteAndariel` (bot/task.go:291, clvl 8) only writes a log line.

## 2. Why this matters for the Den check

- The Den wall is three walls, not one: the entry floor with the kit rider (H01/H02), the farm planner's potion entry (H03/H04) and, for a hero whose kit is incomplete, the planner's full-kit rows (H05). The register's "Den: three numbers for one quest" (synthesis line 311) lists the knob, the board `legacyFloor` and `NoKitMinLevel`; H03/H04 are a fourth and fifth number.
- A paired run that sets `campaign.denMinLevelCaster` and `denMinLevelMelee` to 1 and nothing else would still see the Den refused for a kit-less hero (H01 takes the max) and for a hero with under 2 potions in the farm path (H03). Expose H01-H04 before the run or the run measures the wrong thing.
- The synthesis' ADOPT-PRIOR-ART rows for Den (A19/B39) and for kit and trip triggers (A21, A16, C53, C55, T3, T8) presume H05, H08 and H09 are what the registers say; they are hard literals that no knob moves.

## 4. Open questions

- Starting kit per class (does any class start with a portal scroll or 3 potions?) decides how often H01 fires; U, needs a fresh-character read, not read here.
- `internal/resource` has more constants (`RecoveryForceDeaths` 3, `hellRejuvLevel` 45, `championEarlyLevel` 15, `DefaultEarlyGearMax` 15, `ManaHeavyDrinkPct` 35) outside this sweep's package list: a follow-up card.
- H12/H13: whether `gatePotions` should read the kit plan is a design call for the owner, not this card.
