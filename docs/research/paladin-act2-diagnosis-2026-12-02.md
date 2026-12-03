# Why the uncheated Paladin stays in Act 1 and sits on 99k-161k gold (palproof5 quests-long, two seeds)

Author: Claude (internal research run, branch agent/palact2). Date: 2026-12-02. Docs only: no Go, no data change, no live game. No backlog card exists for this brief (task named none); the file is outside any `owns:` and needs a card or coordinator OK before merge.

Tags: VERIFIED (how) or UNVERIFIED. Classic 1.14d, not D2R. Inputs: [paladin-quests-long-2026-12-02.md](../probes/paladin-quests-long-2026-12-02.md) and [paladin-act-progress-2026-12-02.md](paladin-act-progress-2026-12-02.md) (both read from branch `agent/palproof5`, not yet on main), the seed 13 bot log `d2d-lab/palproof5/s13/*.bot.log` on the worker host (read-only grep), and this tree at `4c7b93c49`.

## Short answer

1. Act 1 only is not one gate, it is four missing links in a row, none a bug: (a) the row taps only `den_of_evil,sisters_burial_grounds`, so Andariel and the sail are never started; (b) both are `autoStart: never`/player-tap quests and `boss.andarielHold` is 1; (c) `Config.Acts` defaults to `[1]`; (d) the level plan has no Act 2 step to pick even once the hero stands in Act 2. Until (a) to (d) are all changed, nothing moves the hero east.
2. Gold sits unspent because nothing is allowed or able to spend it: gear buying is off (player policy), the only potion the Act 1 vendor sells is Minor, and the belt plan caps at 4 Minor. The 161k is not a bug, it is the missing sink.
3. The hero is also naked-ish at clvl 23 (empty torso slot), which makes the Andariel floor on level alone optimistic.

## 1. Why the plan never leaves Act 1

| link | evidence | tag |
|---|---|---|
| Scenario taps only Den and Blood Raven: `"tap_quest": "den_of_evil,sisters_burial_grounds"` | row `loadout.paladin-quests-long-fresh`, `git show agent/palproof5:tools/provingground/scenarios/loadout.json` | VERIFIED (read) |
| Goal is `reach:30`, a level goal with no campaign object, so the quest-chain code is not entered; quests start only through the board | `internal/bot/goal.go` lines 114-136 per the earlier doc, not re-read here | UNVERIFIED (second hand, earlier doc read it) |
| The level picker reads FARM slices only; paladin farm areas end at Catacombs 35/36 and Cellars 21-24 (`catacombs_late` exit 24); quest slices (`andariel`, `act1_done`) are never picked | `internal/plandata/levelplan-normal.json` classes.paladin (slices listed with python); `internal/bot/plan.go:559-571` `eligible` | VERIFIED (read) |
| Last log position at clvl 23 is area 35, "Walking to Catacombs Level 3" | s13 log, final `minute` line | VERIFIED (log) |
| Picker drops any step whose act is not allowed: `if o.Acts != nil && !o.Acts[p.Act(s.Area)] { continue }` | `internal/bot/plan.go:567` | VERIFIED (read) |
| `Config.Acts` defaults to `[1]` ("Act changes need quests, which the bot cannot do yet") | `internal/bot/config.go:24-26,100-102` | VERIFIED (read) |
| `allowedActs` always adds the act the hero currently stands in, and drops earlier acts (boat is one-way) | `internal/bot/goal.go:876-894` | VERIFIED (read) |
| Act 2 plan data has a paladin row (Dry Hills 15-20, Duriel floor 24 melee) but `LoadAct2Plan` has no caller outside tests | `internal/plandata/act2plan.go:62`; `grep -rn LoadAct2Plan --include=*.go` shows only the definition outside `_test` | VERIFIED (grep) |
| Andariel: `boss.andarielHold` default 1; Andariel is `autoStart: never` on the board; floors 16/17 no merc, 14/15 with | `internal/env/tuning_boss.go:48`; `data/questboard/act1.json`, `internal/bot/boss_levels.go` (earlier doc) | VERIFIED for the knob (grep), UNVERIFIED for the rest (second hand) |
| Log shows only `route guard: andariel floor=10/11` lines, never an Andariel attempt or `Entered Lut Gholein` | s13 log grep (`andariel`, `campaign`, `act` msgs: 23+22 guard lines, 0 others) | VERIFIED (log) |

Reading: clvl 23 is above the Andariel floors (17), so the floor is not what holds the hero; no one ever asks. The earlier doc's "scenario-shape artefact" conclusion stands and now also covers the quests row.

## 2. Why 99k-161k gold stays unspent while the belt holds 4 Minor Healing

- Equipment is player-only in this run. The log says `gear advice ... "The bot never changes equipment: equip upgrades yourself"`, hints at the end: `Leather Armor: fills your empty torso slot`; there is no `gear shop`/`gear gate` line in either seed's log (count 0, VERIFIED log). The rule is `resource.gearDecisions` 0 (default): `docs/gear-policy.md` ("buying equipment belongs to the player"), `internal/resource/tuning.go:120`. `cmd/d2bot/gearpolicy.go` flips it to 1 only when `D2BOT_RUN` is set or `D2BOT_GEAR=bot`; the palproof5 log shows the player prompt, so the flip did not happen in this run (VERIFIED log; why the env was unset is UNVERIFIED). Only the amazon-assassin rows set `resource.gearDecisions` in a scenario (grep).
- The gear shop has a budget rule when on: `(gold - GearReserve) * GearBudgetPct / 100` once gold >= `GearMinGold` (`internal/bot/leveling.go:121-152`), minus the kit reserve (`internal/leveler/shop.go:110-117`). It would use the gold (VERIFIED read; behaviour live UNVERIFIED).
- Potions: purchases in s13 are 1255 Minor Healing, 171 Minor Mana, 442 TP scrolls, 2 antidotes (`shop: bought` tally, VERIFIED log). The Act 1 vendor stock is Minor only (`docs/sme/economy-data.md` per the earlier doc, UNVERIFIED here), and the belt plan caps at tier 4 from clvl 13, so a better potion is never refused, it is not offered. Belt columns `hp hp hp mp` until clvl 23 (`build-paladin-normal30-v2.json belt_mana_from_clvl`) leave 3 healing against the kit's 4: the quest board refused Blood Raven for `3 healing potions < 4` (log line). Better potions need Act 2 (Lysander, Jamella; D2 1.14d vendor tables, UNVERIFIED from memory).
- Gold does move for revives: `merc: revived price=3630 level=22` and `withdrew gold for the kit/merc/revive` lines (VERIFIED log). Total spend is small against 161k stash.
- Gold is therefore capped by two missing sinks: gear (policy) and Act 2 potions (no Act 2). Raising potion tier inside Act 1 is impossible.

## 3. Smallest data-first changes (builds are data, no class literals)

Ordered by what can be done without Go. Each is a scenario or data row; nothing names a class in Go.

1. Scenario only: add `"resource.gearDecisions": 1` to the knobs of a sibling row `loadout.paladin-quests-gear-fresh`. Expected: `gear shop` lines, torso/helm filled, merc kit; test is a log count. Smallest change, and it removes the naked hero before the boss.
2. Scenario only: lift the hold and extend the tap list on a separate row `loadout.paladin-act1-andariel` (no budget change): `"boss.andarielHold": 0`, `tap_quest` `den_of_evil,sisters_burial_grounds,sisters_to_the_slaughter,act1_done`. These are player taps, which the driver models (`internal/scenario/scenario.go` `DriverBoardTaps`). Keep `boss.andarielMinLevel` at the class row. Risk: the throwaway-fight gate (ADR 0011 gate 3) was never won; this row is the evidence. Hero start: fresh, not a fixture, so uncheated (only reaches Andariel at about clvl 16-17, around minute 1100-1600 on this pace, UNVERIFIED).
3. Data plus a small consumer (needs a coordinator card, not data-only): Act 2 steps for the picker. `act2plan.json` already holds Dry Hills/Rocky Waste for the paladin (`classes.paladin.slices`), but `internal/levelplan` has no Act 2 AREAMON rows (`act2plan.json` "note" field, VERIFIED read) and the loader has no caller. Smallest honest path: a levelplan-normal paladin tail slice set for areas 41/42 (Act 2 areas appear to be loadable, UNVERIFIED), `Config.Acts` `[1,2]` set through a scenario or `d2bot` config, and no Go change if `levelplan` accepts Act 2 area ids (UNVERIFIED; if it does not, one Go loader change). After the sail the picker's act rule already admits the current act (`goal.go:876`), so `Acts` may not even be needed.
4. Not recommended: lowering `boss.andarielMinLevel` (clvl 23 is far over it) or raising belt tiers (stock-limited).

## 4. Test plan

Offline (the small host, `-p 1`): extend `internal/plandata` tests with a paladin Act 2 slice consistency check next to `act2plan_test.go`; a table test over two classes (Paladin and one other) that `eligible` returns an Act 2 step once `Acts[2]` is true and the player stands in Act 2 (pattern in `internal/bot/planner_test.go`; expect `plan.go:567` to be the filter under test). A scenario-validation test over the new rows via `go run ./cmd/d2scenario` (command in `docs/` UNVERIFIED).

Live (Proving Ground, nightly window only, hidden instance, `writes after start: 0`):

| row | change vs `loadout.paladin-quests-long-fresh` | seeds | budget | green when |
|---|---|---|---|---|
| `loadout.paladin-quests-gear-fresh` | `resource.gearDecisions` 1 | 13, 11 | 1200 virtual min | `gear shop` lines > 0, no empty body slot at clvl 15, deaths <= 1, clvl curve not below the baseline (clvl 20 by min 910) |
| `loadout.paladin-act1-andariel` | hold 0, tap list to `act1_done` | 13 | 3000 | `quest board: handed in sisters_to_the_slaughter/andariel` and `Entered Lut Gholein` in the log, no more than 1 death |
| `loadout.paladin-act2-slices` (after item 3) | Act 2 slices, `Acts` `[1,2]` | 13 | 3000 | area 41/42 in `area summary`, potion tier above Minor in a `shop: potion stock` line |

Order: gear row first (cheapest, independent), then Andariel row, then Act 2.

## 5. Open questions

- Why the Proving Ground run does not set `D2BOT_RUN`, so `withGearPolicy` stays off (UNVERIFIED; might be intended to measure the player policy).
- Whether levelplan accepts Act 2 area ids without Go (UNVERIFIED, one grep of `internal/levelplan` away).
- Whether the board's `act1_done` chunk is reachable by tap from a clvl-17 hero without a living merc (the previous doc says a `merc dead` reduces the floor by one, VERIFIED only for the floor numbers).
