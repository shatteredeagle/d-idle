# AREAMON Act 2 Normal rows (areaxp.csv) and the Paladin Act 2 slices

Card palact2data, 2026-12-02. Tags: V (verified, how), I (model), S (secondary), U (unverified).

## How the rows were made (V)

Same method as the Act 1 rows (docs/research/areamon-trace.md): game.exe's own room population under the emulator,
12 seeds, then the level-gap award.

    LIDS=41,42,43,44,45,46,47,48,49,55,...,74 bash tools/emu/am_batch.sh POP.txt 1 12 3
    python3 tools/emu/am_model.py POP.txt csv     # columns copied into internal/levelplan/areaxp.csv

Run on the worker host (nice, about 25 minutes, no game instance). 47,402 unit lines. Rows added: 41-44, 46-49, 55-72, 74.
Left out: Valley of Snakes 45 (the run made 1.1 units on 7 of 12 seeds, no usable row, U why) and Duriel's Lair 73 (one boss, a
quest). `clear_min` is the same time model (I): lids 41-45 are treated as overworld, caves use T0 1.5 min because the
Act 2 cave sizes were not added to the BIG list of am_model.py (U: dungeon clear times may be understated).

## What the numbers say (V population, I time)

XP per minute of a fresh clear at clvl 16 / 19 / 22 / 25 (award() at each clvl, areaxp clear minutes):
Rocky Waste 1,936/1,936/1,105/278; Dry Hills 1,755/1,755/1,232/295; Far Oasis 2,620/2,620/2,192/940; Lost City 3,147 flat to
22, 1,914 at 25; Claw Viper Temple 2 2,060/2,030/1,958/1,641; Ancient Tunnels 2,428/2,428/2,428/1,623; Tal Rasha tombs 2,400-3,266
through clvl 22 and 2,100-2,900 at 25; Halls of the Dead 800-950 (mlvl 10, the worst) and Sewers 1,290 fall off by clvl 22.
Act 1 best for comparison: Catacombs 3 about 1,620 at clvl 16. Act 2 fields are 1.2 to 2 times better from the Andariel floor on.

## The slices (data, internal/plandata/levelplan-normal.json, Paladin only)

`rocky_dry_hills` 16-24, `far_oasis` 17-25, `lost_city` 19-26, `claw_viper_temple` 21-27, `ancient_tunnels` 22-28.
`tal_rasha_tombs` 24-30 is HELD BACK (act2fix): its waypoint (Canyon of the Magi) needs the Summoner and `via_wp` is not carried into `Step`, so reach cannot be expressed; re-add with a quest-need key. Bands are monotone (the loader checks it), so exits are not the SME exits of act2plan.json
(those were 20-29 and break monotony after `catacombs_late` 15-24); the picker takes the last slice whose window holds
the level, so entry decides. Entries follow act2plan.json (S/U, SME) and the floors of the Andariel and Seven Tombs
quests (V questboard); not changed from live. Halls of the Dead, Sewers and Arcane Sanctuary are left out (XP or danger).
Sorceress and the other classes have no active plan and keep the progression rows (no change).

## Wiring

`trigger.acts` (new, scenario field) is written as `acts` into the bot's config.json by `cmd/d2scenario`; the bot's
`Config.Acts` default [1] stays. Row `loadout.paladin-act2-slices` uses `[1,2]`; not run (U live).


## Act gate (act2fix 2026-12-03)

`allowedActs` offers an act after the hero's own only when its town waypoint is active (V by test, S that the town waypoint turns on at first arrival). With the default `Acts` a hero standing in Act 2 still gets the Act 2 slices (ships on, never run live, U). `fieldsOfAct` and `starveStepEx` read the hero's own class steps, so a Paladin's Act 2 floor is Rocky Waste, not Sewers Level 2.
