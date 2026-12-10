# Skill cap vs the Paladin and Sorceress plan tables in the 0.1.6 rc (2026-12-10)

> status: current, 2026-12-10 (card capcheck, docs only, nothing run in a game, nothing pushed). Rule and proof: docs/research/decomp71-skill-cap-2026-12-10.md. Tables read at commit 1767faa24 (tag didle-v0.1.6, the 0.1.7 content).

Tags: **V** read or computed by script from the committed files; **D** from the capacity file; **I** inferred; **U** unverified.

## Answer

**The 0.1.7 evidence is not affected (no).** Both default tables are clean up to the level at which every Andariel record was made (clvl 18 to 19). The only default-table break is the Sorceress default `sorceress_normal30_atk` at clvl 20 to 22, one Fire Ball point late for three levels, caught up at clvl 23. Fix it in 0.1.8; it needs a config-hash change (the plan tables are in the hash), so it must not go into the 0.1.7 cut.

## 1. Tables and cap check

Rule (decomp71, V run in the emulator): the nth point in a skill needs `clvl >= reqlevel + n - 1`, so `held <= clvl - reqlevel + 1`. Method: replay each table's rows in clvl order with the points spent at the row's level, reqlevel from `data/capabilities/capabilities.json` (D, equal to skills.txt per decomp71), flag `held > cap`. Script: the replay is 25 lines of Python over `internal/plandata/build-*.json` (not committed; the result is identical to the 12 first breaks decomp71 lists and to the `cap` lines of `data/build-cap-ratchet.json`, V). No row of these tables names a skill without a reqlevel (V).

Which table a class gets (V, `internal/leveler/build.go` `SelectBuild`, `freshBuild`, `defaultBuild`; `internal/gear/gear.go`):

| Class | Fresh hero (clvl 1) | Hero that already owns a skill the fresh table drops | `--build endgame` / config `levelerBuild` |
|---|---|---|---|
| Sorceress | `sorceress_normal30_atk` (DEFAULT) | legacy `fallback` (= `fallback-lightning`, `defaultBuild["sorceress"]`) | `sorceress_blizzard_endgame90` |
| Paladin | `paladin-normal30-v2` (DEFAULT) | legacy `paladin-normal30` | `paladin_hammerdin_endgame90` |

The default does not vary by difficulty: tables are per class, Normal to clvl 30 (V; Nightmare and Hell use the same selector, and the endgame tables run to 90). Opt-in selectable by name (selector in each file): everything below.

| Table (class) | How selected | Result |
|---|---|---|
| `sorceress_normal30_atk` | fresh default | **BREAK**: clvl 20 Fire Ball holds 10, cap 9; clvl 21 holds 11, cap 10; clvl 22 holds 12, cap 11 (3 rows, all one point short) |
| `fallback` / `fallback-lightning`, `-v2`, `-v3`, `primary-blizzard` | legacy default, v2/v3 by name | clean |
| `sorceress_normal30`, `_str`, `_vit`, `sorceress_fire_normal30`, `sorceress_leveling_vitfirst`, `sorceress_blizzard_endgame90`, 6 `sololeveling_sorceress_*` | by name / `endgame` | clean |
| `paladin-normal30-v2` | fresh default | clean (Zeal 4 to clvl 15 within cap, Blessed Hammer from 18 one per level; Izual quest pair at clvl 23 lands exactly on the cap, V) |
| `paladin-normal30`, `paladin-zealot-lite`, `paladin_holyfire_first`, `paladin_v2_pts/_sac/_sacpts`, 3 `sololeveling_paladin_*` | legacy default / by name | clean |
| `paladin_hammerdin_endgame90` | `endgame`, catalog "from level 30" variant | **BREAK**: clvl 18 Blessed Hammer holds 9 (the banked points), cap 1; stays above the cap through clvl 26 (12 rows) |
| `paladin_hammerdin_guide` (community order) | by name | **BREAK**: clvl 18 Blessed Hammer 8 vs cap 1, Concentration 2 vs 1; 16 rows to clvl 36 |
| `paladin_hammerdin_zeal_endgame90` | by name | **BREAK**: clvl 15 Zeal holds 5, cap 4 (1 row) |

The respec path `sorceress_fire_normal30 -> sorceress_blizzard_endgame90` also appears in the ratchet file (Blizzard, clvl 44 and 45); I did not replay it (U).

The catalog `RecommendedVariant` (endgame90 variant from clvl 30) is used only by the build cards in `internal/points/buildcards.go` (V grep): it is a recommendation shown to the player, not an automatic table switch.

## 2. What the bot does at a refused point

Broken tables that matter: only the Sorceress default (rest are opt-in, section 1).

- Planning (V): `leveler.DBRule` (`internal/leveler/autoalloc.go:28`) tests only `s.ReqLevel > level` and the max level, no `reqlevel + held` term; `skilltree.CanAdd` (`skilltree.go:165`), `agency/validate.go:56`, `legit/budget.go:101` (`Open: ReqLevel <= Level`) and `points/legal.go:117` are the same (decomp71 B1 to B6). So the planner proposes the point.
- The click (V, `leveler.go:606` `spendSkill`): game.exe refuses it server side (decomp71 Q5), the unspent count does not fall, the function waits 1.2 s twice and returns `ok=false` with no error. No pause, no wrong skill learned.
- After it (V, `Do` at `leveler.go:355-372`, `skipSet`, `plan.go` `holdFuture`): the skill goes into `rejected[skill] = clvl`, the next replan skips it for the rest of that level, and the planner **holds** the point (a later row never gets it, owner direction 2026-12-07). The replan is empty, the round ends, the point stays unspent. No retry loop at the same level (the skip lasts for exactly that clvl). At the next level the skip expires and the point is tried again.
- Sorceress default trace (I from the above, not run): clvl 20 two Fire Ball points planned, 9th accepted, 10th refused and held; clvl 21: 10th accepted, 11th refused; clvl 22: 11th accepted, 12th refused; clvl 23: the 12th is accepted (cap 12), the clvl 23 Telekinesis point is spent normally. Cost: Fire Ball one level below the table for clvl 20 to 22 and one unspent skill point, about 2.5 s of wasted clicks per level. Nothing stuck, nothing spent on another skill, no table drift (the planner never buys a later row ahead).
- Lab d2d path (`runVerbs`, `cmd skillpt`): d2d equals game.exe on the cap (decomp71), so a refused verb behaves the same (I; verb path not traced here).
- For the opt-in Paladin tables the same hold applies, but the shortfall is large (the hammerdin tables hold 8 to 11 points unspent from clvl 18, Hammer catching up one level per level to clvl 26): the hero would sit on unspent points for 8 levels. Only reachable by naming the table or `endgame` (V). U whether the shipped UI offers the endgame table to a Normal hero before clvl 30.

## 3. 0.1.7 evidence against the tables

- Andariel records: Sorceress earned seed 7 killed Andariel at clvl 18 (`docs/probes/earned-sorceress-andariel-2026-12-04.md`, V line 9); earned Sorceress 2730 and Paladin 2628 `before_andariel` snapshots are clvl 18 (`docs/probes/earned-save-row-2026-12-08.md`, V); the Sorceress run 2710 was on the default table and drifted at clvl 11 (Telekinesis), a different, fixed bug (`docs/probes/earned-sorc-andariel-2710-2026-12-07.md`); the Paladin clones sat at clvl 18 to 20 (`earned-paladin-andariel-accel-2026-12-03.md`, `earned-paladin-andariel-2-2026-12-04.md`: clvl 20 at game minute 900 on `paladin-normal30-v2`).
- The first break in the default Sorceress table is clvl 20 (V), above every Andariel kill and above every `before_andariel` snapshot (all clvl 18 or 19). The default Paladin table has no break to clvl 30 (V). The recert row's Sorceress uses `sololeveling_sorceress_leveling` (`andariel-gate-readiness-2026-12-10.md`, V), which is clean.
- Spent skills vs table (V where a skill block was read): Paladin clone run `paladin-hammer-rerun2-2026-11-30.md` clvl 21: `Sacrifice=1,Smite=2,Might=11,Prayer=1,Zeal=5` (a different table than the one planned: nothing to do with the cap); rerun3 clvl 15: `Smite=6,Might=1,Prayer=1,Holy Bolt=1,Defiance=1,Blessed Aim=1,Cleansing=1` on the hammerdin guide. Neither shows a skill stuck below plan because of the cap: both are below clvl 18 where the cap first matters, and both are other defects. Sorceress `sololeveling-builds-test-2026-12-05.md` rows at clvl 6, 12, 18 (Fire Bolt 10, Static Field 1, Fire Ball 7 at clvl 18) equal the table's own totals (Fire Ball 7 at clvl 18 = cap 7, V).
- I found no run record of the default Sorceress table at clvl 20 to 22 with a skill block, so the one-point Fire Ball lag is **not observed**, only derived (U).

## 4. Recommendation

- **Harmless to 0.1.7: document, do not fix before the cut.** Reason: both classes' default tables are clean through clvl 19 and the Paladin default through 30; the Sorceress break is one point for three levels, self-healing at clvl 23, not stuck; every Andariel gate record is at clvl 18 to 19. The "no cap" assertions in docs and tests are wrong (decomp71 B1 to B6) but do not change what the shipped hero does.
- Smallest data-only fix for 0.1.8 (Sorceress default): in `internal/plandata/build-sorceress_normal30_atk.json` move the two Fire Ball points at clvl 20 and 21 and 22 one level each: the row at clvl 20 has 2 Fire Ball points, make it 1; clvl 21: 1 (already 1); clvl 22: 1; clvl 23: 1 and keep the Telekinesis there (the Telekinesis point moves to clvl 24, Teleport to clvl 25, Frozen Armor to clvl 26, as a ripple of one level), or alternatively move the second clvl 20 Fire Ball point to the row of clvl 26 (Fire Bolt) and keep the order. Either way the point is spent one level later and no point is refused. The ripple option changes when Teleport arrives (clvl 24 to 25), which the Act 2 plan cares about (`act2-offline-results-2026-12-10.md` item 3), so the minimal alternative is the first-listed one only after the owner picks: U which is preferable. Do it together with B8 (lint) and the `skilltree.CanAdd`/`DBRule` points term so the planner no longer proposes refused points.
- Config hash: **yes, it changes** (`internal/effcfg/effcfg.go:88` `tables_hash` is the hash of the embedded plan data, V), so it breaks the "evidence bound to config hash bfaf8094fdc6" carry-over of ADR 0037 item 5 if done before the stable cut. After the cut it belongs with the other held hash-changing branches in 0.1.8.
- If the owner wants the whole opt-in set clean too (not needed for 0.1.7): the three Paladin tables above need banked-point rows moved to one level per Hammer point (a design change, not a one-row move); out of scope here.

## 5. Open questions

1. Is a Sorceress that reaches clvl 20 to 22 on the default table shown the one-point lag anywhere in the UI (the "needs clvl" text of the skill page says the wrong number, decomp71 B1)? U.
2. Does the lab d2d verb path match the click path on a refused point (decomp71 D1 area)? U.
3. Shipped UI exposure of the `paladin_hammerdin_*` tables to a Normal hero (section 2 last bullet). U.
