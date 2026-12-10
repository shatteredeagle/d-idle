# Past clvl 30: who spends skill and stat points in a campaign, and the minimal continuation (2026-12-10)

> status: research answer for the campaign-readiness finding "levels past 30" (docs/research/campaign-readiness-a2-a5-2026-12-10.md, branch agent/campready, item 5). Docs only, nothing run live. Tags: V = read in code or data at the cited line, or run (stated), U = unverified or inferred.

Acts 3 to 5 on Normal are played at clvl 30 to 45. The question: what spends points there, from which table, and is banking a problem.

## 1. Answer in one page

1. **Two allocators exist; in a hero with the Points desk running only the desk spends.** The leveler's own path (`internal/leveler`, table from `SelectBuild`) is closed while the desk holds a lock: `r.SetPointsGate(... && !d.Locked())` (V `cmd/d2bot/pointswire.go:189`). The desk locks the class default plan on its first 3 s tick for any hero with no plan, whatever the points: `AutoAllocOnce` calls `adoptDefault` before it looks at points (V `internal/points/autoalloc.go:369-373`, `274-302`), and `runAutoAlloc` is started unconditionally (V `pointswire.go:191`). So in the app (preset `resource.pointsDecisions` 1, V `internal/apppreset/apppreset.go:44`) and in the lab alike, a hero that nobody gave a plan follows the **catalogue class default**, not `freshBuild`.
2. **The catalogue class default is not the table the leveler calls default for the Sorceress.** `classDefaultPlan` returns the `defaultVariant` of the build marked `classDefault` (V `cmd/d2bot/autoallocwire.go:209-218`). Paladin: `paladin_hammerdin`, default `paladin-normal30-v2` (V `build-catalog.json:338-339`, `:410-420`); this equals `freshBuild["paladin"]` (V `internal/leveler/build.go:306`). Sorceress: `sorceress_blizzard`, default **`sorceress_normal30`** (the cold table, Charged Bolt then Blizzard; V `build-catalog.json:503-504`, `:567`), while `freshBuild["sorceress"]` is `sorceress_normal30_atk` (Fire Ball; V `build.go:299,306`) and that table is in the catalogue's `uncovered` list (V `build-catalog.json:2106`). So the Sorceress default is split three ways (catalogue: cold; leveler fresh: Fire Ball; legacy `DefaultBuildName`: `fallback`, V `build.go:361-364`). Which one a given app hero actually ends up on is decided by who gets there first; by code reading the desk lock comes at the first tick (item 1), so the desk plan is the cold table (U: not run; no test builds the app wiring end to end for the Sorceress, `TestDefaultPlanTwoClasses` uses fake table names, V `autoalloc_test.go:512-523`).
3. **Past clvl 30 both default classes keep spending** (this corrects the campready doc, which inferred the Paladin handoff was unsupported from `proven.json`; that file is not the test):
   - The handoff follows the next later table of the same catalogue build whose build tier is `supported` (V `internal/points/plan.go:44-60`). The build tier comes from `allocWire.builds`: a table is experimental only if it is flagged `unproven` or contains an **attack/summon skill whose capability tier is unsupported** (driver none); every other skill, experimental included, leaves it supported (V `cmd/d2bot/autoallocwire.go:62-66`, `97-112`; `internal/delivery/delivery.go:212-224`).
   - V run (on the worker host, throwaway test in `cmd/d2bot`, deleted, `nice -n 19 go test ./cmd/d2bot -run TestZZTiers`): `paladin_hammerdin_endgame90` tier=supported (its only unsupported skill is Charge, a blocked movement row, not an attack), `sorceress_blizzard_endgame90` tier=supported (Telekinesis unsupported, not an attack), `paladin-normal30-v2` and `sorceress_normal30` supported. Also `sorceress_normal30_atk` supported (Fire Ball is experimental, not unsupported).
   - So **Paladin default `paladin-normal30-v2` hands off to `paladin_hammerdin_endgame90` at clvl 30** (`fromLevel 30`, V `build-catalog.json:421-424`) and **the catalogue-default Sorceress `sorceress_normal30` hands off to `sorceress_blizzard_endgame90`** (`fromLevel 30`, V `:580-583`). Neither banks. Trace line: `auto-alloc: handoff normal30 -> endgame90 at clvl N` (V `autoalloc.go:507-508`).
4. **The one real gap: a Sorceress locked on `sorceress_normal30_atk`** (Fire Ball) belongs to no build, `catalogBuild` returns nil and `handoff` returns the same table (V `plan.go:62-72`, `autoalloc.go:477-483`); its 29 rows end at clvl 30 (V data), `Next` returns no steps, and every point from clvl 31 banks. That hero exists when a Fire Ball plan is locked by name (lab scenarios, the leveler path when the desk is not locked) or the `freshBuild` table is kept by an existing save (U which of these an app hero hits). The Points page then says "This build has no plan past level 30, so new points are not spent by the bot" (V `plan.go:129-130`).

## 2. How a point is spent past clvl 30 (code path)

| Step | Where | Tag |
|---|---|---|
| 3 s tick | `runAutoAlloc` -> `Desk.AutoAllocOnce` (`cmd/d2bot/autoallocwire.go:225-239`) | V |
| No lock -> class default lock, `source: "default"` | `adoptDefault`, `store.LockDefault` (`autoalloc.go:274-302`, `store.go:257`) | V |
| Paused by player -> nothing, points bank | `AutoOn` (`autoalloc.go:377-380`) | V |
| Not calm / no verb -> wait | `precheck`, `Busy: r.FightOn` (`pointswire.go`) | V |
| Pick table | `tableOf`, then `handoff` when no respec target is active (`autoalloc.go:391-394`, `474-495`) | V |
| Steps | `allocWire.next`: `leveler.Build.PlanWhy` (rows up to clvl, minus owned), skills before stats (`autoallocwire.go:119-141`) | V |
| Spend | `SpendStat` / `SpendSkill`; a skill the hero cannot use is held with a reason, the loop goes on to the next step (`autoalloc.go:397-436`) | V |
| Retry codes | `busy`, `no_verb`, `verb_failed`, `not_taken`, `read_failed`: return, try again next tick; the loop does not skip to a later step (`autoalloc.go:402,426`) | V |

**Not the allocator:** the `legit` package is an audit of a finished hero (experience, stat and skill budgets, quest consistency); it never spends or gates a point (V `internal/legit/legit.go:1-8`). The respec path (`respec.planSwitch`) is a player order (POST /api/respec) that clears the stored plan and re-spends; it is not how points get spent in a campaign (V `switch.go:114`).

**`respec.planSwitch` dark or on: both are true, for different modes.** The ledger row says `status: dark` because the lab default is 0 (V `data/darklaunch/respec.planSwitch.json`, `internal/env/tuning_respec.go:37`); the app preset sets 1 (V `apppreset.go:38`), recorded as DECIDED 2026-12-08 in the row's own `enable_criteria`. The row's `status` field describes the lab default only, so it reads stale for the app. Fix is a wording change in that row (owner: coordinator), not a behaviour fix. Irrelevant to points past 30 except that a switch re-spends from the stored plan (and clears the handoff, V `autoalloc.go` doc line 15).

**Agency and banking.** Points are not a player-owned action in the app: the preset comment says "Points come from the plan table or the class default plan, always (ADR 0036 item 1; Auto-spend is the player's switch)" (V `apppreset.go:42`). The player only owns the pause switch (V `docs/autoalloc.md`: banked points are spent when Auto-spend is turned back on, "resume spends from where the build stopped"). There is no later automatic trigger for points banked by a table with no later rows: they wait for a plan change by the player (respec) or a table extension in a later release.

## 3. The tables a hero follows at clvl 31 to 45

Computed from the table files and the capability `reqLevel`s (V, script over `internal/plandata/build-*.json`; skill cap = `clvl - reqLevel + 1`, the rule D71 reports game.exe enforces; D71 itself is cited by campready, not re-read here):

| Table | Rows | Skill pts by clvl 30 / 45 | Breaks the skill cap? |
|---|---|---|---|
| `paladin-normal30-v2` | 29 (clvl 2..30) | 33 / n.a. | No |
| `paladin_hammerdin_endgame90` | 89 | 33 / 50 (Blessed Hammer 20, Vigor 5, Concentration 16 at 45) | Yes: Blessed Hammer from clvl 18 (11 held, cap 1); at clvl 31..36 it still wants more than the cap |
| `sorceress_normal30` (cold) | 29 | 33 | not listed here (campready: not on the 12-table list) |
| `sorceress_blizzard_endgame90` | 89 | 33 / 50 (Ice Blast 12, Glacial Spike 6, Blizzard 20 at 45) | No violation at 31..45 |
| `sorceress_normal30_atk` (Fire Ball) | 29 | 33 | Yes at clvl 20 (Fire Ball 10, cap 9; matches campready); no rows past 30 |

Notes:
- The comment in `internal/points/legal.go:117-119` says d2d and game.exe do not enforce the cap and only the table checker uses it. campready cites D71 (V run, 2,169 cases) that game.exe does refuse. That comment is stale or the two disagree; not re-measured here. If D71 is right, the desk's legality check does not model the cap (it uses `skilltree.CanAdd`, `legal.go:76-77`) and a refused point returns a retry code (`not_taken`), so the allocator would retry the same capped step every tick and hold later steps. For the Paladin this matters at clvl 31..36 (Blessed Hammer wants 20, the cap grows one per level; the hero arrives from `-v2` with Blessed Hammer 13 at clvl 30, which is exactly the cap, so it buys one per level and does not stall: U arithmetic, not run).
- A Paladin carries sunk points from the 30-level table that the endgame table does not list (Holy Fire 4, Zeal 4, Sacrifice 1, Might 7 against endgame Might 1, V count above). The planner subtracts owned from the table (`PlanWhy`), so these are not respeced; the endgame table's 50-point plan is reached later or not fully (U, not measured). That is a power question, not a banking one.
- Charge (in the endgame table) is blocked, driver none (V `capabilities.json:928-934`): it is a non-attack, so the desk may spend a point on it (it is "unsupported" tier but not an attack, V `legal.go:100-108`). U whether that is wanted.

## 4. What a hero at clvl 31 to 45 looks like

- **Default Paladin**: points keep flowing (the handoff fires), Blessed Hammer/Vigor/Concentration per the endgame table, 5 stat points per level to Strength/Vitality by row; Andariel to Baal on Normal are playable by points terms. The profile at that level is the hammerdin band (`paladin_hammerdin_endgame90` is in `hotkeydrift_test.go:22`). Power vs Mephisto/Diablo/Baal is a gate question for the campaign cards, not a banking one (U).
- **Default Sorceress via the desk**: cold plan -> Blizzard endgame; points flow. But the combat profile follows `planForClass`/`SelectBuild`, which for a hero at clvl > 1 with Charged Bolt points returns the legacy `fallback` or, with no legacy skill, the Fire Ball table (V `build.go:326-359`, `class.go:25-60`). The Blizzard-spending desk and a Fire Ball or Lightning combat profile can disagree (U: no run). That mismatch is worse for play than banking and is a separate decision (C32 in the campready board).
- **Fire Ball-locked Sorceress**: from clvl 31 she banks 1 skill and 5 stat points per level. By clvl 45 that is 15 skill points (about a quarter of the build) and 75 stat points unspent: Vitality is the survival stat, so about 15 levels of missing life against Act 4/5 packs. Banking is not acceptable there for Mephisto, Diablo and Baal (the Normal gates assume an investing hero; U effect size, no run).

## 5. Minimal change

Option A, data only (recommended for the Fire Ball hero): append rows clvl 31..45 to `internal/plandata/build-sorceress_normal30_atk.json` (and, optional, `paladin-normal30-v2` is not needed, it already hands off). Rows: Vitality batch of 5 per level as in the table's tail (V rows 20..30 are all Vitality 5), skills Fire Ball to the cap, then Fire Mastery, then Warmth or Meteor per the SME, one point per level so no row breaks the cap (`clvl - 18 + 1` for Fire Ball at reqLevel 18, but only if C22 first fixes the existing clvl 20 break, otherwise the table keeps breaking). Row content is a class-plan decision for d2-sme (U: not designed here). Cost: no Go change.

Option B, ownership: give `sorceress_normal30_atk` an owner so `catalogBuild` finds a build and a continuation can be listed: add it as a variant of `sorceress_fire` (removing its `uncovered` row) plus a `fromLevel 30` variant whose table is a Fire Ball endgame table. That needs a new table file anyway (no `sorceress_fire_endgame90` exists, V `ls internal/plandata`); more files, same authoring cost, and the `uncovered` rule in `catalog_test.go:26` accepts either. Option A is smaller and keeps the default hero unchanged below 31.

Option C, no table: make the Sorceress catalogue default the Fire Ball table (resolve the C32 mismatch the other way, via `classDefault`), so the default cold Blizzard plan is no longer the desk default. Not minimal and changes the combat choice for every new Sorceress; leave to the owner.

Config hash: **yes, it moves.** `tablesHash` hashes the name, length and bytes of every file under `plandata.FS` (V `internal/effcfg/effcfg.go:375-400`), so any edit to a `build-*.json` or `build-catalog.json` changes `plan.tables_hash` and the effective config hash. It therefore belongs in the same release group as the skill-cap reorder (C22: reordering rows of the same family of tables), 0.1.9 Group 2, not in 0.1.8 (owner decision "0.1.8 = Group 1, hash `bfaf8094fdc6` unchanged", as cited by campready; S). Changing only the `status` wording of `data/darklaunch/respec.planSwitch.json` is outside plandata and does not move that hash (U: not run).

## 6. Gates and snapshots touched by Option A

Found by grep of `sorceress_normal30_atk` (V; not run):
- `internal/combat/testdata/tablerotations.golden.txt` (snapshot of table rotations; row additions past 30 may add lines).
- `internal/plandata/consistency_test.go` with `data/build-cap-ratchet.json` (a new row that breaks the cap fails unless listed; Fire Ball's existing clvl 20 break is already ratcheted, V `consistency_test.go:18-25`).
- `internal/leveler/builddrift_test.go` (`TestEveryTableStaysOnItsRows`), `internal/buildfile/sorcatk_test.go`, `cmd/d2bot/sorcready_test.go`, `cmd/d2bot/class_test.go` (table-level assertions).
- `internal/plandata/levelplan-normal.json`, `actgates.json`, `act2plan.json` (these name the table for Act windows; no change needed, past-30 rows do not alter them).
- `tools/provingground/scenarios/loadout-atk.json` (Proving Ground golden setup files if a scenario sets clvl over 30; U).
- The effective config hash and any recorded `tables_hash` in run records (all runs after the change carry a new hash).

## 7. Open

1. Which table the app Sorceress really follows end to end (the desk default is cold Blizzard by reading; a Fire Ball plan is the owner's declared default). One headless check: build the app wiring with a Sorceress and read the stored `<hero>.points.json`.
2. D71 versus the `legal.go` comment on the cap: whether the desk stalls on a capped step; a `Held` entry or retry loop has no test.
3. Row content for clvl 31..45 of the Fire Ball table (d2-sme).
4. The `respec.planSwitch` ledger row wording (coordinator).
