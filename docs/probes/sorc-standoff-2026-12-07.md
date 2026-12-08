# Earned Sorceress in the Andariel crowd: why the retreat never fired (2026-12-07)

> status: current (card sorcstandoff, TASK-8310). Offline change, NOT verified live or in the arena. Tags: V = read from the bot log of lab job 20261207-075816-3229d3-208cb0 (seed 2710, `level.fresh-andariel-sorc-a_Sorceress_2710.bot.log`, line numbers of that log) or from the code; I = inference; U = unknown.

Companion of docs/probes/earned-sorc-andariel-2710-2026-12-07.md (table drift, the dominant cause, fixed in card sorcaheadhold). This page is about the fight behaviour with a correct build.

## 1. What the three attempts did (V)
- Order (Sorceress row, `stageAt` lair_door): `stage, pull-hold, locate, attack`. The stage point is the arrival in Catacombs 4; Andariel was first seen at distance 86. The fighter's Kill walked toward her (`approach: no shot`, two doors) and stopped at distance 17, then cast Fire Bolt at her while the adds closed in (6 to 13 hostiles). Andariel walked in to distance 3 by herself; the hero never moved (encounter `kite: none`, and the caster step back only ever steps from ONE melee monster, `internal/combat/fight.go`, never from a pack).
- The boss runner reads the row's retreat line only between Attack slices. The row asks `sliceMs` 1000, but the slice is a wall-clock deadline (`gclock.WithTimeout`, scale 1 in the lab) and the lockstep lab ran about 10 game seconds per wall second: the slices were 11.4 s (attempt 1), 9.1 s (2) and 10.0 s (3) of game time.
- Life at the slice checks: attempt 1 70 then 42 percent (line 40: no retreat), dead inside the next 2 s with 15 hostiles; attempt 2 83 then 16 percent inside one slice with 27 hostiles (then the bot's town trip cancelled the run); attempt 3 100 then 51 percent (13 hostiles), dead inside the next slice. The Sorceress row had no crowd line (the Paladin and Necromancer rows retreat at 65 percent with 5 adds within 12).
- Frost Nova: 0 casts, the fresh table `sorceress_normal30_atk` does not buy it (its note: "Frost Nova and Thunder Storm are not bought"); `novaTick` already casts it on 3 hostiles within its radius when the skill is known.
- Potions: attempt 2 entered the lair with 3 healing potions; the board gate (6, actgates) is read when the board starts the boss, not at the door.

## 2. Why the arena Sorceress does not die the same way (I)
Same code path, same wall slices (the arena runs on the same lockstep engine), so the arena hero also sees its retreat line only every ~10 game seconds. The dressed T18 kit survives that gap: about 230 life with Vitality from clvl 12 instead of 154, resists and Fire Ball that kills the adds in a few casts, so ten seconds in the crowd cost far less than the 30 life per second the earned hero took. The earned kit fails every position sooner, and the one check per slice comes too late.

## 3. What changed (card sorcstandoff)
- `internal/boss`: optional `RetreatYielder` on the actions. While a staging portal is open and knob `boss.behaviour` is on, the runner hands the fighter the row's retreat line (the crowd line included) for as long as a portal trip is left; the fighter ends its Kill or Clear slice at once when life is under it (`combat.ErrStagedYield`, mapped to a normal slice end in `cmd/d2bot/boss.go`), and the runner's next `stageRetreat` takes the trip on that word. Class-agnostic; a walk's own nested fight never yields. Tests: `internal/boss/yield_test.go` (Paladin and Sorceress rows, a 10x lockstep slice: without the yield the run is lost inside the slice, with it the portal trip happens), `internal/combat/stagedyield_test.go` (Sorceress and Paladin).
- `internal/boss/encounters.json`: the Sorceress row gets the crowd line of the melee rows (`crowdN` 5, `crowdRadius` 12, `crowdRetreatPct` 65; the number is the Paladin's, U for her). New row field `pullMinPotions`: the restock visit at the arrival also goes when fewer healing potions are held; 6 (the gate's count) on the four Andariel rows that have the visit.
- Not changed: the Sorceress row stays off unless knob `boss.retreat` is 1 (user decision 2026-12-03: retreat on for the Paladin only); no boss or kit gate; the build table.

## 4. Not done, proposals
- Arena A/B (owed): the Mac lab was over its cap (m4 5 of 4 slots) at the time. Proposed cell: Sorceress, clvl 18, a kit BELOW T18 (the dressed T18 kills 12 of 12, a ceiling that cannot show the change), `-retreat on`, 8 seeds registered first, A/A on main then this branch.
- A minimum standoff for casters was not added: the hero stood at 17; Andariel walks faster than the hero (run speed 8, V monstats in docs/research/sorceress-andariel-damage-plan-2026-12-04.md) and closed the gap herself, so a standoff rule turns into the walk-kite the row switched off. The retreat is the escape.
- Frost Nova on the fresh table (one point before Andariel) is a build decision for the owner; the rule that casts it on 3 hostiles exists.
- The wall-clock slice also delays every other between-slice check of the boss runner (hazards, the chicken line of the script, the drink line) under a lockstep clock; making the slice a game-time deadline is the general fix (U how the lab sets the scale).
