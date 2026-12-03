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

## Interfaces others must provide (not done here, U)

- `boss.Stager` (OpenPortal, PortalTrip) on the d2bot adapter: needs a cast-without-entering verb in `internal/town` (today `Town.openPortal` is unexported) and the heal/refill/return chores of `internal/bot`, which this card does not own. Until then the adapter lacks it and the encounter row is inert live. `bossActs.BossSurvival` (cmd/d2bot/boss.go) is done.
- Cap of leave-game resets per level (review G9) stays with `internal/bot`.

## Tests

`go test -p 1 ./internal/boss ./internal/combat -run 'Encounter|Staging|Retreat|RowChanges|BossRow'`: a duel sim with a Paladin-shaped (250 life) and a Sorceress-shaped (170 life) hero, 45 damage per boss hit, fake clock. The numbers are mechanics, not measurements.

## Lab must verify, and the Proving Ground assert

1. Where the real staging point is (landing versus the room before the throne room) and that a portal cast there is safe; Stager adapter once built.
2. Her hit interval and poison rate (fill the U numbers), that a 1 s slice reads the retreat line in time.
3. Assert for the Proving Ground Andariel row (`boss_killed` from agent/actmetrics): `boss_killed` true, at least one `boss run` phase `stage` and no `chicken` phase while a portal was open, at most `maxTrips` `stage-retreat` phases.
