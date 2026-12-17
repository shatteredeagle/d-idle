# Paladin at Andariel: 41 attempts, no kill, the hero's own safety layer ends the run (2026-12-17)

> status: research, docs only (card andinv). Nothing run, no game, no Go, no knob changed. Companion of `docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md` (older, same loop) and `docs/research/slecon-gates-audit.md`. The model doc named in the brief (`blood-raven-sorc-2026-12-17.md` on branch agent/brinv) was not found on this machine (no worktree, no branch); the method used here is the brief's: read the bot log, count lines myself, tag every claim.

Tags: V = read in the log or code at the cited place, or counted by me; S = secondary (a doc says so); U = inference. Log "time" values are wall-clock stamps of a lockstep run; the `elapsed`, `sec=` and `vtMs` fields are game time (brief; I did not re-derive the clock). Evidence directory (read only): `~/.cache/andyrecert/day-2026-12-17-X/level.fresh-andariel-b-recert-6123/out/` (`LOG` below = `level.fresh-andariel-b-recert_Paladin_6123.bot.log`, 972,091 lines; `results.json`; `*.effcfg.json`; `ARM.txt` one level up). The `.jnl` (1.5 GB) was not opened: everything below comes from the bot log.

## 0. Corrections to the premise (read first)

1. **The hero almost never fought Andariel.** 41 Andariel `boss run` lines exist (V, grep `"msg":"boss run"` with boss Andariel). The hero came within 10 tiles of her in **3** of them (V: min of max(|dx|,|dy|) between `boss view: unique` name Andariel and the hero, per run; 35 more ended 17 to 92 tiles away, 3 never saw her). Her position stays at (46,46) in Catacombs 4 (area 37) while the hero stands at (85..100, 117..136) (V LOG 773600-774100). The other 38 attempts were lost in the door crowd (Dark Ones, Dark Shamans, 15 to 36 hostiles within reach, V `fight.tick maxHostiles` 18-19, `remaining=35`) and in champion/unique packs ("Wind Froth", "Ice Shank the Flayer" ... 15 distinct uniques seen, V `boss view` names).
2. **"Best Andariel at 75% life" is real but only 2 runs and 1 more at 99%.** Andariel life seen: 100 in 452 views, 76 or 77 in 8 views (LOG 778650-778775, 17:07:30 to 17:07:32, then 17:07:48), 75 once, 94/97/83 inside the same fight. The 18:14:54 run reached her (dist 2) and left at 99%.
3. **Settings of this arm (V `ARM.txt`, `*.effcfg.json`)**: pin e60b0d858 (origin/main before the kit, portal and revive code merged at 17:47, 17:56, 18:07 EST, V `git log --merges`); knobs by env only: `quests.andarielGateLevel` 11, `town.beltTrigger` 1, `route.roadFloorsOff` 1, `route.towerMinLevel*` 0, `loot.lowGoldBelow` 25000, `boss.br*`. Row build key `sololeveling_paladin_start` did NOT reach the allocator: every point was spent by `paladin-normal30-v2` (V LOG `auto-alloc ... (build paladin-normal30-v2)`, 97 lines; `ARM.txt` line 5 says the same). The fix (card buildsel, merged 12:26 EST, V `git log 147dee36c`) landed after the run started (11:35).

## 1. The 41 runs: life, potions, merc by cause

Source: 41 `boss run` rows plus the `boss decision` line before each (35 decisions in the whole log, V grep `boss decision`, kinds: 29 retreat, 3 abort, 2 escape, 1 chicken) plus the cancel line `boss run cancelled from outside` (cause) plus the last `merc: seen/died` line before the row. Merc = free Rogue archer (class 271, level 7 to 12), not a mercenary bought for the kit.

| ended by (log cause) | runs | hero life % at the decision | potions (healing+rejuv) at the decision | merc at the end of the run |
|---|---|---|---|---|
| retreat line crossed, then `bot: town trip due` (emergency trip, `[0 healing potions]` or kit) | 16 | 34 to 48 (22 retreat decisions overall: median 42) | 1 to 8 (decision counts pack too; the trip said belt 0) | 29 of 41 dead, 12 alive across all runs |
| retreat, then hero dies on the walk to the stage point (`stage goto: combat: character is dead`, cancel `character died`) | 8 | 34 to 44 at the retreat | 1 to 6 | mostly dead |
| retreat, then `safety chicken` / `safety town-portal` / `escape` / `chicken` | 6 | 4 to 22 at the exit | 0 to 1 | dead |
| abort at the approach, `needs 3 potions, have 0` (run.go:496) | 3 | 13, 100, 100 | 0 | dead |
| stop requested, level changed, left route, other | 8 | n/a | n/a | n/a |

Retreat decisions (22): hero life 34..48, `stage line 45% (forced true|false)`, boss life 100 in 21 of 22 (77 in one), potions in belt+pack 1 (6x), 3 (3x), 4 (4x), 5 (6x), 6 (2x), 8 (1x) (V `boss decision` lines, e.g. LOG 369257, 459653, 778776). So the hero retreats with potions left in 16 of 22 cases: the retreat line is not a potion-out line.

Pattern per attempt (V LOG 459600-459760, 15:05:17 to 15:05:19): the door crowd takes hero life 87% to 43% in about 10 fight-seconds (`fight area=37 kills=4 damage=105 minlife=43`), `combat staged: retreat line crossed` fires, the runner's `GoTo(stagePoint)` starts, the guard cancels it with `bot: town trip due`, a town trip restocks, the hero returns, repeat. Andariel is at boss life 100 and 90+ tiles away throughout.

## 2. What triggers each exit (code) and what tonight's flips change

| exit in the log | trigger | code (V, file:line at origin/main 1c5fbed22) | value in this run |
|---|---|---|---|
| `misfire / retreat` (class Behaviour) | any own exit: `OwnExit` is set when the cancel cause is the hero's own safety action (portal, chicken, trip due). This is a classifier label, not a threshold | `internal/attempt/attempt.go:90`; `OwnExit` field `attempt.go:50` | 34 + 3 (`cast`: the potion abort) + 3 harness + 1 left_route |
| stage retreat ("retreat n/5 at P% life: back to the staging portal") | hero life below `retreatLine`: row `retreatPct`, raised to `crowdRetreatPct` when `crowdN` hostiles stand within `crowdRadius`, raised to `noPotionRetreatPct` when potions 0; skipped when boss life < `noRetreatBossPct` | `internal/boss/encounter.go:560-640` (`yieldLine` 569, `stageRetreat` 597, `retreatLine` ~548) | Paladin row: `retreatPct` 45, `crowdRetreatPct` 45 (so the crowd line adds nothing today), `noPotionRetreatPct` 60, `noRetreatBossPct` 25, `maxTrips` 5, `chickenPct` 10 (`internal/boss/encounters.json:36-65`). V: the log says `stage line 45%` in 29 of 29 retreats |
| the fighter hands back at that line | `stagedYieldNow` in the fight loop | `internal/combat/fight.go:322-326` | fires at hero life 34 to 48 |
| reflex drink | life under `combat.drinkLifePct` (55); boss row `drinkPct` 60 is script-side | `internal/bot/safetylat.go:97-125`, `internal/combat/safety.go:275`, knob `combat.drinkLifePct` 55 (effcfg) | drinks at 60 and 36 to 51 in the sampled fight (LOG 459660-459750) |
| `bot: town trip due` | the guard cancels a Clearing or Traveling action when `tripDueNow` | `internal/bot/loop.go:1300-1301`, `tripDueNow` 1325; `errTripDue` `internal/bot/state.go:33` | 16 + more cancels |
| why the trip is due DURING a boss run | a boss run holds only ROUTINE trips (`r.bossRun.Load() && !emergency` returns false), an EMERGENCY trip is never held | `internal/bot/goal.go:2124-2145` (`tripState`), emergency set at `goal.go:560` (resource policy, belt HP 0), `goal.go:566-568` (kit HP 0), `goal.go:589-592` (`healing < resupplyPotions(2)` with gold >= `resource.potionTripMinGold` 30, `emergency = healing == 0`) | all 16 trips logged right after a `town trip due` cancel are `emergency:true` (V grep `"msg":"town trip"` within 400 lines): `[0 healing potions]` 9, `kit: healing potions 0/1` 5, `recovery restock: no healing potion` 3 |
| emergency gap | cooldown / 4 | `goal.go:2141-2143`; `bot.resupplyCooldownSec` 240 (so 60 s) | n/a |
| approach abort | `v.Potions < PotionFloor(MinPotions)` | `internal/boss/run.go:495-496`; row `pullMinPotions` 6 | abort at 0 potions (3 times) |
| chicken / escape | `chickenPct` 10 (log shows `chicken 12%`) and no portal | `internal/boss/encounter.go` + `run.go` decide() | hero life 4 to 22 |

Why "healing 0" counts so often: the trip test reads belt/pack healing from `beltAndInv` (`goal.go:297`), the boss runner reads `View.Potions` (healing+rejuv, pack included). A hero that retreats with "5 potions" can have an empty belt (V: `town trip ... heal 4` next to `[0 healing potions]` at LOG 445753, 15:00:23). Which view is right is U (not traced).

Belt: 4 slots (leather belt, V `shop: potion plan slots=4`), mostly Minor Healing Potions (V 6,079 of 11,905 belt-box samples in `minute` lines; Light Healing 843, Rejuvenation 143). Gold is 7 to 1,100 (V results.json gold 7 at the end; `town trip` lines).

**Do tonight's flips change these?**

| flip | on main? | effect on this loop | tag |
|---|---|---|---|
| `town.beltTrigger` 1 (SL empty-belt trip only, road kit counts off) | env in this run; default change is on branch `agent/beltroad`  (a sibling worktree, card says "merged, not verified live", 14 tests re-pinned) | already active in the run, and the loop persisted: 16 trips are "0 healing potions" = the belt-empty trigger itself. It does not remove the emergency-trip cancel of a boss run | V env + goal.go |
| kit gates relaxed (card sleconkit, merged e624e451c 18:07): Andariel Paladin/Sorceress rows in `internal/plandata/actgates.json` ask `potions` 1, `torso` false; Blood Raven gate defaults SL | on main; not in this run (pin e60b0d858) | changes the BOARD gate that lets her start, not the boss runner (`pullMinPotions` 6 in `encounters.json` and the approach abort at `run.go:496` are separate and unchanged) | V cards 74883, actgates.json |
| revive after kit, cap 12/h (slecrevivecode, merged 17:47) | on main; not in run | merc was dead in 29 of 41 runs; revive may raise merc-alive share, no effect on the retreat code | V card 74885 |
| tome-first (`town.tomeFirst` 1, slecportalcode, merged 17:56) | on main; not in run | removes "no portal" deadlocks (`escape hasTP false`, 2 runs, and `town: no way home ... no scroll or tome` 1 run); no effect on the retreat line | V card 74884, LOG 571342 |
| Sorc floor (Blood Raven, Sorceress only, `env.brClassFloors`) | on main | Sorceress only; no effect on the Paladin | S card 74883 |
| buildsel (allocator now takes the row build) | on main since 12:26, after the run began | the Paladin would spend points by `sololeveling_paladin_start` (Holy Fire, Zeal) instead of Might-heavy `paladin-normal30-v2`; effect on kills not measured | V git log, ARM.txt |
| loot flip (`loot.lowGoldBelow` 25000, `minValuePerCell` 10) | env in the run (slecloot branch name not found; flags only) | already active; gold still 7 to 1,100 | V env |

None of the flips touches `retreatPct` 45, `maxTrips`, the emergency-trip exemption in `tripState`, or the crowd handling. So the attempt shape (retreat at 45, emergency trip cancels the walk) is unchanged by tonight's merges (U for the next run; no run exists).

## 3. Damage, skills, build, Blood Raven contrast

- **Build and level (V)**: Paladin, clvl 15 to 17 at the fights (`status level 15`, `minute clvl 17`), max life 188 at 15 and 243 at 17 (V `status life`, `minute maxLife`), str 52 dex 21 vit 77 energy 15 (results.json stats). Skill levels at the end (V results.json `skill_levels`, order Sacrifice 1, Smite 0, Might 7, Prayer 1, Resist Fire 0, Holy Bolt 1, Holy Fire 3, ..., Zeal 4). Allocation order (V LOG `auto-alloc`): Might clvl 2,4 to 9, Sacrifice 3, Prayer 4, Holy Fire 10 / 16 / 17, Holy Bolt 11, Zeal 12 to 15. Build running = `paladin-normal30-v2` (allocator), table label `sololeveling_paladin_start` (minute line `table`). Smite appears 9 times in the log, Blessed Hammer 0, Charge 6.
- **Skills used against her (V)**: 26 `attack` engage lines on Andariel, all `Zeal`; fallback `Attack` appears when Zeal is on cast gap or no mana (`cast expect failed ... no_effect`, 1,195 times). Mana is tiny (maxMana 39 at clvl 17, V minute line; planner warns `mana_starved`).
- **No aura, whole run (V)**: all 3,716 `minute` lines read `"aura":0` and `upkeep aura:0/0`; the invariant `aura-off` fired 1,440 times (LOG, first at 11:36:28, 25 s in); results `right_skill` 0. Might 7 and Holy Fire 3 are learned and never active. Profiles in `internal/combat/classdata/profiles.json` list Might/Holy Fire/Prayer, so the data exists; why none was bound is U (not traced; the invariant row is `internal/bot/invariants.go:52`, facts `:656`).
- **Gear (V results.json `worn`)**: one dagger (quality 2) and a leather belt; 17 pack items (rings, amulets, jewels, charms) not worn. Gold 7 at the end. Merc dead in 29 of 41 runs.
- **Damage to her (V, one fight)**: LOG 778650-778775 (17:07:30 to 17:07:32): 3 `Zeal` engage lines at dist 2 per game second, Andariel 100 to 97 to 94 to 83 to 77 in about 14 fight-seconds (the `fight.tick sec` fields 1,1,1,10,1), `bossMaxLife` 1024 in the `boss run` row. That is about 235 life in 14 s, roughly 17 per second (derived, U in the exact number). A kill at that rate needs about 60 s of uninterrupted melee, while the hero lost 100% to 34% of 243 life in the same 14 s and drank 3 healing and 2 rejuvenation potions (V `combat potion` lines at 17:07:31 and 17:07:32). A kill is out of reach by roughly a factor of 3 to 4 on damage alone (U: it ignores her poison and the 35 adds around).
- **Blood Raven contrast (V)**: one kill, `boss run` row LOG 45460: elapsed 1m59s, `bossMaxLife` 113, phases `attack,hazard:adds,attack,hazard:adds,attack,loot`, clvl 8, 4 `combat potion` lines in the window (LOG 44900-45460), hero life 69 to 73% at each phase, gold 336, potions 6 to 4 on the minute lines. Andariel's life is 9 times hers (1024 vs 113) and she comes with a 15 to 35 monster door crowd instead of a few skeletons; so "kills BR in 2 or 3 potions" does not transfer.
- **6121 (note only)**: same arm, seed 6121: VOID, `no boss decision for Andariel in 4000 game minutes (the bot never fought)`, clvl 17, gold 3 (V results.json). 5 `boss run` rows in total; the cause is not read here (U); `ARM.txt` and the card sleconkit name the kit part of the Andariel gate (6 potions + torso, 120 min wall) as the likely hold, now relaxed on main.

## 4. SoloLeveling at Andariel versus ours

SoloLeveling (S, our own prior-art docs; I did not re-open the repo):
- Potion thresholds, softcore Paladin: drink healing at 75% life, rejuvenation at 40%, mana potion at 55% mana, town-portal chicken at 35%, chicken at 10% (S `docs/research/sololeveling-deep-read-2026-12-05.md:88`, from `config/Paladin.SoloLeveling.js:95-105`); merc potion at 75.
- No retreat script in the attack path; the safety is in separate threads (ToolsThread potion/chicken, TownChicken at 35%) that pause the script, visit town and resume (S deep-read 2.4, `TownChicken.js:38-66`).
- Andariel: skipped below clvl 11, aborts "too early" below 12 inside the script (S `priorart-soloplay-gates-2026-12-08.md` A13, A14), antidotes bought at the door when poison resist < 75 (B2), walkers walk five fixed points killing Dark Shamans first, no kit/life/merc gate, a failed kill is a retry up to 5 times (A3, `andariel.js:42-48`).
- Our own doc says SL's Paladin that fights her at low level "is a hero that fights Andariel under-leveled and dies" and that SL Sorceress start went 0 of 8 against ours 8 of 8 in the arena (S `sololeveling-act1-vs-ours-2026-12-11.md:95`). So SL does not prove the under-level fight is winnable; it proves the loop is cheap (die, retry).

Ours (V): drink 55 (vs 75), chicken `combat.chickenPct` 25 and boss row 10 (vs 10), portal retreat at 45 with a 5-trip budget per attempt, board gate level 18 for the Paladin (row `levelMerc` 18, `noRetreatLevel` 21, `actgates.json`) overridden to 11 here, Zeal as the only melee skill. The difference that matters is not the drink line but that the SL hero stays in the fight after a drink and takes the trip as a whole-script pause, while ours also walks away at 45% BEFORE the door crowd is even dead, then loses the walk to an emergency-trip cancel. S/U: SL's 75/40/35/10 numbers are tuned for its own potion supply and gear (not measured against our fights); do not copy them without an arena run.

## 5. Ranked fix list (no code written; every row needs a run or a test before a default moves)

Ranking logic: fix what makes the hero reach and hurt her at all (38 of 41 attempts never did) before tuning how it leaves.

| # | fix | data or code | files | build-specific or general | risk | tag |
|---|---|---|---|---|---|---|
| 1 | Find why no aura is ever active (aura 0 in 3,716 of 3,716 minute lines; Might 7 / Holy Fire 3 learned). Trace the aura bind for the d2d backend with `paladin-normal30-v2` and then `sololeveling_paladin_start`; then fix in data if the profile lacks it, in code if the bind is missing | likely code (bind) or data (profile selection) | `internal/combat/classdata/profiles.json`, `internal/bot/invariants.go:52,656`, upkeep (not located) | Paladin first; the same invariant covers Necromancer-like aura users | low (more damage, free) | U for the cause |
| 2 | Wear what the pack holds / gear: one dagger and a belt at clvl 17 with 17 unworn pack items; check `resource.gearDecisions` and `leveler.gearScore` rows (both set by the scenario row) | data first | `internal/gear` rows, scenario row knobs | general | low | V gear, U cause |
| 3 | Do not let an emergency trip cancel the retreat walk of a boss run that has potions in the pack: make `tripState` and `View.Potions` agree (the boss decision says 3 to 8 potions, the trip says 0 healing); either count pack potions in the trip test or let the boss runner refill from the pack first | code | `internal/bot/goal.go:297-310,531,560-592,2124-2145`; `internal/boss/run.go` View | general | medium (changes when hero goes home; needs Paladin and Sorceress tests, AGENTS two-build rule) | U (which view is wrong) |
| 4 | Retreat only when the boss, not the door crowd, is the threat: hold the stage point (`hold-ring`) until the ring is clear or hero life < `noPotionRetreatPct` with potions 0; raise `maxTrips` use only after the first hit on her. Today `retreatPct` 45 and `crowdRetreatPct` 45 fire in the crowd with boss life 100 in 21 of 22 retreats | data (rows) first: per-class `retreatPct` / `crowdRetreatPct` for the Paladin (35 to 40, as the Barbarian row has 40) | `internal/boss/encounters.json:36-65` (Paladin row; the Sorc row 40 / 45 already differs) | Paladin row only | medium: lower line = more deaths (death is allowed, `quests.andarielGateLevel` description) | S proposal P1 of the 2026-12-14 doc, not measured |
| 5 | Raise the drink line inside boss fights to the SL 75% for the Paladin (potion at 75, TP at 35) so potions are used before the retreat line; keep `maxPotions` per fight | data (`boss.drinkPct`, row `drinkPct` 60 to 75) | `internal/boss/encounters.json`, `internal/env/tuning_boss.go` (`boss.drinkPct` default 0 = row) | Paladin first | low-medium (burns potions; minor potions heal little at 243 life) | S |
| 6 | Potion quality and belt: buy Light Healing when gold allows, a 4-slot belt holds 4; `shop: potion plan wantHP 3..5` is sized for the belt | data (`resource` / shop plan knobs) | `internal/town`, plan rows | general | low | V belt content |
| 7 | Raise the Andariel level gate back toward the class row (Paladin 18, `noRetreatLevel` 21) for MEASURED runs, keep 11 for the SL arm | data | `internal/plandata/actgates.json`, env `quests.andarielGateLevel` | Paladin row | low, but it is the question the owner is testing | S |
| 8 | Merc: the free archer dies 29 of 41 runs; keep revive after kit (merged); no change needed until a run shows it | already merged | `internal/env/tuning_merc.go` | general | n/a | V card 74885 |

Not a fix: lowering `retreatPct` alone. With damage near 17 per second against 15 per second taken from 20 to 35 adds, a later retreat gives more deaths, not more kills (U).

## 6. Not verified, and what would settle it

- Why the aura is never bound (item 1): read the upkeep/bind path with one `D2BOT` trace line; offline fake.
- Whether `View.Potions` or the trip's belt count is wrong at the 16 emergency cancels: the new `boss decision potions=` plus `town trip heal=` lines in the same log are enough (both already logged, join by time).
- Kill rate per second with an aura and gear: needs an earned run; none exists. This doc is offline only. Nothing was verified live; no game, no character touched, no files written under `~/.cache/andyrecert`.
