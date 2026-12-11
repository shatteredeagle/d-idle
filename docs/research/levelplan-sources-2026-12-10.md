# Level plan sources per class and difficulty (2026-12-10)

> status: research, docs only, nothing changed. Triggered by the Barbarian proposal (docs/research/barb-level-plan-proposal-2026-12-10.md, #2795). Tags: V read in this checkout at commit 1767faa24 (file and function named), U not run live, inferred from code.

## 1. How the planner picks its rows (V)

- `internal/bot/plan.go` `parseLevelPlan` turns the farm slices of a class into steps only when the class row of `levelplan-<difficulty>.json` has `active:true`. `stepsFor` returns those steps, else the shared `progression-<difficulty>.json` rows ("a class without a v3 plan keeps them").
- `internal/bot/runner.go:419`: with knob `leveler.farmSchedule` 1 (default), `ApplyFarmBand` (`plan_farmband.go`) gives every class WITHOUT active v3 steps, in each difficulty that `farmband.json` lists, the Act 1 bands of its family plus the shipped Act 2+ progression rows and Den of Evil (area 8). `farmband.json` families: caster = Sorceress, Necromancer, Druid; martial = Paladin, Barbarian, Amazon, Assassin.
- Only Normal exists in `levelplan-*.json` (one file) and in `farmband.json` (`difficulties` has only `normal`). Nightmare and Hell therefore use `progression-nightmare.json` (20 rows, clvl 35 to 50) and `progression-hell.json` (19 rows, clvl 64+) for every class, with no per-class rows.
- Log origin: the picker line is `level plan: clvl N -> area ...` (`goal.go:2193`); the step's `Purpose` says `level plan v3 <id>` (active v3 row) or `farm band <id>` (family fallback). Band rows whose `why` reads "copied from the shipped Paladin level plan v3 row" (10 of the 16 martial bands, farmband.json lines 111-208) are literal Paladin copies.
- Class differences outside the plan: `MeleeTank` (plan.go:108) is Paladin and Barbarian only; it feeds `melee_enter_clvl`/`melee_min_clvl` of the progression rows, which band-derived and v3 steps do not carry. Route and admission floors use the trait `caster` of `internal/d2/classtraits.json` (Amazon, Assassin, Barbarian, Paladin = melee; Sorceress, Necromancer, Druid = caster).

## 2. Table: class x difficulty -> source

| Class | Normal | Nightmare | Hell |
|---|---|---|---|
| Paladin | OWN active v3 rows (22 slices, Act 1 to Ancient Tunnels 22-28; identical clvl windows to the martial bands) | progression rows | progression rows |
| Barbarian | row inactive -> martial bands = PALADIN COPY (Act 1) + shipped Act 2 rows | progression | progression |
| Amazon | inactive -> martial bands = Paladin copy | progression | progression |
| Assassin | inactive -> martial bands = Paladin copy | progression | progression |
| Sorceress | inactive -> caster bands (family fallback, not a Paladin copy) | progression | progression |
| Necromancer | inactive -> caster bands | progression | progression |
| Druid | inactive -> caster bands | progression | progression |

Only the Paladin row is `active:true` in `levelplan-normal.json` (V, JSON read). Every other class has a review-only row of 15 or 16 slices.

## 3. First Act 1 windows (clvl entry-exit, V from the JSON)

| Band | Paladin / martial (used by Pal, Barb, Ama, Ass) | Barbarian own row (inactive) | Caster bands (Sorc, Necro, Druid) | Sorc/Necro/Druid own rows (inactive) |
|---|---|---|---|---|
| Blood Moor | 1-3 | 1-4 | 1-4 | 1-4 |
| Cold Plains | 3-6 | 4-8 | 5-8 | 5-8 |
| Stony Field | 5-8 | 7-12 | 8-12 | 8-12 |
| Caves 1/2 | 6-9 | 6-9 | 6-9 | 6-9 |
| Black Marsh | 7-11 | Woods (5,6) 9-13 | in Tamoe/Marsh/Wood 9-13 | Woods 9-13 |
| Dark Wood | 8-11 | Woods 9-13 | 9-13 (inside the Tamoe band) | Woods 9-13 |
| Tamoe | 9-13 | 10-14 | 9-13 | 10-14 |
| Jail | 11-14 | 13-16 | none | 13-16 |
| Catacombs (35,36) | 12-18 | 13-18 | 13-21 (36,35,34) | 13-18 |

Amazon and Assassin own rows: Cold Plains 4-8, Stony Field 7-12, Woods 9-13, Catacombs 13-18 (V; "today's melee rows", no survival model).

Class-specific Stony Field / Dark Wood / Catacombs entries exist only in the inactive rows. Nothing class-specific runs today except the Paladin row, and the Paladin row is the martial band set.

Quest slices: the v3 rows hold Den of Evil, Blood Raven, Cain and Countess as `quest` slices. `ApplyFarmBand` keeps only area 8 (Den) from the shipped progression, so band-derived classes get no Blood Raven (Burial Grounds, area 17) row in Act 1 (V, plan_farmband.go loop; U whether another goal handles it).

## 4. Route knobs by class (V, docs/knobs.md route.*)

No `route.*` knob is keyed by class. They split only by trait: `route.barracksMinLevelCaster` / `barracksMinLifeCaster` (caster vs melee), `route.towerKitMana` (classes with ManaNeed 2: Sorc, Necro, Druid), and `admission.json` roads with `minLevel {melee, caster}` (Underground Passage 7/8, life 180/100; Act 2 sewers 14/16; Halls 20/...). Amazon and Assassin therefore get the Barbarian and Paladin floors although `MeleeTank` is false for them. `route.earlyRoute` (melee 7, caster 8) guards Dark Wood and the Passage: the martial Dark Wood band opens at 8, so the guard is not what stops a clvl 8 martial hero.

## 5. Risk list for tonight and the next runs (U, judgement from the numbers)

1. Barbarian, Amazon, Assassin enter Stony Field at clvl 5 (Barbarian's own SME row says 7, the progression rows say 7 melee / 8 caster) and Cold Plains at 3 (own row 4). Amazon and Assassin have no survival model and are weaker than a Paladin early. Highest risk: Amazon/Assassin Stony Field 5, Dark Wood 8, Jail 11, Catacombs 12.
2. Barbarian Jail at 11 and Catacombs at 12 against the own-row 13 and 13; Black Marsh 7 is two levels ahead of the Barbarian woods entry 9.
3. Casters: Catacombs window to 21 and the Tamoe band 9-13 with three areas are the caster family's own numbers; entries equal the Sorceress own rows, so no early-entry gap. Necromancer and Druid share them (no separate survival model).
4. Nightmare and Hell: one plan for all classes, no per-class rows; no class has been proven there.
5. All classes lose Blood Raven as a band row (quest slice only exists in v3 rows).

## 6. What is cheap to activate

- Barbarian, Amazon, Assassin: rows exist and are sane against progression rows (Barbarian is SME-judged, Amazon/Assassin are U copies of the Barbarian row). Flipping `active:true` is a one-line data change, hash-changing (0.1.9). Cost to watch: an active class takes ONLY its v3 steps (`stepsFor`), and the Barbarian/Sorceress/Druid/Amazon/Assassin rows end at `catacombs_late` (15-24) and Andariel, while the band path appends the shipped Act 2 rows; flipping alone drops Act 2 farm rows for that class (U, from reading `parseLevelPlan` and `ApplyFarmBand`, not run). Add Act 2 slices (copy the Paladin tail with a class-specific review) before activating for runs past clvl 24.
- Sorceress, Necromancer, Druid: active rows match the caster bands in Act 1 entry levels, so activation changes little before clvl 13 and shortens Catacombs from 21 to 18 plus adds Jail; needs new rows only for Act 2.
- Needs new rows, not a flip: Nightmare and Hell for every class (no `levelplan-nightmare.json`/`-hell.json` exist), Amazon/Assassin survival-based entries, a Blood Raven row for band classes.
- Cheapest safe fix for tonight, a band-data change only: give the martial family two bands, or move Barbarian/Amazon/Assassin to their own rows with `active:true`; the farmband `martial` row set is shared with Paladin, so editing it moves the Paladin too.

## 7. Open questions

- Is the Barbarian proposal (#2795) activating via `active:true` or via a separate family? This doc only shows both are data edits.
- U: whether any gate besides the picker applies the 'melee_enter' reductions to band-derived steps (none found in `ApplyFarmBand`).
