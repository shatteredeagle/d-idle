# Boss staging portal and encounter rows (card bossstage)

> status: current for the offline part; nothing here ran live. Source: user input 2026-12-02 (veteran practice) and the findings G1, G2, G10 of `docs/reviews/boss-fight-review-2026-12-03.md` (branch agent/fableboss).

Veterans open a town portal at a staging point away from the boss before the pull: Andariel the room before her throne room, Duriel the room where the Horadric Staff is used, Mephisto one room away. They retreat through that portal, heal for free, and come back to a boss that kept its damage. The bot used to leave the game at `combat.chickenPct` (25) instead, which resets the boss.

## The data

`internal/boss/encounters.json`, one row per boss, matched to `Script.Name` (no boss or class name in Go). Fields: `stage` (area, `at` arrival or point, pos, note), `portalBeforePull`, `retreat` (`portal` or `walk-drink`), `retreatPct`, `maxTrips`, `chickenPct` (the fighter's leave line for this fight), `sliceMs` (Attack slice, so the retreat line is read often). `enabled: false` rows are stubs the runner ignores. Validation: `Encounter.Validate` (0 < chickenPct < retreatPct).

| Boss | State | Tag |
|---|---|---|
| Andariel | enabled: area 37 (Catacombs Level 4, V `internal/plandata/areas.json`, `checkpoint_areas.go`), staging at the arrival landing after the door sweep, retreat 45, chicken 10, 3 trips, slice 1000 ms | area V; staging coordinate and all percentages U |
| Duriel | stub: room where the Staff is used; the tomb is one of areas 66 to 72 picked per game, lair 73 (V `act2.go`) | U |
| Mephisto | stub: one room away, Durance of Hate 3 = area 102 (V `act3.go`) | area V, position U |

## Behaviour (runner, `internal/boss/encounter.go`, `run.go`)

1. After the door sweep and before the boss is looked for: walk to the stage, `Stager.OpenPortal`. Without a `Stager` in the Actions, or without a portal, the row is ignored and today's behaviour runs.
2. Fight: `FightTuner.BossSurvival(chickenPct)` replaces the fighter's leave line while the staging portal is open (G1); the Attack slice shrinks to `sliceMs`.
3. Under `retreatPct`: walk to the stage, `Stager.PortalTrip` (enter, town heal, refill, return), at most `maxTrips` per run. After that the script's own lines (escape, drink, chicken 12) are the last resort.

## The adapter (card bossadapter, offline only)

- `town.Town.OpenPortal` (internal/town/trip.go): cast without entering, reuses a portal already next to the player.
- `cmd/d2bot/bossstage.go`: `stagedActs` = `bossActs` plus `boss.Stager`. `OpenPortal` records the level and the antidotes held (belt and pack) and casts (non-d2d `Town.OpenPortal`, d2d the fighter's own cast). `PortalTrip` = `ToTown` (enters the standing portal) then `Chores{Heal, Potions, Antidotes: held at the pull}` then `BackToField(level)`. No sell, repair or stash. A failed chore still returns; a failed way back is an error the runner notes. A game whose kit has no cast gets plain `bossActs`, so the rows stay inert.
- Trips are capped by the runner (`maxTrips`), the chicken line by `FightTuner.BossSurvival` (sets `combat.chickenPct` for the fight while the portal is open, restored after; Hell's `chickenHellPct` is not touched). V by code reading, tests in `cmd/d2bot/bossstage_test.go`.
- G3: `Fighter.Antidote` falls back to the pack drink (`drinkFromPack`) and `boss.View.Antidotes` counts belt plus pack (`AntidotesHeld`); the belt-only `Antidotes` that the Hell policy reads is unchanged.
- Not done: G9 (cap of leave-game resets per level) lives in `internal/task` (executor strikes), not here.

## Lab must verify (U, nothing here ran live)

1. `OpenPortal` at the arrival landing of area 37 makes a portal object within 25 subtiles (d2d: `Fighter.Portal`, non-d2d: the pack right click) and the scroll count drops by one.
2. `PortalTrip` from the stage: `ToTown` enters it, the heal NPC and shop run, `BackToField(37)` comes back through the same portal to the landing with Andariel's life kept (the portal pair outlives the trip).
3. The pack antidote right click works on d2d (U like the pack potion drink).
4. Proving Ground asserts (below), plus `stage-retreat` phases at most `maxTrips`.

## Tests

`go test -p 1 ./internal/boss ./internal/combat -run 'Encounter|Staging|Retreat|RowChanges|BossRow'`: a duel sim with a Paladin-shaped (250 life) and a Sorceress-shaped (170 life) hero, 45 damage per boss hit, fake clock. The numbers are mechanics, not measurements.

## Lab must verify, and the Proving Ground assert

1. Where the real staging point is (landing versus the room before the throne room) and that a portal cast there is safe; Stager adapter once built.
2. Her hit interval and poison rate (fill the U numbers), that a 1 s slice reads the retreat line in time.
3. Assert for the Proving Ground Andariel row (`boss_killed` from agent/actmetrics): `boss_killed` true, at least one `boss run` phase `stage` and no `chicken` phase while a portal was open, at most `maxTrips` `stage-retreat` phases.
