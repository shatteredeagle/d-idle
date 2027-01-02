# Barbarian 0.1.9 card spec (Group 2, config-hash-changing data card), 2026-12-10

> status: superseded in part 2026-12-27: G1 evidence is no longer invalidated automatically by a config-hash change; the impact note decides (docs/decisions.md 2026-12-20 line, amended 2026-12-27).

> Superseded 2027-01-01 (Q4): the Barbarian skill order follows SoloLeveling; rows 78-81 and D4 are history.

> status: spec, docs only, nothing run live, no data edited. One executable spec that merges five research notes: veteran rows [barb-level-plan-proposal](../research/barb-level-plan-proposal-2026-12-10.md) (VET), [barb-sololeveling-read](../research/barb-sololeveling-read-2026-12-10.md) (SOLO), [class-audit-barbarian](../research/class-audit-barbarian-2026-12-10.md) (AUDIT, cards BA1 to BA10), [neo-barb-stall](../research/neo-barb-stall-2026-12-10.md) (NEO), `levelplan-sources-2026-12-10.md` (LPS, on branch `agent/lpsources`, not yet on main, read there). Tags: **V** read or run in this checkout this session (file or command named), **S** taken from one of the five notes (named), **U** unverified. Classic 1.14d, no D2R facts.

## 0. Summary and five things the notes did not say

1. **The veteran rows, pasted as proposed, never hold Stony Field.** `FarmBand.Pick` takes the LATER row when two bands hold a clvl (V `internal/plandata/farmband.go:169`). I ran the 16 VET rows in file order (script in section 6): the held band is blood_moor 1 to 3, cold_plains 4 to 5, caves 6 to 7, black_marsh 8, dark_wood 9, tamoe 10 to 12, jail 13, catacombs 14 to 15. Stony Field (entry 7) is shadowed by `caves` (later row, 6 to 9) at clvl 7 and by `black_marsh` (8 to 11) after. The shipped Paladin copy has the same property: Stony Field is held only at clvl 5, which is exactly the Neo log ("window 5 to 8" at clvl 5). Section 1 gives a row order that does hold it; the owner/SME picks (decision D1).
2. **"Double Swing 6 points by clvl 9" is impossible in 1.14d.** The cap is `clvl >= reqlevel + points held` (V `internal/buildlint/lint.go` B8; V run in `docs/research/decomp71-skill-cap-2026-12-10.md`), Double Swing reqlevel 6 (V `data/capabilities/capabilities.json` `skills["Double Swing"].reqLevel`), so the nth point needs clvl 5+n: 4 points at clvl 9, 6 at clvl 11. **The shipped default already buys Double Swing at clvl 6 to 11, which is the earliest legal order.** The SOLO "ours at 11, theirs at 9" delta (SOLO section 5 item 2) is not a delta. Their comment counts something else or their game data differs (U).
3. **Band `tag` must be `V`, `S` or `U`.** `Band.validate` rejects anything else (V `farmband.go:124`). The VET paste-ready JSON uses `"tag":"EXP"` and would fail `LoadFarmBand`. Use `U` (veteran judgment, never run) or `S` where SOLO supports it.
4. **`barbarian` cannot be moved out of `martial` by editing the class list only.** A class in two families is an error (V `farmband.go:79`), and a family needs bands for every difficulty it appears in (LPS section 1 / `farmband.go:162`). Section 2 has the exact edit. Paladin, Amazon and Assassin stay on the old `martial` rows, unchanged.
5. **"Bash on specials, plain Attack on trash" is not expressible as data.** `classdata.Band` has only `minLevel`, `requires`, `attack`, `aura` (V `internal/combat/classdata.go:77`). The data-only form of the owner direction is a three-band attack list (section 3). The special-monster split is Go (U, not in this card).

## 1. Reconciled farm rows (item 1)

Columns: VET = veteran proposal window (entry-exit, kit); LP = the inactive `barbarian` row of `levelplan-normal.json` (V read; it is review-only, `active:false`); SHIP = the martial row that runs today for the Barbarian (V `farmband.json`); SOLO = SoloPlay/SoloLeveling evidence (S, SOLO sections 3 and 4). FINAL is the value to write. "SME" marks a conflict that the d2-sme agent or owner settles before the worker starts (decision list in section 5).

| id (areas) | VET | LP | SHIP | SOLO | FINAL (min-max, kit) | Why and conflict |
|---|---|---|---|---|---|---|
| blood_moor (2) | 1-4 | 1-4 | 1-3 | SoloPlay: chests to clvl 3, then Cave 2 | 1-4 | VET and LP agree. Effective hold ends at 3 anyway (cold_plains enters at 4, later row). |
| cold_plains (3) | 4-8, kit 5 | 4-8, kit 4 | 3-6, kit 4 | clears Cold Plains/Cave 2 to clvl 5 before Blood Raven | 4-8, kit 5 | Window agrees (VET, LP); kit 5 (VET) vs 4 (LP): **SME**, take VET (Bishibosh floor 5, V boss1-trace per VET). |
| caves (9, 13) | 6-9 | 6-9 | 6-9 | Cave 2 is their clvl 1 to 5 route | 6-9 | All agree. Placed BEFORE stony_field in the file (D1). |
| stony_field (4) | 7-10, kit 8 | 7-12 | 5-8, kit 6 (the stall) | does not farm it before Blood Raven's floor (5); passes through | 7-10, kit 8 | Entry 7 in VET, LP and (indirectly) SOLO: settled. **Exit conflict 10 vs 12: SME**, take VET 10 (LP is an unmodelled "today's melee row"). |
| black_marsh (6) | 8-11 | woods 9-13 (areas 5,6 in one slice) | 7-11 | Countess 8 to 11 for Barbarians only (merc/gear dependent, not adopted) | 9-11 (D1 option B) or 8-11 (option A) | VET 8, LP 9: **SME**. See D1: with later-wins this row only ever holds one clvl. |
| dark_wood (5) | 9-12 | woods 9-13 | 8-11 | | 9-12 | VET and LP agree on entry 9. Treehead floor 8 (S VET). |
| tamoe (7) | 10-14 | 10-14 | 9-13 | | 10-14 | VET and LP agree. |
| jail (29) | 13-16 | 13-16 | 11-14 | | 13-16 | VET and LP agree. Barracks floor is 11 (`route.barracksMinLevel`, S SOLO), the band only farms from 13. |
| catacombs (35, 36) | 14-19 | 13-18 | 12-18 | Andariel script floor 12 (not adopted) | 14-19 | **Conflict VET 14-19 vs LP 13-18: SME.** Take VET: Andariel floor 15 melee / 14 merc (V `actgates.json`) needs the hero to reach 15 inside the Catacombs, so exit 19 keeps the band open through the gate. |
| forgotten_cellars (24, 21, 22, 23) | 16-22 | 15-24 | 15-22 | | 16-22 | VET vs LP 15-24: take VET, **SME** (LP is a copy of the Paladin tail). |
| catacombs_late (36, 35, 34, 33) | 16-24 | 15-24 | 15-24 | | 16-24 | Entry 16 (VET) vs 15 (LP, SHIP): **SME**. |
| rocky_dry_hills (41, 42) | 17-24 | not in LP | 16-24 | | 17-24 | Act 2 rows exist only in VET and SHIP. VET. |
| far_oasis (43) | 18-25 | not in LP | 17-25 | | 18-25 | VET. |
| lost_city (44) | 20-26 | not in LP | 19-26 | | 20-26 | VET. |
| claw_viper_temple (58, 61) | 22-27 | not in LP | 21-27 | | 22-27 | VET. |
| ancient_tunnels (65) | 23-28 | not in LP | 22-28 | | 23-28 | VET. |

No row in any source below Barbarian entry floors that the quest board already enforces (Blood Raven melee 7, V `data/questboard/act1.json` `legacyFloor`, S NEO; monastery road 10, Andariel 15 / 14 merc). Blood Raven is not a band row at all: band-derived classes get no Blood Raven row and the Rogue comes from the board's own offer at clvl 7 (S LPS section 3; the strip text in NEO 4d is a separate UI card, not here).

**D1 (SME, decides the row ORDER, hence what the hero actually does).** Effective held band per clvl under later-row-wins (V script, section 6):

| clvl | Shipped martial row (today) | Option A: VET 16 rows as written | Option B: caves before stony_field, black_marsh from 9 |
|---|---|---|---|
| 1-3 | blood_moor / cold_plains | blood_moor (to 3) | blood_moor |
| 4-5 | cold_plains, stony_field at 5 | cold_plains | cold_plains |
| 6 | caves | caves | caves |
| 7 | black_marsh | caves | stony_field |
| 8 | dark_wood | black_marsh | stony_field |
| 9 | tamoe | dark_wood | dark_wood |
| 10-12 | tamoe / jail / catacombs | tamoe | tamoe |
| 13 | catacombs | jail | jail |
| 14-15 | catacombs | catacombs | catacombs |

Option A never farms Stony Field (the stall is fixed by absence: no clvl 5 Stony Field, but also no Stony Field at 7 or 8). Option B is what the veteran and SOLO text describe ("do not farm Stony Field before 7, then use it 7 to 8"): rows in file order `blood_moor, cold_plains, caves, stony_field, black_marsh(9-11), dark_wood(9-12), tamoe, ...`. **Recommendation: B**, because it is the only order where the VET `stony_field` row does anything; SME confirms or says "skip Stony Field entirely", in which case delete the row and the Neo wording (c) loses its target. U that either order is faster than the other: no XP/min simulation (VET section 5 names `internal/levelplan` as the tool; not run).

## 2. Data edits: farmband and levelplan (V paths)

Files (all under `internal/plandata/`, embedded in `plandata.FS`, hashed by `tablesHash()`; V VET section 1, `internal/effcfg/effcfg.go`):

1. `farmband.json` `families.martial`: `["paladin","amazon","assassin"]` (remove `"barbarian"`).
2. `farmband.json` `families.barbarian`: `["barbarian"]` (new key).
3. `farmband.json` `difficulties.normal.barbarian.bands`: the 16 rows of section 1 in the D1 order. Row shape as the existing martial rows (V): `{"id","areas":[..],"minLevel","maxLevel","tag":"U","kitLevel":N (only where set),"why"}`; `validate` needs tag V/S/U, a non-empty why, `kitLevel <= maxLevel`, known area ids (V `farmband.go:114`). `why` text: "Barbarian: <entry> (Paladin <n>); source VET row <id>".
4. `farmband.json` `doc`/`note`: mention the new family (free text; the `doc` key stays).
5. **Not** `levelplan-normal.json`. Flipping `classes.barbarian.active` to `true` would make `stepsFor` use ONLY the slices of that row, which end at `catacombs_late` + `andariel` and carry no Act 2 farm slices, dropping the shipped Act 2 rows that the band path appends (S LPS section 6, U not run). The brief's "levelplan barbarian family active:true" is therefore **replaced by "barbarian family in farmband.json"**: same runtime effect for Act 1, keeps Act 2. If the owner insists on the levelplan route instead, the card must also add the 6 Act 2 slices (copy the Paladin tail with this section's windows) and `ApplyFarmBand` stops applying to the class (`runner.go:419`, S LPS section 1). D2 below.
6. The inactive `levelplan-normal.json` Barbarian row stays review-only; update its `tag` text to point at the farmband family (optional, free text, no behaviour).

Tests that must change (V grep): `internal/plandata/farmband_test.go` (`TestFarmBandShipped` loops every class: passes if the family has bands; add a Barbarian row to `TestFarmBandPickTwoClasses`: expected band at clvl 4, 7, 9, 13 for Barbarian and unchanged for Paladin), `internal/bot/plan_farmband_test.go` (Paladin steps unchanged: V line 18 to 24; add Barbarian steps differ and include the Act 2 shipped rows).

## 3. Build table and profile changes (item 2)

### 3.1 Skill order: `internal/plandata/build-barbarian_melee_normal30.json`

Pre-check by script (section 6, `chk.py`, mirrors lint rules B1 to B4 and B8 against `data/capabilities/capabilities.json`; V run, output below). The current default passes every rule (`go run ./cmd/buildlint --class barbarian` shows 0 NEW findings, 6 allowlisted, none in this table except the B10 note below; V run).

| Proposed change | JSON path | Result against the cap and prerequisites |
|---|---|---|
| Keep Double Swing at clvl 6 to 11 (6 points at clvl 11) | `rows[clvl 6..11].skills` unchanged | already the earliest legal order. Max Double Swing held at clvl 9 is 4 (V B8), so "6 by clvl 9" is rejected, decision D3 is "accept the shipped order". |
| Frenzy first point at clvl 24, not 25 (owner: two-weapon kit from clvl 24) | `rows[clvl 24].skills` = `[{"skill":"Frenzy","points":1}]` | Frenzy reqlevel 24, prerequisite Double Throw (point at clvl 14): legal. |
| Frenzy 24 to 29, six points | `rows[clvl 25..29].skills` = Frenzy 1 each | 6th point needs clvl 24+5 = 29: legal. |
| Battle Orders moves from clvl 24 to clvl 30 | `rows[clvl 30].skills` = `[{"skill":"Battle Orders","points":1}]` | Battle Orders reqlevel 24, prerequisite Shout (clvl 13): legal; total points still 33, `TestBarbarianMeleeSingerRoute` pins (Frenzy 6, Battle Orders 1, total 33 at clvl 30, Double Swing 6 at clvl 11, clvl 5 mastery 4; V `guidefix_palbar_test.go:55`) all still hold. Cost: the profile buff ladder (`Battle Orders`) has no point for 6 levels (a skill without a point is not cast, U). SME may prefer Battle Orders at 24 and Frenzy 25 to 30 (today); that is D4. |
| `main_attack` rows | `main_attack`: `[{1-5 Bash},{6-24 Double Swing},{25-30 Frenzy}]` becomes `[{1-11 Bash},{12-23 Double Swing},{24-30 Frenzy}]` | `main_attack` is applied only for the Amazon (V `gearcheck.go:95`, S AUDIT section 2), so this is documentation of intent unless BA2 (Go) lands. B9/B10 care: Bash first point is clvl 2, `from_clvl 1` is the existing allowlisted B10 finding. Keep `weapon: "any"`. |
| Increased Stamina (reqlevel 12) | not bought | buying it costs a point from the 33 and breaks the `TestBarbarianMeleeSingerRoute` "no Increased Stamina" pin; SOLO uses a potion line instead (section 3.4). Not in this card. |

Output of the pre-check (V, `chk.py`):

```
CURRENT   violations: none | 33 points | Bash 7, Axe Mastery 4, Double Swing 12, Howl 1, Shout 1, Double Throw 1, Battle Orders 1, Frenzy 6
PROPOSED 24-30 (Frenzy 24-29, BO 30)  violations: none | 33 points | same totals
SOLOPLAY DS from clvl 3 (illustrative): B2 first at 3 needs 6; B8 point 2 at clvl 4 needs 7
max Double Swing held at clvl 9 under B8: 4 ; at clvl 11: 6
Increased Stamina at 12 replacing Howl: B3 Shout at 13 without Howl (Shout needs Howl)
```

### 3.2 Extended Frenzy after clvl 30 (owner: default continues with extended Frenzy; War Cry later)

AUDIT BA7. The default table ends at clvl 30 and a mid-game table switch is unsupported (S AUDIT section 2, `leveler/build.go`). Options (decision D5):
- **(a) extend `barbarian_melee_normal30` in place** with rows 31 to N: Frenzy 7 at clvl 31 ... (`nth` point needs clvl 23+n, so Frenzy 20 needs clvl 43), then Iron Skin (reqlevel 18, no prerequisite) and Vitality stats. Pre-check run: rows 31 to 43 with one Frenzy point each, V `chk.py` "EXT 31-43": no violation, Frenzy 19 at clvl 43. Name stays `..._normal30` (a misnomer: the id is referenced by 9 files and tests, V grep), so a worker renames nothing and notes it.
- **(b) catalogue variant** `internal/plandata/build-catalog.json` barbarian entry with `fromLevel: 30` pointing at `barbarian_frenzy_guide`, as Amazon/Assassin do (S AUDIT). That guide breaks B8 today (allowlisted: Double Swing at clvl 8 holds 4 vs 3; Frenzy at clvl 26), so it needs reordering first (rows to fix: `barbarian_frenzy_guide` clvl 8 and 26; S risk register C22) and its first 30 levels differ from the default (Double Swing 13, Iron Skin; V AUDIT section 2), so the catalogue handover would change points already spent.
Recommendation (a): data only, no handover problem. U on the stat rows after 30 (no source; keep Vitality). War Cry stays the separate `endgame` table (no change).

### 3.3 Attack choice: `internal/combat/classdata/profiles.json`, profile `profiles[11]` (class `barbarian`, no `build` key; V by index, re-find by class and absence of `build`)

Today `bands` = `[{minLevel 18, requires Frenzy, attack [Frenzy, Bash, Double Swing, Attack]}, {attack [Bash, Double Swing, Attack]}]`: Bash is first from clvl 2 to 24, Double Swing runs only when Bash is unaffordable, Frenzy from clvl 18 (V; this is the "dead `main_attack`" finding). Data-only change toward the owner direction (Bash early, Double Swing from 12, Frenzy from 24 with the two-weapon kit):

```json
"bands": [
 {"minLevel": 24, "requires": "Frenzy", "attack": ["Frenzy", "Double Swing", "Bash", "Attack"]},
 {"minLevel": 12, "requires": "Double Swing", "attack": ["Double Swing", "Bash", "Attack"]},
 {"attack": ["Bash", "Attack"]}
]
```

Constraints (V `internal/combat/class_test.go:34, 47`): the last band must have `minLevel 0` and no `requires`; bands descend by minLevel. SoloPlay's "Bash on specials, plain Attack on trash" is the third band only approximately (every monster gets Bash below 12; the special split is Go, U). `Frenzy` is skipped without two one-handed weapons (`dualWield`, V `gearcheck.go:71`), so before BA4 lands the clvl 24 band falls through to Double Swing: harmless. Class-flexibility: leave the other Barbarian profiles (`barbarian/frenzy`, `warcry`, `whirlwind`) untouched (V indices 14, 18, 22).

### 3.4 Stats and supply

- **Stat order**: keep the shipped rows (clvl 2 to 7 Vitality, 8 to 10 Dexterity, 11 to 13 Strength, then Vitality, Strength at 22 to 24, Vitality to 30; V table). SOLO's stat targets serve sword/armor requirements and cost about 30 Vitality by clvl 25 (S SOLO section 2, U effect); the owner rule is no equipment decisions, so do not adopt. SME may veto (D6). The B5 lint note (30-level table accepts 10 stat points at clvl 2, AUDIT section 1) is BA1 (`internal/buildlint`), separate and offline.
- **Stamina potions for clvl below 18** (SoloPlay: 12 bought with the first 1,000 gold, refilled each town trip; S SOLO section 2 and 5 item 4): no stamina potion kind exists in the supply data or Go (V grep: `internal/supply/profiles.json`, `chores-defaults.json` have no stamina key; stamina is read only by the drill code). It needs Go (buy and drink rule) and is **not data-only**: out of this card, cut as follow-up BA9 (S AUDIT table). U whether Increased Stamina via a skill point would be cheaper: it breaks the pinned test (above).

## 4. What must be activated, tests, gates, evidence (item 3)

### 4.1 Activation (V)

- The Barbarian bands become live by the `farmband.json` family (section 2). `leveler.farmSchedule` knob default 1 (V LPS section 1) so no knob flip. A `levelplan` `active` flip is not used (section 2 item 5).
- Config hash: `tablesHash()` hashes every embedded plandata file, and `profiles.json` is under `internal/combat/classdata`: check whether it is in the effective-config hash too (U: `go run ./cmd/effcfg --app --check`, per the 0.1.8 board G-2 row; the new value is recomputed on the branch, never predicted).

### 4.2 Tests (two builds, AGENTS.md build-flexibility rule)

1. `internal/plandata/farmband_test.go`: table over clvl 1 to 28 for Barbarian (D1 order, expected held band) AND Sorceress (caster family, unchanged) and Paladin (martial, unchanged): the row order is the behaviour, so the test pins the held band per clvl, not the file.
2. `internal/bot/plan_farmband_test.go`: `ApplyFarmBand` for Barbarian gives Act 1 bands of the new family plus the shipped Act 2 rows; Sorceress and Paladin steps equal their before-state.
3. `internal/plandata/guidefix_palbar_test.go` `TestBarbarianMeleeSingerRoute`: add clvl 24 check (`Frenzy 1`, `Battle Orders 0`) and keep clvl 30 pins; one other class' table (Paladin hammerdin default, V file) asserted unchanged.
4. `internal/combat` profile test (V `class_test.go`): the Barbarian band at clvl 11 = `[Bash, Attack]`, at 12 with Double Swing known = Double Swing first, at 24 with Frenzy known and a dual-wield kit = Frenzy first; Paladin or Sorceress unchanged. Knows-skill resolution is by name (build-flexibility: no numeric ids).
5. `go run ./cmd/buildlint --class barbarian`: 0 NEW (the allowlist is not touched; the B10 `Bash` from clvl 1 finding stays allowlisted); per package `go test -p 1 ./internal/plandata ./internal/combat ./internal/buildlint ./internal/bot -run 'FarmBand|Barbarian|Profile'` on the small box (AGENTS.md), whole-repo on the worker host (private ops rules).
6. `tools/preflight-local.sh` last line pasted in the report.

### 4.3 Gates and evidence for the 0.1.9 cut

- **G1 does not cover the Barbarian today.** `release/gates.json` G1 "8 of 10 seeds per class, shipping engine" reads only `docs/probes/andariel-table-*.md`, which the two recert rows `level.fresh-andariel-b-recert` (Paladin) and `level.fresh-andariel-sorc-b-recert` (Sorceress) fill (V `docs/probes/andariel-gate-readiness-2026-12-10.md` section 1 per the gate-evidence plan; S: `docs/process/gate-evidence-plan-2026-12-10.md` section 1 "the checker's per class counts only the two recert rows"). `actgates.json` has no Barbarian row (V printed; archetype `melee` level 15 / merc 14 applies; AUDIT BA3). A Barbarian G1 row therefore means: a new scenario row `level.fresh-andariel-barb-recert` in `tools/provingground/scenarios/` (shape of the two siblings, V ids exist in `levelfresh.json`), 10 registered seeds (U: seed range not yet allocated; coordinator assigns), `andyrecert.py` extended to list the class (U: Python change), and the stable notes claim the Barbarian only if the owner extends the G1 scope (open question below). Without that the 0.1.9 evidence for this card is the synthetic/earned run set below, not a gate.
- A hash-moving data card invalidates hash-bound evidence (0.1.8 board G-2 row: G1 both classes, G2 Linux soak, G3 Mac soak, G4 Windows smoke, G5 update drill must be re-run on the new hash, S `didle-0.1.8-board-2026-12-10.md` lines 105 to 123). This card is one of the Group 2 rows; the group pays that bill once.
- **Earned runs needed (nights)**: BA8 estimate "3 nights" (S AUDIT table: fresh character, zero setup writes, N registered seeds, Normal, default table, `writes after start: 0`, label Earned per `docs/process/run-labels.md`, Clopper-Pearson interval, potion and chicken tallies). The Neo-like symptom check (clvl 5 never in Stony Field; Stony Field only at 7 to 8 under option B) is a free by-product of any run log: `grep "farm band" bot.log` shows `farm band stony_field` first at clvl 7 (S VET section 5). Blood Raven at clvl 7 is a player tap in the app (ADR 0036, S NEO).
- Earned evidence also needs BA4 (two-weapon kit) before Frenzy appears in a run; without BA4 the clvl 24 band is a Double Swing run and the first measured Barbarian is "Double Swing line", labelled as such.

### 4.4 Effort (agent-hours; U estimates, no historical data for a Barbarian card)

| Part | Hours | Notes |
|---|---|---|
| farmband family, 16 rows, tests (section 2, 4.2 items 1 and 2) | 3 | data plus two test tables; preflight 2 to 5 min |
| table edit and extension (3.1, 3.2) plus pinned tests | 2 | pre-check script already runs; update `guidefix_palbar_test.go` |
| profile bands (3.3) plus test | 1 | |
| hash recompute, effcfg check, `config_hash` bump with the Group 2 row | 1 | coordinator owns the bump |
| **Subtotal for this card** | **7** | one worker, offline |
| BA4 two-weapon kit (Go: gear, loot, gearcheck, `gearTiers/barbarian.json`) | 8 | separate card, prerequisite for any Frenzy evidence |
| BA3 gate row plus BA8 earned runs | 3 nights | AUDIT cost column |
| Barbarian G1 row wiring (scenario row, seeds, `andyrecert.py`) | 3 | only if the owner extends G1 to Barbarian |

## 5. Open owner and SME questions

- **D1 (SME)**: row order A or B (section 1). Needs a one-line ruling; this changes what the hero does at clvl 7 and 8.
- **D2 (owner)**: farmband family (recommended) or `levelplan` `active:true` (needs Act 2 slices, section 2).
- **D3 (SME)**: accept that Double Swing 6 by clvl 9 is illegal and the shipped clvl 6 to 11 order is already earliest.
- **D4 (SME)**: Frenzy 24 and Battle Orders 30 (this spec), or keep Battle Orders 24 and Frenzy 25 to 30. Owner direction "Frenzy from 24" favours the first.
- **D5 (owner)**: extended Frenzy by extending the default table (a, recommended) or a catalogue variant with the guide table (b, needs a B8 reorder first).
- **D6 (SME)**: stat order unchanged versus SoloPlay's sword-driven targets (recommend unchanged, no equipment decisions).
- **D7 (owner)**: does the 0.1.9 stable claim the Barbarian (needs the G1 row, section 4.3) or is it a data fix with the earned set only?
- **U checks**: does 1.14d Frenzy or Double Swing work with one weapon (AUDIT BA4, SOLO open question 1; a read or live check settles it); whether `profiles.json` joins the effective-config hash.
- Conflicts stated, not settled here: cold_plains kit 4 vs 5, stony_field exit 10 vs 12, black_marsh entry 8 vs 9, catacombs 14-19 vs 13-18, forgotten_cellars and catacombs_late entry 16 vs 15 (all in section 1).

## 6. Pre-check scripts (V run this session; scratch, not committed)

`chk.py` (B1 level points per row, B2 reqlevel, B3 prerequisites from `capabilities.json` `reqSkills`, B4 max 20, B8 `clvl >= reqLevel + n - 1`) over `rows` of the table; `pick.py` (later-row-wins `Pick` over a band list, V against `farmband.go:171`). Reproduce with a few lines of Python against `data/capabilities/capabilities.json` and the two JSON files; they are not shipped because `cmd/buildlint` is the authority and `FarmBand.Pick` is covered by the test in 4.2. The worker re-runs `cmd/buildlint` on the real edit (the script is a pre-check only: it ignores stat rows (B5) and quest-point caps).

## 7. Worker brief outline (ready to assign)

**Card `barb019` (id TASK-48000), model Sonnet, worker `d2-worker`, offline, no game, Group 2 hash row.**
- Goal: Barbarian gets its own Normal Act 1 to 2 farm schedule, a Frenzy-from-24 skill order and a Double Swing from 12 attack band, as data, plus tests on two classes.
- Read first: this spec (sections 1 to 4), `internal/plandata/farmband.go`, `farmband.json`, `build-barbarian_melee_normal30.json`, `internal/combat/classdata/profiles.json`, `internal/buildlint/lint.go`.
- Owns (proposed): `internal/plandata/farmband.json`, `internal/plandata/build-barbarian_melee_normal30.json`, `internal/plandata/farmband_test.go`, `internal/plandata/guidefix_palbar_test.go`, `internal/bot/plan_farmband_test.go`, `internal/combat/classdata/profiles.json` and its test; card file only. No `go.mod`, no `allowlist.json`, no ADR.
- Steps: (1) get the SME rulings D1, D3, D4 and owner D2, D5 (blocking, one reply each); (2) farmband family and 16 rows in the ruled order, tag `U`; (3) table rows 24 to 30 (and 31+ if D5a), run the section 6 pre-check then `go run ./cmd/buildlint --class barbarian` (0 NEW); (4) profile bands; (5) tests per 4.2 on Barbarian and Sorceress; (6) `go vet` and `go test -p 1` for the touched packages; (7) `tools/preflight-local.sh`; (8) `effcfg` hash line in the report (recomputed, not predicted).
- Acceptance: held band per clvl table equals the ruled option; Paladin and Sorceress steps byte-equal before and after; buildlint 0 NEW; pinned Barbarian tests pass; hash change noted for the Group 2 bump; result line says "offline, not verified live" with the `writes after start` field N/A.
- Out of scope (named follow-ups): BA4 two-weapon kit (prerequisite for Frenzy evidence), BA2 profile source of truth (Go), BA9 stamina potions, the special-monster Bash split, strip text for "Training to clvl 7" (NEO 4d), BA3 and BA8 Barbarian gate row and earned runs.
- Report: under 300 words, last preflight line, the held-band table.
