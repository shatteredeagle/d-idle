# Why the default Sorceress stalls at clvl 15 to 16 (third diagnosis, with the rerun3 and energy logs)

Author: Claude (internal research run, card sorcstall3). Date: 2026-12-02. Docs only: no Go change, no data change, no live game; logs read-only.

Tags: V = read in a log, doc or file (named); S = counted or derived from V lines; I = inferred by me from V tables; U = unverified. Classic 1.14d (offline lab d2d), not D2R. All numbers are ONE seed (12) per arm; do not generalise.

Follows `docs/research/sorceress-stall-clvl16-2026-12-01.md` (older bot, old log) and `docs/research/sorc-clvl16-plateau.md`. What is new here: the two runs on the current bot (`41a2118be`, merc claim in, `route.manaKitFit=1`) were read minute by minute: baseline `<lab dir>/sorcnew2/fresh` (1677 minute lines, [probe](../probes/sorceress-rerun3-2026-12-01.md)) and energy trial `<lab dir>/sorcenergy/out` (1613 lines, [probe](../probes/sorceress-energy-trial-2026-12-01.md)). Method: small Python passes over the `minute`, `zone entry`, `area summary`, `town trip`, `town budget` and `merc:` lines (scripts not committed; every figure below is reproducible from those line types). Seed 12 start 06:17 EST, bot clean, `writes after start` 0 in both (V, probes).

## Short answer

Not damage, not the skill order as such. The stall is an xp-per-kill collapse caused by WHERE the hero is allowed to stand, and the hero cannot stand in the good places because of mana, gold and life (in that order). Three facts carry it:

1. Kill rate stays flat while xp per kill falls by two thirds. Kills per minute are 11.0 (clvl up to 12), 9.0 (13-14), 8.3 (15), 8.5 (16); xp per kill goes 30, 34, 12, 11 (V/S, section 1). A weaker attack would lower kills per minute; it did not.
2. The areas that pay (Outer Cloister, Barracks, Jail) are 14 percent of the minutes at clvl 15-16 and give 52 percent of the xp (S, section 2). Everything else is fields with 1 to 17 xp per kill.
3. The hero cannot stay up there, and the reasons are economic: stash gold goes from 11102 (clvl 8) to 0 by clvl 15; a free Rogue merc that more than doubles the field xp rate is dead 80 percent of the time because a revive costs 1080 gold; mana is the top reason for town trips (138 of about 240). Giving the hero 109 mana (energy trial) doubled the time spent in Outer Cloister and reached clvl 16 285 minutes earlier (S, sections 3 to 5).

Best single data change: put the energy points into the default table (candidate 1). Measured, one seed: clvl 16 at minute 700 instead of 985, clvl 17 at 1221 instead of 1595. It does not make Teleport at clvl 18 reachable inside 1800 virtual minutes (pace after clvl 17 falls back to about 119 xp per minute), so the row `loadout.sorceress-example-fresh` stays RED on Teleport and Ice Bolt by plan-versus-budget (already known, see F6 of the 12-01 doc).

## 1. Where the minutes go (baseline, S from `minute` lines)

| clvl band | minutes | xp per min | kills per min | xp per kill | potions per min |
|---|---|---|---|---|---|
| up to 12 | 329 | 337 | 11.0 | 31 | 0.97 |
| 13-14 | 214 | 304 | 9.0 | 34 | 0.83 |
| 15 | 441 | 100 | 8.3 | 12 | 0.77 |
| 16 | 610 | 90 | 8.5 | 11 | 0.59 |
| 17 | 83 | 273 | 9.2 | 30 | 1.02 |

Time by `state` is not the problem: "town chores" is 10 percent of the minutes at clvl 15-16 (109 of 1051), everything else is `other` (field or walk). Deaths: 1 in the whole run (clvl 12, minute 271, Black Marsh, town trip with 0 mana potions), none at clvl 15-16 (V probe, `death` line). So at 15-16 the minutes are not lost to death, rest or town; they are spent fighting low-value monsters.

Per area at clvl 15-16, minutes / xp per minute / kills per minute / xp per kill / life lost per minute (S):

| area | min | xp/min | kills/min | xp/kill | life/min |
|---|---|---|---|---|---|
| 3 Cold Plains | 202 | 36 | 9.3 | 3.9 | 8 |
| 1 Rogue Encampment (town) | 109 | 82 | 4.8 | 16.9 | 28 |
| 27 Outer Cloister | 102 | 195 | 3.7 | 53 | 31 |
| 2 Blood Moor | 99 | 9 | 8.6 | 1.1 | 6 |
| 4 Stony Field | 99 | 59 | 6.7 | 8.8 | 13 |
| 17 Burial Grounds | 94 | 33 | 9.4 | 3.6 | 8 |
| 9 Cave 1 | 86 | 46 | 10.3 | 4.5 | 10 |
| 5 Dark Wood | 85 | 70 | 11.4 | 6.2 | 20 |
| 6 Black Marsh | 76 | 126 | 12.5 | 10.1 | 20 |
| 28 Barracks | 19 | 472 | 4.8 | 97 | 78 |
| 30 Jail 2 | 13 | 823 | 7.8 | 105 | 50 |
| 29 Jail 1 | 12 | 1009 | 8.9 | 113 | 62 |

(Area 1 is the town: its 109 minutes equal the 109 `town chores` minutes. The xp and life in those minutes are fights at the portal on arrival or departure, U; read the row as an artefact, not as an area to farm.) Reading: a kill in Blood Moor or Cold Plains is worth 1 to 4 xp to a clvl 16 hero (monsters of level 1 to 8, U that the level-difference penalty explains the whole drop; the fall itself is V), a kill in Jail is worth 105 to 113. Jail 1 pays 8 times the xp per minute of the best field for 3 times the life per minute, i.e. 0.06 life per xp against 0.16 in Black Marsh and 0.22 in Cold Plains. The hero at clvl 16 needs only 6138 xp for clvl 17 (U, thresholds from memory in the 12-01 doc); at the Jail 1 rate that is about 6 minutes.

## 2. Why it is not in the good areas (S, V)

- Residency: areas 27 to 30 hold 146 of 1051 minutes at clvl 15-16 (14 percent) and about 51.7 thousand of about 99 thousand xp (52 percent) (S: 102x195 + 19x472 + 13x823 + 12x1009).
- Barracks visits are one-minute bursts costing 140 to 260 life (`area summary`, 30 lines read) against a 201 life bar, with xp from 0 to 3861 in the same minute: the hero arrives into a pack, either kills it (2252, 3044, 3861 xp visits) or flees; there is no steady state (V).
- The planner keeps naming Catacombs 4 (Andariel) from clvl 14 (`planner` lines at 14, 15, 16, 17, V) but there is no arrival; the walk crosses Cloister and Barracks. The table-data floors disagree with that walk: Outer Cloister and Jail 1 `enter_clvl` 18 for casters, Catacombs 2/3/4 `enter_clvl` 13/14/14 (V `internal/plandata/progression-normal.json`). So the picker cannot choose Jail 1 as a destination at clvl 15 to 17 (it logs `level plan: clvl 15 -> area 6 Black Marsh (past every window ...)`, `clvl 16 -> area 13 Cave 2 (past every window ...)`, V), but may walk through it on the way to a Catacombs target. The Jail 1 waypoint was never activated in either run (activated: 3, 4, 5, 6 or 27, 32 in the baseline; 3, 4, 6, 27 in the energy run; V `wp: activated` lines), so the hero walks Barracks each time instead of taking the waypoint to Jail 1 and Inner Cloister.
- Why leave a guarded area: town trips at clvl 15 and up (S, `town trip` reasons): mana 130 plus 8 emergency, healing 45 plus 5, pack full 34 plus 9 inventory, merc 1. Mana is 58 percent of all trips.

## 3. Gold and merc (V, S)

- Stash gold (V `minute` lines, every 100th): 11102 at clvl 8, 7928 at 11, 5877 at 13, 1837 at 14, 0 from clvl 15 (minute 600) to the end; hand gold 13 to 54 for the last 700 minutes. Income from selling falls from 94 gold per minute (clvl up to 10) to 31-35 (clvl 11 and up); shop spend stays 36 to 64 per minute (S, `town budget`). Total run: sold 67316, shop 72310, banked 28794, withdrawn 24507 (S, 1677 minutes).
- The free Rogue merc is claimed at clvl 14 (07:12, probe) and is dead most of the time: of 898 `zone entry` lines at clvl 14 and up, the merc field reads `none` 693 times (dead, or not yet claimed at the start of clvl 14; the line does not separate them) and `alive` 205 (23 percent, V). 9 revives at 1080 gold each (9720 gold; first two 2.5 wall minutes apart, 07:14 and 07:16) and 191 `merc: revive skipped (gold)` lines (V, S). The revive price is `price=1080 level=12`; at 42 gold in hand the hero cannot pay.
- The merc is worth a lot while alive (S, confounded by area choice and by the fact that the merc dies in the harder areas): at clvl 14 and up, field minutes with the merc alive 160 xp per minute against 61 without (134 vs 878 minutes); in the hard areas 258 xp per minute at 29 life per minute against 410 at 45. The xp comparison favours the dead-merc case in the hard areas only because the hero goes there more often in that state. I treat "alive merc about 2.6 times the field xp rate" as a strong hint, not a measurement.
- Mana potions: one Minor Mana Potion at 60 gold; 340 `mana potions < 2` route-guard blocks (probe). The mana belt column is empty (`mana`=0 in the minute line) in 52 percent of the clvl 15-16 minutes (S) and mean mana is 42 percent of max.

## 4. Energy trial, read minute by minute (same bot, same knob, same seed)

| measure at clvl 15-16 | baseline | energy (24 Energy points) |
|---|---|---|
| minutes at clvl 15-16 | 1051 | 750 |
| first minute at clvl 16 / 17 | 985 / 1595 | 700 / 1221 |
| max life / max mana at clvl 15-16 | 201 / 65 | 157 / 109 |
| minutes with mana belt column empty | 52% | 33% |
| minutes in Outer Cloister (27) | 102 (195 xp/min) | 210 (202 xp/min) |
| mean stash gold (clvl 13-14 / 15-16) | 4774 / 60 | 6420 / 1386 |
| deaths in run | 1 | 2 |
| mana town trips at clvl 15 and up | 138 | 158 |

(S from `minute`, `town trip`, probes.) The energy run did not trip to town less for mana; it still levelled about 25 percent faster because the hero stood longer where xp per kill is 40 to 65 (area 27) and held more gold. After clvl 17 it fell to 119 xp per minute and 393 minutes (S), so the extra mana buys a faster climb to the next wall, not a different shape. Cost: 44 life (201 to 157), 2 deaths instead of 1 (noise on one seed).

## 5. Damage, mana, route, merc: which one binds (S unless marked)

| lever | evidence | verdict |
|---|---|---|
| Damage | kills per minute flat 8.3 to 11 in fields; xp per kill drops, not the rate. In the hard areas kills per minute are 3.7 to 4.8 (tougher kills, or mobility; U which) | not binding in fields; may bind in Cloister and Barracks (U) |
| Charged Bolt on paper | 12 points at clvl 16; per bolt 7.5-9.5, 14 bolts, mana 8.5 per cast (I from `docs/research/sorc-skill-matrix.md` 3.2, bolt wander not traced) so up to about 119 per cast if all hit; Ice Blast level 5 with one Ice Bolt point is about 40 per cast for 8 mana (I, matrix section 3 table) | the table's skill is not obviously the weaker one per mana; no better attack skill exists at clvl 12 to 17 in the same 65 mana |
| Mana | pool 65, 8.5 per Charged Bolt: 7 casts per bar; 52 percent of minutes with an empty belt column; mana is 58 percent of town trips; energy pool 109 gives 25 percent faster | binding (V by the like-for-like pair) |
| Route | 14 percent of time in the areas that give 52 percent of xp; Jail 1 waypoint never used; floors disagree (18 vs 13/14) | binding, mostly through mana, gold and life |
| Merc | alive 23 percent of zone entries, 191 skipped revives, 9720 gold spent on 9 revives | binding through gold |
| Life | 201 at clvl 16 against 140 to 260 lost per Barracks minute | caps how long the hero can stay up |

## 6. What a veteran Normal Sorceress does at clvl 12 to 20 that the table does not (S/U, cited)

- Primary damage: Maxroll's route (D2R S14, `docs/sme/play-act-route.md` MS, `docs/research/community-builds-2026-11-30.md` M3) levels with Nova from clvl 12 to 26 (Static Field 6-9, Nova 12-26) and respecs at 26. The table keeps the guides' rows 2 to 11 but the Nova rows 12-20 are Charged Bolt "the doc's fallback" because Nova is not played by any combat profile (V, the table `note`; `docs/research/sorc-guides-2026-11-30.md`). So the "community order" is half a plan: the part that carries the guide's dps (Nova plus Static Field plus a respec) is absent. D2R detail, classic differences U.
- Act progress: guides kill Andariel at clvl 15 to 17 and move to Act 2 (Radament, tombs 17 to 25 per G1; `play-act-route.md` lines 82 and 120, S). The bot is still in Act 1 at 17 and has never met Andariel. Humans do Andariel in a party or with a strong merc (HC guide, V `play-act-route.md`: "a sorc without a strong merc does not melee her").
- Merc: Act 2 Defiance or Prayer mercenary "great for getting the Sorceress through Normal" (SRC Arreat Summit H2, `docs/research/builds-sorceress-paladin-2026-11-30.md`); the bot swaps Rogue for the Act 2 merc only at Lut Gholein (`merc.replaceAtAct2`, V knobs), which it never reaches.
- Mana: Energy interleaved with Vitality (kolbot, S `docs/research/awesome-diablo-mining-2-2026-11-12.md`); `docs/sme/class-sorceress.md` section 3 proposes "3 Energy and 2 Vit per level from clvl 25" and says each 5 Energy is +10 mana against +10 life (U trade); Warmth 1 point "the cheapest mana fix there is" (SME T, V in the doc), which the cold table has deliberately removed.
- Waypoints first: a human takes the Jail waypoint once and teleports town to Jail 1 or Catacombs 2 thereafter (U from play knowledge; the waypoint list is V in `internal/plandata/progression-normal.json` purposes: "Jail WP", "Catacombs 2 WP").

## 7. Candidates, in order of expected effect

All are plan data; the user approves plan data (12-01 doc). None applied.

### Candidate 1: energy in the default table (measured)

Data diff in `internal/plandata/build-sorceress_normal30.json`, rows clvl 5 to 16 (12 rows), `vitality` 5 to 3 and `energy` 0 to 2 (identical to rows of `build-sorceress_normal30_energy.json`, V by diff: skills equal, only those 12 rows differ, 24 Energy points). Equivalent without a file edit: make `sorceress_normal30_energy` the fresh-Sorceress selector (Go, `leveler.SelectBuild`; not data, so the file edit is the smaller change; it also needs `TestSorcNormal30EnergyVariant` re-pointed).
- Expected effect: clvl 16 about 280 minutes earlier, clvl 17 about 370 minutes earlier (measured, one seed); mana belt empty 52 to 33 percent; more time in Cloister.
- Risk: max life 157 against 201 at clvl 15-16; 2 deaths against 1. Mitigation to test as a variant: 1 Energy plus 4 Vitality per level (12 Energy points), unmeasured (U).
- Test: seeds 12 and 13, row `loadout.sorceress-example-fresh` with the edited default, uncheated. Flip: the first `minute` line at clvl 16 at or before minute 800 on both seeds (baseline 985) and at clvl 17 at or before 1300 (baseline 1595); `deaths` at most 2; `writes after start` 0. The row's own Ice Bolt and Teleport asserts will NOT flip (clvl 21 and 18 are out of reach in 1800 minutes).

### Candidate 2: let casters farm Outer Cloister and Jail 1 from clvl 15 (route data)

Data diff in `internal/plandata/progression-normal.json`: area 27 Outer Cloister `"enter_clvl": 18` to `15`, area 29 Jail 1 `"enter_clvl": 18` to `15` (`leave_clvl` 18 and `melee_enter_clvl` unchanged). Rationale: these are already the walk's transit areas and the hero already spends 100 minutes in Cloister at clvl 15-16; with the floor at 18 the picker never picks Jail 1 as a destination and lands on Cave 2 or the Mausoleum (27 to 46 xp per minute) when Catacombs is closed (V `level plan` lines). Jail 1 paid 1009 xp per minute at 62 life per minute (12 minutes seen).
- Expected effect: larger than candidate 1 if the hero survives Barracks, but with the widest variance (S Barracks visits cost 140 to 260 life).
- Risk: reverses a protective floor that came from the d2-sme (docs/research/sorc-clvl16-plateau.md finding 3, U source); more deaths. Run it together with candidate 1 only after candidate 1 alone is measured, and with a living merc (the merc claim is in the run).
- Test: same row, one seed, uncheated: minutes in area 29 at clvl 15-16 at or above 100 (baseline 12), a `wp: activated 29` line present, deaths at most 3.

### Candidate 3: Warmth for the dead Static Field point (small, cheap)

Data diff in `build-sorceress_normal30.json`: row clvl 7 `{"skill": "Static Field", "points": 1}` to `{"skill": "Warmth", "points": 1}`. Static Field cast kills are 26 in 1677 minutes and no later row needs it (Nova not bought, Energy Shield not bought; V table and 12-01 doc, planner flag `unsupported_points`). Warmth gives +30 percent mana recovery at level 1 (SME T). Check Warmth's prerequisites and clvl in `skills.txt` before landing (clvl 1, none per `docs/sme/class-sorceress.md` table; the Blizzard endgame table also buys it).
- Expected effect: small (U; natural regen only helps between fights; the energy pair shows +68 percent mana moved the belt-empty share by 19 points, Warmth is a smaller lever).
- Risk: loses the Static Field opener against elites and bosses (`combat.staticCastsBR` 0 already keeps it off the Blood Raven fight, V knobs).
- Test: same row, seed 12; assert `skills: allocated` shows Warmth at clvl 7 and compare the mana-belt-empty share (baseline 52 percent at 15-16); expect a few points, inside noise on one seed, so judge it only on the mana-empty share over two seeds.

## 8. Is the fire variant the better default? Not shown

`build-sorceress_fire_normal30.json` (tier `experimental`): Fire Bolt 2 to 11 (9 points plus the Den point), Frozen Armor 5, Warmth 6, Fire Ball from 12 (4 points by clvl 16, 5 by 17), Teleport 18, Fire Mastery at 30; stats identical to the default (Vitality 5, no Energy). Evidence:
- No uncheated Proving Ground run of this table exists (V: no probe doc names it; `docs/probes/combat-drills-2026-11-27.md` uses it only as a clvl 24 drill hero, and `docs/probes/provingground-countess-2026-11-20.md` line 21 reports an older fire hero with 35 max mana at clvl 24 that ran out of mana in the first fights and chickened).
- On paper Fire Bolt costs a flat 2.5 mana (V `docs/sme/class-sorceress.md`, matrix 3.1), which stretches a 65 mana pool to about 26 casts instead of 7 Charged Bolts (I); against that, damage per cast at clvl 9 to 12 is about 16 to 28 (matrix: L8 13.5-16.5, L12 21.5-28.5), and Fire Ball's first points cost 5 to 10+ mana (SME T 5/9.5/14.5 against matrix 10 plus 1 per level: the two sources conflict, U which is right). So fire may or may not relieve mana; no number here decides it.
- The fire table carries Warmth (candidate 3's lever) and Fire Mastery late, and respecs at clvl 26 into the blizzard endgame (V table `respec`), so it is built for a longer horizon than this stall.
Verdict: keep the cold table as the default; the fire table is an unmeasured alternative. If the user wants the question answered, run one uncheated seed of `sorceress_fire_normal30` (needs the scenario's `trigger.build` field, existing per the energy probe) and compare the same minute-line checklist; do not decide from this document.

## 9. What I could not establish

- Whether Barracks and Cloister kill rates (3.7 to 4.8 per minute) are limited by damage or by the hero fleeing; the logs show kills, not hit ratios.
- Causes of the mid-area exits from Cloister and Barracks beyond the town-trip reasons above; `area skipped` and `crowd` lines were not tallied for this run.
- Exact potion sizes and prices (60 gold Minor Mana, U size), and the xp level-difference penalty (the xp per kill collapse is V, the formula is U).
- Whether the energy gain survives a second seed; the energy run also had 2 deaths and the merc revived on its own schedule (it was not tabulated).
- One seed per arm; the baseline and energy runs share seed 12 so the comparison is paired but one-sample.
