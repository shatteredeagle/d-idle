# Boss staging portal and encounter rows (card bossstage)

> status: current for the offline part; nothing here ran live. Source: user input 2026-12-02 (veteran practice) and the findings G1, G2, G10 of `docs/reviews/boss-fight-review-2026-12-03.md` (branch agent/fableboss).

Veterans open a town portal at a staging point away from the boss before the pull: Andariel the room before her throne room, Duriel the room where the Horadric Staff is used, Mephisto in the wave room before him or just inside his room, Diablo on the way between the last seal and the centre of his arena (user input 2026-12-02). They retreat through that portal, heal for free, and come back to a boss that kept its damage. The bot used to leave the game at `combat.chickenPct` (25) instead, which resets the boss.

## The data

`internal/boss/encounters.json`, one row per boss, matched to `Script.Name` (no boss or class name in Go). Fields: `stage` (area, `at` arrival or point, pos, note), `portalBeforePull`, `retreat` (`portal` or `walk-drink`), `retreatPct`, `maxTrips`, `chickenPct` (the fighter's leave line for this fight), `sliceMs` (Attack slice, so the retreat line is read often). `enabled: false` rows are stubs the runner ignores. Optional scope keys (card encclass): `class` (the combat profile's class key, data) and `style` (`melee` when the profile has a melee block, else `caster`); a boss may have several rows and the most specific row that fits the hero wins (class + style, then class, then style, then unscoped); a disabled winner switches the tactic off for that hero. `kite: "none"` turns the script's kite step off for the fight (default empty keeps it). The shipped Andariel rows: the unscoped row is the Paladin's and unchanged; the `sorceress` row has kite none, portal out at 40 percent (U until the arena measures it; docs/research/sorceress-andariel-damage-plan-2026-12-04.md). A melee back-off switch is not a row key: the back-off is the profile's melee block, a caster profile has none (V `MeleeClass`); turning it off for a Paladin is review G6, not done here. Validation: `Encounter.Validate` (0 < chickenPct < retreatPct).

| Boss | State | Tag |
|---|---|---|
| Andariel | enabled: area 37 (Catacombs Level 4, V `internal/plandata/areas.json`, `checkpoint_areas.go`), staging at the arrival landing after the door sweep, retreat 45, chicken 10, 3 trips, slice 1000 ms | area V; staging coordinate and all percentages U |
| Duriel | stub: the room where the Horadric Staff is used; the tomb is one of areas 66 to 72 picked per game (area 0 in the row), lair 73 (V `act2.go`) | U |
| Mephisto | stub: Durance of Hate 3 = area 102 (V `areas.json`, `act3.go`). Two spots per the user: the room where the waves before him are fought, or just inside his room | area V, position U |
| Diablo | stub: Chaos Sanctuary = area 108 (V `areas.json`, `act4.go`). The portal is dropped on the way between the last broken seal and the centre of the arena (the star) | area V, position U |

Mephisto: primary is the wave room (chosen by us, not stated by the user; reason: cleared, no line of sight to him, so the cast cannot be interrupted, and it stays one room from him). Alt, in the row's `stage.alt`: just inside his room (shorter retreat walk, but cast in his sight line). The lab decides; `alt` is documentation, the runner reads `pos` only.

## Lab must verify (per boss, all U until run)

- Andariel: the landing versus the room before the throne room, that a cast there is safe; her hit interval and poison rate.
- Duriel: which tomb room the Staff is used in (tomb id per game, 66 to 72), that the orifice room is quiet and a portal cast there works before the Staff is used or after he spawns.
- Mephisto: that the wave room is reachable and clear before the pull; compare both spots for cast safety (his lightning and hydra) and retreat walk length; area 102 for both.
- Diablo: the path from the last seal (seal boss kill position, `seals.go`) to the star in area 108, a safe spot on it, that the portal survives the seal-boss deaths and the spawn of Diablo at the star, and that area 108 loads per game as in the row.
- All: the Stager adapter exists (see below) and a portal cast under boss aggro is not interrupted.

## Behaviour (runner, `internal/boss/encounter.go`, `run.go`)

1. After the door sweep and before the boss is looked for: walk to the stage, `Stager.OpenPortal`. Without a `Stager` in the Actions, or without a portal, the row is ignored and today's behaviour runs.
2. Fight: `FightTuner.BossSurvival(chickenPct)` replaces the fighter's leave line while the staging portal is open (G1); the Attack slice shrinks to `sliceMs`.
3. Under `retreatPct`: walk to the stage, `Stager.PortalTrip` (enter, town heal, refill, return), at most `maxTrips` per run. After that the script's own lines (escape, drink, chicken 12) are the last resort.

## The adapter (card bossadapter, offline only)

- `town.Town.OpenPortal` (internal/town/trip.go): cast without entering, reuses a portal already next to the player.
- `cmd/d2bot/bossstage.go`: `stagedActs` = `bossActs` plus `boss.Stager`. `OpenPortal` records the level and the antidotes held (belt and pack) and casts (non-d2d `Town.OpenPortal`, d2d the fighter's own cast). `PortalTrip` = `ToTown` (enters the standing portal) then `Chores{Heal, Potions, Antidotes: held at the pull}` then `BackToField(level)`. No sell, repair or stash. A failed chore still returns; a failed way back is an error the runner notes. A game whose kit has no cast gets plain `bossActs`, so the rows stay inert.
- Trips are capped by the runner (`maxTrips`), the chicken line by `FightTuner.BossSurvival` (card stagedladder: hands the row's chicken line to `Fighter.SetStaged`; the shared knobs are not written; the row line replaces the field line in Hell too, owner intent; hardcore keeps the higher of the row and its mode line, card stagedfix). V by code reading, tests in `cmd/d2bot/bossstage_test.go`.
- Safety portal (probe paladin-andariel-2026-12-02: 11 of 12 attempts ended by the escape portal): `BossSurvival` also calls `Fighter.SetStaged(true)`, (card stagedladder: the survival ladder now stays on in a staged run and only the chicken line is the row's). Every fight ended by the ladder logs `boss fight ended by safety` (reason, staged, lifePct, area). Offline test only (`TestStagedFightHasNoSafetyPortal`); U live.
- G3: `Fighter.Antidote` falls back to the pack drink (`drinkFromPack`) and `boss.View.Antidotes` counts belt plus pack (`AntidotesHeld`); the belt-only `Antidotes` that the Hell policy reads is unchanged.
- Not done: G9 (cap of leave-game resets per level) lives in `internal/task` (executor strikes), not here.

## Lab must verify (U, nothing here ran live)

1. `OpenPortal` at the arrival landing of area 37 makes a portal object within 25 subtiles (d2d: `Fighter.Portal`, non-d2d: the pack right click) and the scroll count drops by one.
2. `PortalTrip` from the stage: `ToTown` enters it, the heal NPC and shop run, `BackToField(37)` comes back through the same portal to the landing with Andariel's life kept (the portal pair outlives the trip).
3. The pack antidote right click works on d2d (U like the pack potion drink).
4. Proving Ground asserts (below), plus `stage-retreat` phases at most `maxTrips`.

## Tests

`go test -p 1 ./internal/boss ./internal/combat -run 'Encounter|Staging|Retreat|RowChanges|BossRow'`: a duel sim with a Paladin-shaped (250 life) and a Sorceress-shaped (170 life) hero, 45 damage per boss hit, fake clock. The numbers are mechanics, not measurements.

## Proving Ground assert (Andariel)

1. Where the real staging point is (landing versus the room before the throne room) and that a portal cast there is safe; Stager adapter once built.
2. Her hit interval and poison rate (fill the U numbers), that a 1 s slice reads the retreat line in time.
3. Assert for the Proving Ground Andariel row (`boss_killed` from agent/actmetrics): `boss_killed` true, at least one `boss run` phase `stage` and no `chicken` phase while a portal was open, at most `maxTrips` `stage-retreat` phases.
