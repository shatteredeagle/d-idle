# Review of agent/palact2data (Act 2 areaxp rows, Paladin Act 2 slices, trigger.acts, plan-step rules)

Card fablerev3, 2026-12-03. Reviewed: branch `agent/palact2data` at `bc8df474a`, own commits `4ed91b2fe`, `0a1a93d2e`,
`a9b055841`, `ef46342ec`, `7d8a2f255` (the rest of the diff against main is the merged `agent/palact2rows` family and was
not reviewed). Read-only: no product code changed. Paths and lines are of the branch tip.

Tags: CONFIRMED (a test or a probe run on the branch), PLAUSIBLE (read in the code, not run), S (game knowledge, not
checked against the install). Severity: important or nit.

## What was run

- Worker host, nice 19, clean branch tip: `go test ./internal/bot ./internal/scenario ./cmd/d2scenario ./internal/levelplan
  ./internal/plandata ./tools/...`: all ok, exit 0 (internal/bot 234 s).
- Three throwaway probe tests in a detached scratch worktree of the branch tip (per package, `-p 1`, deleted after; the
  scratch worktree is removed). They used the existing rig (`newRig`) and `LoadPlan("")`:
  1. `starveStep` for a hero with no portal scroll, Paladin and Sorceress, clvl 12 to 24, Act 1, with `resource.go:246`
     as on the branch and with the old `r.d.Plan.Steps[diff]` loop.
  2. `Plan.Pick` with `Acts {1,2}`, Paladin, clvl 16 to 30, each Act 2 pick excluded in turn (what the unreachable skip
     does), counting Act 2 picks before the first Act 1 pick.
  3. A Paladin standing in the Act 2 town with no portal scroll, with 4 and with 0 healing potions: `firstFieldArea`,
     `starveStep`, `kitFloorWhy`, and the pick with the default `Acts`.
- Not run: any live game, the scenario row, whole-repo vet.

## Findings, most severe first

### 1. important, CONFIRMED (picker) / PLAUSIBLE (restart): Acts [1,2] with the hero still in Act 1 picks Act 2 areas it cannot reach; from clvl 24 a leveling slice ends with no target

`allowedActs` (internal/bot/goal.go:876-892) admits every configured act at or after the hero's act, with no check that
the act is open. With `trigger.acts [1,2]` and a hero in the Rogue Encampment, `Pick` returns Dry Hills from clvl 16
(the new test asserts exactly that, internal/bot/levelplanact2_test.go:35), Andariel alive or not. The leveling slice
then asks `unreachable`, bans the area for `bot.navSkipSec` (150) and picks again, at most 8 times
(internal/bot/task.go:1181-1203).

Probe 2: Act 2 picks before the first Act 1 pick, with a merc: clvl 16: 2, 17-18: 3, 19-20: 4, 21: 6, 22-23: 7,
24 to 30: 14. Without a merc: 7 at 24-25, 14 from 26. So from clvl 24 (26 without a merc) the 8 tries are all Act 2,
the slice has no target and falls to `freshGameToLevel` (task.go:1202): a new game when anything is cleared or dry, else a
"no area" planning fault. The bans end after 150 s and the same thing repeats.

Scenario: row `loadout.paladin-act2-slices`, fresh Paladin, `boss.andarielHold 0`. The Andariel fight is the untested
throwaway-fight gate. If it is lost or held back while the hero levels on (palproof5 reached clvl 23 inside Act 1), the
hero passes clvl 24 in Act 1 and the row measures a restart loop, not the plan. Below 24 the cost is 2 to 7 warn lines and
bans every 150 s. Before this branch the Paladin had no Act 2 step, so `Acts [1,2]` was harmless for it; the Sorceress
progression rows have at most 5 Act 2 areas in a window.

Recommendation: do not offer an act the hero has not opened (filter `allowedActs` by the highest act reached, or by the
Act 2 town waypoint), and make the test pass the acts `allowedActs` would return. Until then the row should not count
toward a verdict when the log has no `Entered Lut Gholein`.

### 2. important, CONFIRMED: in Act 2 the kit floor and the no-portal floor point a Paladin at Sewers Level 2, which is not in its plan

`fieldsOfAct` (internal/bot/povertyfarm.go:124-143) and `starveStepEx` (internal/bot/resource.go:195-219) still read
only the progression rows. Their first Act 2 non-town row is Sewers Level 2 (area 48), which the branch's own doc leaves
out of the Paladin plan ("XP or danger"). Probe 3, Paladin in Lut Gholein, clvl 17, 20, 24:

- no portal scroll, 4 potions: `firstFieldArea` 48, `starveStep` returns 48;
- no portal scroll, 0 potions: `kitFloorWhy` refuses 41, 42, 43, 44, 65 and 72 with "the first field only (area 48)".

So the two rules this branch touched now see the class plan, but the rule next to them does not, and a Paladin under
the kit floor (fewer than 4 healing potions, which the palproof5 log shows happens with the 3-healing belt) is refused
every area of its own plan and told to farm an area the plan never picks. With gold the next town visit ends it; a poor
hero stays refused. This was latent before (no Paladin in Act 2); the branch makes it reachable, also with the default
`Acts` (finding 4).

Recommendation: `fieldsOfAct` and `starveStepEx` take the first field from the hero's own steps (`stepsFor(diff, class)`),
with a test for a Paladin and a Sorceress standing in Act 2. Same branch or a follow-up card before the row is run.

### 3. important, PLAUSIBLE (S for the game facts): `tal_rasha_tombs` cannot be reached with what the row does, and it is the pick for clvl 24 to 30

internal/plandata/levelplan-normal.json:34 lists areas 66 to 72 with `via_wp 46` (Canyon of the Magi). That waypoint
needs the Arcane Sanctuary and the Summoner (S); the plan leaves the Arcane Sanctuary out and the row taps only up to
`act1_done`. `via_wp` is not carried into `Step` (internal/bot/plan.go:350), so nothing gates the slice but
`unreachable`. In Act 2 at clvl 24 or more each slice start spends 7 of its 8 tries banning the seven tombs before it
gets Ancient Tunnels (65); when 65 is cleared the eighth try is Claw Viper Temple 2, and one more unreachable area gives
the no-target path of finding 1. The test asserts 72 at clvl 24 and 26 (levelplanact2_test.go:25) without any notion of
reach.

Recommendation: hold the tombs slice back until a quest step opens the Canyon (a `needs` key in the slice, or leave the
slice out for now), and list one area, not seven, while reach is unknown.

### 4. nit, CONFIRMED: the Act 2 slices are live with the default Acts once the hero stands in Act 2

`allowedActs` always adds the current act. Probe 3 with the default config: clvl 17 picks Far Oasis, 20 Lost City, 24 Tal
Rasha Tomb 7. docs/research/areamon-act2.md "Wiring" reads as if `acts [1,2]` were the switch. This is the wanted
direction (before, a Paladin in Act 2 had no eligible step at all), but it ships on, never run live, with no knob, to
any Paladin whose player taps through Andariel. Say so in the doc and the card result.

### 5. nit, CONFIRMED: Act 1 behaviour of the poverty and home-reach rules is unchanged in the probed states

Asked: can Act 1 change for any class or state. The class-only Act 1 areas are 21 to 24, 33 and 34. Probe 1 (no portal
scroll, potions, Paladin and Sorceress, clvl 12 to 24, waypoints 3, 4, 5, 6, 27, 29, 32, 35): old and new loops give the
same area at every level. Reason: without a scroll the route guard and the tower guard are both closed ("no town
portal"), so those areas were excluded already. With a scroll `recoveryAreaBase` picks without `Class`
(internal/bot/broke.go:190), so the extra entries of `poor` name areas the progression pick never offers. For a class
without an active plan the added steps are exclusion-only by area, so nothing changes (Sorceress: same picks). Not
covered: the owner's "try anyway" (it opens the guards, the old loop could then return an unreachable cellar), and merc
states beyond the rig default (no merc). `Pick` with `Acts {1}` is covered by the new test for clvl 1 to 30.

### 6. nit, CONFIRMED (read): the clear-time model is uncalibrated for Act 2 and the XP per minute claims lean on it

tools/emu/am_model.py:38-40, 73-94. Overworld (41 to 45): kills per minute scale with the unit count, so every field
gets the same 14.0 minutes: Far Oasis 194 units, Lost City 152, Rocky Waste 137 alike. With the dungeon rate (9.5 per
minute) Far Oasis is about 22 minutes and Lost City 17.5, so 2,620 and 3,147 XP/min become about 1,680 and 2,520. The
rate was fitted on Act 1 hours (Cold Plains, Blood Moor); Act 2 monsters have several times the life (S). `BIG` has no
Act 2 level, so the tombs, Claw Viper Temple 1, the Maggot Lair and the Arcane Sanctuary get T0 1.5 instead of 4
(Tal Rasha Tomb 1: 24.0 against 26.5 minutes). Unravelers raise their dead again (S), which a population count cannot
see. Valley of Snakes with 1.1 units says the population run can fail on a level, so the other rows deserve a spot
check against a known count. Net: "Act 2 fields are 1.2 to 2 times better" is I at best; the order of the slices does
not depend on it (windows decide, the table has no runtime reader: only `levelplan.Parse` and `ShippedRefs` are used by
internal/bot), so this is a wording matter. Tag the per-minute numbers U in the doc and the `why` strings.

### 7. nit, CONFIRMED (read): areaxp.csv stops at clvl 16, the slices run to 30

internal/levelplan/xp.go:15, 29-42: `PerKill` is flat past the last column. `Simulate` and `Choose` therefore pay Rocky
Waste 198 XP per kill at clvl 25 where the doc's own award gives 278 XP/min against 1,936 at 16. The numbers in the doc
came from am_model.py, not from the shipped table, so the table cannot reproduce them. Add columns (20, 24, 28) before
any simulator result past clvl 16 is quoted.

### 8. nit: bands, gates, data

- Bands are monotone with and without a merc (entries 15, 15, 16, 17, 19, 21, 22, 24; exits 22, 24, 24, 25, 26, 27, 28,
  30; without a merc 23, 24, 26 for the last three). CONFIRMED by the loader (internal/levelplan/levelplan.go:220-225)
  and the green tests. The gap check (levelplan.go:226-230) is act-blind: an Act 1 only hero has no slice for clvl 25 to
  30 and an Act 2 only hero none below 16; `Pick` falls back to the last or first eligible step, so no failure.
- Claw Viper Temple 1 and 2 (58, 61) are in the `arrival` row of internal/plandata/admission.json:33 (a hero met 19 to 21
  hostiles within 12 s and died, CHEATED setup, mechanics only). The plan sends the hero to 61 at exactly clvl 21. The
  arrival rule covers it; the slice `why` should name it. Fangskin stands in Temple 2 with the altar, not Temple 1 (S).
- `recoveryPoorExclude` fails open for an area with no monster level (`ml 0 > clvl - gap` is false,
  internal/bot/povertyfarm.go:203; `normalMLvl` has Act 1 only, internal/bot/recoveryxp.go:20). Without install data
  every Act 2 class area passes the no-potion rule. Older than this branch; the new areas widen it.
- Other readers of `Plan.Steps` only, which do not see class-only areas: deathrule.go:171, death.go:303, zoneshadow.go:89,
  geargate.go:92, goldfarm.go:111, goal.go:940 and 1213, broke.go:165 and 172, recoveryxp.go:123. Not traced one by one;
  each deserves the `allPlanSteps` question in a follow-up.
- Andariel, Duriel: no farm slice names 37 or 73, and `boss.andarielHold` is untouched (default 1; only the row sets 0).
  CONFIRMED (read).
- `trigger.acts`: validated 1 to 5, written as `acts`; duplicates and an order such as [2] alone pass. Fine. The golden
  gained one line; `Acts` is `omitempty`, so other setup hashes do not move.

### 9. Build flexibility

No class literal and no skill id in the Go of the branch. `allPlanSteps` reads every class plan; `stepsFor` returns the
generic progression rows for a class without an active plan, not another class's plan (not a Sorceress fallback).
The test names two builds; its `Melee: class == "paladin"` (levelplanact2_test.go:18) should be `MeleeTank` of the class.
The card result does not say which part is build-specific and where its data lives (AGENTS.md asks for it): the slices
are Paladin-only data in levelplan-normal.json.

## Verdict

Mergeable as data plus plumbing: Act 1 is unchanged where probed and the tests are green. Not ready to be run as a
measured row: findings 1 to 3 make the likely outcomes of `loadout.paladin-act2-slices` a restart loop (Act 1) or a ban
churn (Act 2), neither of which says anything about the slices.
