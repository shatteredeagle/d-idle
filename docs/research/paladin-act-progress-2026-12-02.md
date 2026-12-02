# Why the Paladin never fights Blood Raven, never reaches Andariel and stays on Minor potions (palproof1, three seeds)

Author: Claude (internal research run, card palact). Date: 2026-12-02. Docs only: no Go change, no data change, no live game; logs read-only.

Tags: V = read in a named file, log or code line; S = counted from V log lines by a throwaway script; I = my inference from V; U = unverified or from memory. Classic 1.14d, not D2R. Logs: `<lab dir>/palproof1/s11|s12|s13/*.bot.log` (the three runs of [../probes/paladin-uncheated-proof-2026-12-02.md](../probes/paladin-uncheated-proof-2026-12-02.md), bot `4c7b93c49`). Code: this branch is off `origin/main` (`d5ce212ce`), which already carries the PALROUTE data (levelplan `catacombs_late` with areas 34 and 33, `forgotten_cellars.exit` 22, belt mana from clvl 23); the logs predate it. Follows [paladin-pace-diagnosis-2026-12-02.md](paladin-pace-diagnosis-2026-12-02.md).

## Short answer

The Paladin did not skip Blood Raven, Cain, the Countess, Andariel or Act 2 because a gate said no. It never asked. The scenario that produced the three seeds (`loadout.paladin-example-fresh`) runs the goal `reach:30` with `quests.board` 1, and under that pair the only quest the bot starts by itself is the Den of Evil (an old special case in the picker). Every other quest needs a player Start tap on the quest board, and the proof run has no tap driver. Andariel and Cain are `autoStart: never` even for an opted-in player, and Andariel is held by `boss.andarielHold` 1 on top. Act 2 has no consumer in the level picker at all. So the "Act 1 only" result is a scenario-shape artefact (I, strongly supported), not evidence about how a played Paladin fares. The gates that DO fire in the logs (kit of 4 healing, no merc below clvl 15 at the tower) are game-sense with one real inefficiency (section 4).

Minor-only potions is the real Normal Act 1 stock, not a lab artefact (V repo data; section 5).

## 1. How the bot decides what to do in this run (V code)

| layer | what it does for `reach:30` | source |
|---|---|---|
| goal | `reach_level` goal, no campaign object (`c.spec.camp == nil`), so `taskStep` and the quest board loop are not entered | `internal/bot/goal.go` lines 114 to 136: `boardStep` runs only for a campaign goal or when `boardPreempts` (a player Start) holds |
| picker | `Plan.Pick` over the class steps built from `levelplan-normal.json` FARM slices only; quest slices (`den`, `blood_raven`, `find_cain`, `countess`, `tools_of_the_trade`, `andariel`) are never read | `internal/bot/plan.go` `parseLevelPlan` loops `c.Farms()` (`internal/levelplan/levelplan.go` line 64 keeps `Kind == farm`) |
| Den special case | at clvl 3 (`campaign.denMinLevelMelee`) the picker swaps in the legacy `progression-normal.json` Den row (area 8) before the class steps, `runFor` turns area 8 into the quest run `den_of_evil`, a claim trip follows | `internal/bot/goal.go` lines 1206 to 1218, `internal/bot/leveling.go` `runFor` |
| Blood Raven special case | `runFor` makes area 17 (Burial Grounds) the `blood_raven` boss run, but no paladin class step has area 17 (the v2 farm slices list areas 2, 3, 4, 9, 13, 6, 5, 7, 29, 35, 36, 24, 21 to 23, 34, 33), so the picker cannot reach it | `leveling.go` line 351; `levelplan-normal.json` classes.paladin |
| quest board | with `quests.board` 1 (the scenario sets it, and it is the default) a quest runs only after the player's Start; auto-start needs a per-quest opt-in, a SAFE readiness word, a calm bot and the countdown; `autoStart: never` rows refuse the opt-in | `docs/knobs.md` `quests.board`; `docs/questboard.md` "Auto-start and away"; `data/questboard/act1.json` |
| Act 2 | `internal/plandata/act2plan.json` has a paladin row but `LoadAct2Plan` has no caller outside tests; class steps hold Act 1 areas only | grep of `LoadAct2Plan` over `internal` and `cmd`, V |

`data/questboard/act1.json` autoStart per quest (V): `den_of_evil` allowed, `sisters_burial_grounds` (Blood Raven) allowed, `search_for_cain` never (hazard), `forgotten_tower` (Countess) allowed, `tools_of_the_trade` allowed, `sisters_to_the_slaughter` (Andariel) never (hazard), `act1_done` allowed. Act 2 chunks (`radament`, `tainted_sun`, `horadric_staff`, `arcane_sanctuary`, `summoner`) allowed, `seven_tombs` (Duriel) never. Default opt-in is off for all (docs/questboard.md).

The earlier necromancer drill reached the same conclusion for the campaign goal: "The campaign goal without the board-taps driver starts no chunk (autoStart is never), so only the Den (a goal of its own) completed" (V [../probes/necromancer-act1-drill-2026-11-22.md](../probes/necromancer-act1-drill-2026-11-22.md) section 2). The `*.earned-act2` scenarios (`amazon.earned-act2`, `druid.earned-act2`, `barbarian.earned-act2`, V `tools/provingground/scenarios/`) use `campaign:normal_act2` with `quests.board` 1 and no `driver`, so by the same mechanism they cannot start a chunk either (I; their notes say "NOT run yet").

## 2. Each quest and transition: planned? when? what blocked it? intended?

Clvl bands are from the `minute` lines; counts S, per seed (11 / 12 / 13).

| item | planned for this run? | condition in code | what the logs show | verdict |
|---|---|---|---|---|
| Den of Evil | yes, picker special case | clvl 3 melee (`campaign.denMinLevelMelee` 3), 4 healing kit | planner `den_of_evil` run at clvl 3, `Entered Den of Evil`, Corpsefire kills, `quest claimed den_of_evil` (V, one `quest claimed` line in each of the three logs) | works, as intended |
| Blood Raven (free Rogue) | NO. Not a farm slice, no Burial Grounds step, no tap | board chunk gate: clvl 8 melee (`boss.brMeleeLevel`), 4 healing, a portal, 250 gold (`internal/task/gate.go` `brFloor`, `brShort`, `brGold`); board readiness legacy floor melee 7 | zero `Blood Raven` or `blood raven:` gate lines in all three logs (V grep); `merc: none at clvl N (Paladin): act 1 rogue hire free rogue pending; no hire window reader wired, so no paid hire can happen` 120 times per run | NOT intended game-sense: a human does her at clvl 8 to 10. Scenario or plan-wiring gap |
| Cain (Search for Cain) | NO. `find_cain` is a quest slice only (never read); the board chunk chain needs five taps and `free_cain` is a hazard that never auto-starts | board legacy floor melee 11 | no Cain line in any log (V) | gap; optional in the plan's own words ("a quest stop, not kolbot's clvl 6 to 12 farm") |
| Countess (Forgotten Tower) | NO as a quest. The Cellars 1 to 4 (areas 21 to 24) ARE farmed (`clear:21..24`, 3 to 17 planner picks per seed, V), Cellar 5 (area 25) never | `route.towerMinLevel` 15 plus `route.towerMinLife`, kit 4 healing / portal / mana | `route guard: blocked tower (no merc, clvl N < 15)` 69 / 81 / 61 times at clvl up to 14; `blocked tower (3 healing potions < 4)` 97 / 103 / 107 times at clvl 15 to 19 (S) | the clvl rule is game-sense (no reward in Normal per the knob text); the potion line is the section 4 inefficiency |
| Tools of the Trade (Charsi imbue) | NO | `campaign.imbueMinLevel` 20 and `campaign.imbueNeedsMerc` 1 | `imbue quest skipped: optional (clvl N < 20)` 243 / 278 / 259 times (S) | intended; no merc so skipped either way |
| Andariel | NO, and she would be held | `boss.andarielHold` 1: `andarielHeld` makes the floor `clvl + 1` so the campaign never enters "unattended"; the same hold switches off the antidote kit (`andarielKitOn` false); Andariel is also `autoStart: never` on the board; floors if the hold were off: Paladin 16 recommended 17 without merc, 14 / 15 with (`boss.andarielMinLevel`, `boss_levels.go`) | one line `route guard: andariel floor=11 (merc=none)` at start, no `boss: held for andariel` line (V: the held line is written by the campaign task layer, which a `reach` goal never runs, I). Area 37 never entered | intended as a safety hold (ADR 0011 gate 3), but the hold's own release condition ("a throwaway fight won once") is a manual knob flip (`docs/andarielplan.md` item 7, V) and was never flipped for this scenario; the lab recalibration of 2026-11-24 proposes `boss.andarielHold` 0 and floor 11 (V [../probes/andariel-gate-recalibration-2026-11-24.md](../probes/andariel-gate-recalibration-2026-11-24.md), proposal only) |
| Act 2 transition | NO | needs Andariel dead and the `act1_done` sail chunk; the picker's class steps contain no Act 2 area, and `act2plan.json` is data only | no `Entered Lut Gholein`; area 40 to 48 never in `area summary` | gap (data has no consumer in a level goal); outside a campaign goal Act 2 cannot happen |

One more fact for the Monastery road: `route guard: blocked monastery (N healing potions < 4)` fires 131 / 147 / 137 times at clvl 10 to 19 (S), and the no-merc clvl rule only up to clvl 8 (9 lines each). So the road floor is not what closed it; the 4-potion kit was (section 4).

## 3. What would happen under a campaign goal (I, not run)

Switching the goal alone to `campaign:normal_act1` with `quests.board` 1 does not help: the board still waits for a Start (necro drill above). With `quests.board` 0 the old floor planner (`taskStep`) plays the quests by itself ("used by measured runs and gates", V `docs/knobs.md`), but no scenario in `tools/provingground/scenarios` sets `quests.board` 0 (V grep), so that path is untested on this build for a Paladin (U). The tested route to a quest in the lab is the `board-taps` driver, which taps Start and Hand in for a list of quest ids in board order (V `internal/scenario/scenario.go` `DriverBoardTaps`; `necro.act1-stage1` taps `den_of_evil,sisters_burial_grounds` on a `reach:30` goal, V `tools/provingground/scenarios/necro.json`).

## 4. The gates that did fire: game-sense, with one inefficiency

- No merc, clvl below 15: tower closed. Intended (the Cellars have no Normal reward, V knob text).
- Kit of 4 healing potions (belt plus pack) for the Monastery and the tower (`routeHealing` 4 in `internal/task/route.go`, or the supply plan's minimum when `quests.board` or `town.plan >= 2` turns the plan on: `kitPlanOn`, V `routeguard.go` line 481). Game-sense for a Barracks walk without a merc.
- The inefficiency (I from V lines): the Paladin belt is `hp hp hp mp` until clvl 23 (V `build-paladin-normal30-v2.json` `belt_mana_from_clvl` 23, PALROUTE), so an ordinary fill holds 3 healing and the gate asks 4. The shop log shows it: `shop: potion plan wantHP 0 beltHP 3 beltMP 1 packHP 0 slots 4 gold 1200` at 05:30:54 in seed 13, then `route guard: blocked monastery (3 healing potions < 4)` six seconds later, then a `kitgate-trip` (59 / 43 / 46 per run, V counts of `kitgate-trip`; the kit pass tops the pack up through `ensureKitHealing`, V `internal/town/chores.go` line 200, and the comment there names this exact 4-slot belt case). So each fill is followed by a second trip. About 100 `blocked monastery/tower (3 healing potions)` lines per seed are this, with 16k to 65k gold idle in the stash (V pace doc). It costs trips, not progress: the blocks last until the kit trip.
- Free Rogue: the log text says "no hire window reader wired, so no paid hire can happen" (V, 120 per seed). So even the paid Kashya hire is not available in this lab build; only Blood Raven's reward path gives a merc. This makes the Blood Raven gap more costly than it looks: it is the only merc source before Act 2.

## 5. Minor potions only: realistic or lab artefact?

Realistic for Normal Act 1 (V repo data, U original game).

- V `docs/sme/economy-data.md` section 1 item 3 and section 3: Akara (Normal Act 1) sells only Minor Healing (30 gold) and Minor Mana (60); Light and normal potions are Act 2 and later vendors (Lysander, Drognan, Ormus, Malah, Jamella); "A Normal Act 1 character never has anything better than Minor Healing to buy" (V D2DATA vendor Min/Max columns, the doc's own source). Light Healing 75 is "Act 2+ vendors only" (line 36).
- The shop line in the logs matches that table exactly: `healing: Minor Healing Potion/30, mana: Minor Mana Potion/60` (V, every `shop: potion stock` line, about 410 to 460 per seed). It also says `maxHPTier 4`, which is the belt plan's cap, not the stock.
- Vanilla players at clvl 15 to 20 in Normal Act 1 do not buy better potions; they use drops (Light and normal potions drop in the Catacombs, V `docs/d2d-probes.md` line 102 lists Minor and Light drops) and move to Act 2 for Lysander. That is another reason the missing Act 2 matters: the stock cannot improve inside Act 1 (I). The lab d2d reproducing the table (V `docs/d2d-fidelity.md` line 184 Minor Healing 30) means this is not a d2d shortfall. The original-game statement (Akara Normal sells Minor tier only) is from memory of the 1.1x vendor tables and agrees with the repo data; I did not re-fetch a web source (U).

## 6. Ranked fixes, with the one-seed test

All are scenario or data changes; none touches Go. Test seed 13 (best baseline, clvl 19, 0 deaths) unless stated; all tests uncheated, `writes after start: 0`. Baselines from the proof doc.

### Fix 1 (top): make the proof scenario play the quests, via the existing tap driver

Add a sibling of `loadout.paladin-example-fresh` (new id, e.g. `loadout.paladin-quests-fresh`, in `tools/provingground/scenarios/loadout.json`, a scenario file, not a plan table) with `trigger.driver: "board-taps"` and `trigger.tap_quest: "den_of_evil,sisters_burial_grounds"`, goals `reach:30`, knobs `quests.board` 1, `resource.pointsDecisions` 1 (as the base row), same loadout and asserts minus the late-skill REDs. This is the necromancer stage-1 shape that is already GREEN (V `necro.act1-stage1`), only from a fresh clvl 1 hero instead of a clvl 16 fixture (the fixture note says clvl 14 hero left for the Monastery while the chunk waited; a fresh hero meets clvl 8 at about minute 80 to 135, V proof doc first-minute table, so the chunk is offered while the hero is still in Cold Plains and Stony Field).
- Why top: it adds the free Rogue at clvl 8 to 10, which is the single missing item for every later gate (merc rows: Monastery floor with a merc 10 instead of a thick kit; Andariel 14 / 15 instead of 16 / 17; the no-merc add of 2 clvl for the Cellars; Minor-potion dependence unchanged but damage taken lower, I), with the lowest variance of the candidates: the Blood Raven floor 8 equals the journey floor (V plan `why` for the slice) and the gate is 4 healing, a portal, 250 gold (V `gate.go`).
- Test: seed 13, budget 1200 virtual minutes. Flip to GREEN for the item: `quest claimed sisters_burial_grounds` (or quest record 2 bit 0 via a `quest_bits` assert, V docs/forkcheats.md per the necro scenario) before clvl 12; `merc:` lines no longer read `none` after it; deaths at most 1; and the clvl-by-minute curve is at or above the baseline row (clvl 12 at 240, clvl 16 at 553). If the Rogue dies repeatedly the hold-rule for revive (`docs/research/merc-revive-economics-2026-12-02.md`) matters; the stash gold of 16k to 65k covers it.

### Fix 2: extend the tap list to Countess optional and the act hand-off, not Cain

Only after Fix 1 shows a living Rogue: add `forgotten_tower` (Countess, allowed, boss risk, melee legacy floor 13) and nothing hazardous. Cain stays out: `search_for_cain` is `autoStart: never` and its `free_cain` chunk is flagged hazard with a live drill still open (V `docs/questboard.md` section list item 1). Expected gain is small in Normal (no reward per `route.towerMinLevel` text); do it only if the plan wants the rune drop. Test: seed 12 (worst Monastery history) to check that the extra Cellar walk does not reproduce the 263-minute Cloister stall; flip: `Entered Tower Cellar 5` and no more than 1 death.

### Fix 3: Andariel and Act 2 as a separate attended-style scenario with the hold lifted

Scenario `loadout.paladin-act1-andariel`, `trigger.knobs`: `boss.andarielHold` 0 (the knob's own text says "Set 0 after that win"; the lab recalibration proposes it, V), `quests.board` 1, driver `board-taps` with `tap_quest` list ending `sisters_to_the_slaughter,act1_done` (the two never-auto rows need a player tap, the driver is the player). Keep the class floors (16 / 17 without a merc, 14 / 15 with, V `boss_levels.go`); do not lower `boss.andarielMinLevel` to the 11 of the 2026-11-24 proposal in the same run, because that proposal is "nothing applied" and the Paladin proof is the evidence it lacks. Start the hero from the Fix 1 end state: it needs a fixture (CHEATED) because 1200 virtual minutes will not both play the early game and reach clvl 14 to 15 plus Andariel, so tag the run MECHANICS ONLY (provenance rule). Test: one seed, fixture clvl 15 with merc (CHEATED), expect `Entered Catacombs Level 4`, a `quest_bits record 6 set 2` (Andariel dead, V necro scenario assert) and no death; a failure is a finding about the fight, not about pace. This is the high-variance step the diagnosis fears; it is isolated on purpose.

### Fix 4: close the 3-versus-4 healing mismatch (data or one knob)

Options ranked by risk: (a) in the Paladin plan table keep the belt `hp hp hp hp` until `belt_mana_from_clvl` 23 and carry the 2 mana potions the kit asks of casters in the pack (the Paladin is not mana-bound before the Hammer: mana potions drunk 147 to 175 per run against 641 to 722 healing, V pace doc). The exact data key is not `belt_mana_from_clvl` (that one only sets the late mana split, V `manaheavy.go`); the change belongs to the class plan of `internal/resource` (`PlanFor`), which is code, so this one needs a coordinator decision (U which file). (b) Leave it: the cost is the 43 to 59 extra kit trips and a quarter of the "blocked" lines, not a stall (section 4). Test: seed 13, count `kitgate-trip` (baseline 46) and `route guard: blocked monastery (3 healing potions < 4)` (baseline 137): at least halved, no rise in `heal below the resume line` trips (baseline 64 to 77), same clvl curve.

### Not recommended

- Raising `boss.andarielMinLevel` or the Barracks floors: nothing here was blocked by them.
- Counting Act 2 via a new picker row before Fix 3 shows she dies: Act 2 data has no consumer, so wiring it is a Go change with its own review, and reaching Lut Gholein before Andariel is impossible.
- Reading the 1200-minute REDs as a Paladin weakness: the three seeds measure a hero that was never given the quest chain (section 1).

## 7. What I could not establish

- Whether a `reach:30` goal ever emits `boss: held for andariel` (I: no, that text is produced by the campaign task layer; not traced to the last call).
- What `board-taps` does when an offered chunk is refused by the readiness word at the hero's level (necro doc: the tapper idled when a chunk sat in `awaiting_handin`, V `docs/probes/mercbr-2026-11-21.md`); the Fix 1 test would show it.
- Whether `quests.board` 0 with `campaign:normal_act1` plays Blood Raven for a Paladin today (U, no scenario).
- The Act 2 picker wiring: `r.cfg.Acts` and the class-step fallback were read, but no run exists where a Paladin level goal crosses the boat.
