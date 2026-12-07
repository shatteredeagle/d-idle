# Wall clock versus game clock in the bot's decision cadence (2026-12-07)

> status: current (card gameclock, TASK-8417). Offline audit and fix, NOT verified live or in the arena; the coordinator schedules an A/B at 1x versus the lab pace. Tags: V = read from code or a cited log, S = derived from code, I = inference, U = unknown.

Trigger: docs/probes/sorc-standoff-2026-12-07.md section 1 (V): the boss runner reads its retreat line only between Attack slices; the row asks `sliceMs` 1000 and the slice was `gclock.WithTimeout`, a WALL deadline. Under the lockstep lab clock one slice covered 11.4, 9.1 and 10.0 s of game time, so the earned Sorceress lost 70 to 42 percent and then died inside the next slice.

## 1. Why the lab and the product disagree (S)
- Two kinds of clock reach the bot through `env.Clock`: `env.RealClock` (the product on game.exe; `gclock.Now`/`Sleep`, scaled by `D2BOT_TIMESCALE` for the clock hook) and `d2denv.LateClock` (the d2d lab: under lockstep `Sleep` steps the game through `d2dinput.Pacer` and `Now` is virtual time).
- `gclock.WithTimeout` and friends are scaled by `D2BOT_TIMESCALE` only. In the d2d lab that variable is unset (k = 1), but the Pacer steps the game as fast as the host allows, so a gclock deadline is a plain wall deadline there. The lab pace is not fixed: 3 to 6x under load 45 to 55 (V docs/probes/arena-gates-2026-12-04.md, time row), about 4x early and 13 to 20x later in one earned run (V docs/probes/earned-paladin-andariel-accel-2026-12-03.md), about 10x in the earned Sorceress run above. docs/timescale.md counts these sites as "game clock"; that is true for game.exe with the hook, not for the d2d lab.
- Everything that reads `env.Clock` (the fighter's tick, its potion gap, the runner's guard and field-pause watch, nav stall timers) already follows the game clock in both places.

## 2. The fix (card gameclock)
- `gclock.ClockTimeout(ctx, clk, d)`: on a clock that implements `gclock.GameTimer` and is stepped (`d2denv.LateClock` under lockstep, `d2dinput.Pacer`, the `d2dcombat` rig), the context ends after d of that clock's time, fired by `Pacer.AfterGame` on the stepping goroutine after the step that crossed it (deterministic, no timer goroutine; at most one Sleep chunk late). A wall backstop of `gclock.BackstopFactor` (8) times d ends it if the clock stops being stepped. On any other clock it is `gclock.WithTimeout`, so the product at 1x (and game.exe with the hook) is unchanged.
- No knob (fast-lane: a fidelity fix of the lab, the product path is the same call).
- Test: `internal/boss/gametime_test.go` TestSliceCadenceIsGameTime runs the Andariel runner on the Paladin and Sorceress rows with a stepped fake clock at 1x and 10x: every completed slice is the row's 1 s of game time at both paces and the two runs are identical (every log line); the old wall slice is identical to it at 1x and at 10x gives 10 s slices and loses the run that the game slice wins. Unit tests: `internal/gclock/clocktimeout_test.go`, `internal/d2dinput/pacer_test.go` TestPacerAfterGame.

## 3. Audit table
Scope: `internal/boss`, `internal/combat`, `internal/bot`, `cmd/bossrun`, `cmd/d2bot` (non-test code), plus the gclock sites elsewhere that sit on the same decision paths. Class: (a) correct as is, (b) must be game time, fixed here, (b-cap) game time in meaning but only a failure cap or budget, not a check cadence; left on the wall-scaled clock and listed for the A/B, (h) host clock on purpose.

| Site | What | Clock before | Class | Note |
|---|---|---|---|---|
| cmd/d2bot/boss.go `bossActs.Attack` | boss attack slice (`sliceMs`, waves/seals `Slice`) | gclock wall | (b) fixed | the trigger of this card |
| cmd/d2bot/boss.go `bossActs.ClearAround` | staged clear, pull hold, outer clear slice | gclock wall | (b) fixed | the runner checks between clear slices too |
| cmd/d2bot/boss.go `bossActs.Explore` | search budget for the boss | gclock wall | (b) fixed | the lab explored pace times longer than the product |
| cmd/bossrun/adapter.go Attack, ClearAround, Explore | the same for the bossrun tool | raw `context.WithTimeout` | (b) fixed | ignored even `D2BOT_TIMESCALE` before |
| internal/combat/nest.go `boundedMove` | bounded retreat step (`combat.crowdStepSec`) | gclock wall | (b) fixed | |
| internal/bot/loop.go `pausedFight` | 15 s bounded fight while paused | gclock wall | (b) fixed | |
| cmd/d2bot/objects.go `exploreForObject` | object search walk budget | gclock wall | (b) fixed | clock already passed in |
| internal/boss (runner, waves, seals, act4, act5, farm loop) | between-slice lines, waits, drink gap, budgets | `World.Now`/`Sleep` = env.Clock | (a) | game time already |
| internal/combat fighter tick, `combat.potionGapMs`, `ready`, rejuv gap | drink cadence inside a fight | `f.e.Clock` | (a) | |
| internal/bot guard, `bot.watchMs` | safety guard while an action runs | `Pacer.Watch` under lockstep, wall goroutine on game.exe | (a) | loop.go guard comment |
| internal/bot/fieldpause.go `waitIn` | 100 ms pause slices, drink gap | `r.e.Clock` | (a) | |
| internal/bot/goal.go watchMs sleeps, `pause` | | `r.e.Clock` | (a) | |
| internal/bot/safetylat.go `holdForHard` | reflex deadline `bot.reflexDeadlineMs` | gclock wall | (a) | game.exe path only; lockstep uses forceIfLate on the clock |
| internal/bot/safetylat.go reflex drink 2 s | cap on one reflex drink | gclock wall | (b-cap) | |
| internal/bot/loop.go carryOut 15 s | cap on one safety action | gclock wall | (b-cap) | |
| internal/bot/loop.go runStep timeout (`errStepTimeout`) | per-state step timeout | gclock wall | (b-cap) | also the hang guard of a step; a game-time cap never fires on a hang that does not step (the backstop would) |
| internal/town town.go 20 s restore, tidy pass cap, sell cap | chore caps | gclock wall | (b-cap) | |
| cmd/d2bot/behaviors.go 2 min hotkey rebind | cap | gclock wall | (b-cap) | |
| cmd/d2bot/objects.go 4 min explore (line ~745) | cap | raw wall | (b-cap) | |
| cmd/d2bot/mercwire.go `envNow`, revive windows | merc hour windows | env.Clock | (a) | |
| cmd/d2bot/mercwire.go `sleepCtx` | merc claim pause | raw wall timer | (b-cap) | under lockstep a wall wait does not step the game (U whether this path runs in the lab; LateClock.Pause covers the d2d verbs) |
| cmd/d2bot/senseshistory.go damage sample gap 2 s, invwire `cainOpenTTL` | display and cache TTLs | raw wall | (h) | no decision |
| internal/bot loop recycle/restart, freeze RPCs, stallwatch, splitlog, d2dwire pings, supervise, watchdog, heapguard, run-for | process and host | raw wall | (h) | listed in gclock TestNoNewDirectTimeCalls |
| cmd/d2bot vaultequip/vaultkeep/d2dbackend short sleeps | RPC retries | raw wall | (h) | |
| internal/bot/farm.go farm duration | goal budget | raw wall | (h) | U: could be game time (gclock allow list) |

## 4. Which earlier measurements ran under the wall slice (I)
All of these are INFERENCE from the clock each harness uses; no row, cell or verdict is re-labelled here.
- Proving Ground arena cells (bossarena sweeps, docs/probes/arena-gates-2026-12-04.md and bossarena-*.md): lockstep d2d at about 3 to 6x under load. The runner's between-slice lines (portal retreat, crowd line, script drink and chicken lines, hazards) were read every 3 to 6 game seconds instead of every 1 s; boss explore and clear budgets were 3 to 6 times longer in game time. Retreat-dependent survival may read pessimistic; budget-limited outcomes (boss not found, clear not finished) may read optimistic.
- Official certification rows (docs/official-rows.md, official-cert-2026-12-06.md, official-town-2026-12-06.md): the same lockstep harness; each result carries `speedup` (virtual seconds per wall second), which gives the slice length in game time for that run. The Mac runs report no virtual minutes (U pace). Same direction as the arena cells, scaled by each row's `speedup`.
- Earned runs on the lab (earned-paladin-andariel-accel-2026-12-03.md about 4 to 20x, earned-sorc-andariel-2710-2026-12-07.md and sorc-standoff-2026-12-07.md about 10x, earned-sorceress-andariel-2026-12-04.md, earned-paladin-andariel-2-2026-12-04.md, act2-earned-2026-12-07.md: U pace, check their logs): the strongest effect, slices of 10 game seconds or more. Boss deaths where life fell through the retreat line inside one slice may be artefacts of the pace.
- Runs on game.exe without the clock hook (the hidden instances on the worker host): wall equals game time; these are the product's cadence and are not affected.
- Not affected anywhere: the fighter's own safety ladder (potion, chicken, town portal inside Kill and Clear), which runs every tick on env.Clock.

## 5. Open
- The (b-cap) rows: moving them to game time changes how much game time a stuck chore or step gets in the lab (pace times less than today). Proposed after the A/B shows the slice fix holds.
- docs/timescale.md says the boss budgets are on the game clock; true for game.exe with the hook only (section 1). Its owner may want a pointer here.
