# Invariant monitor

> status: current (card invmon, 2026-11-25). Logging only. Source: P1 of `docs/research/fable-logic-review-2026-11-25.md` (section 3.1, 3.3).

## What it does
- Once per tick `Runner.invTick` (called from `step` right after the poll) builds an `invFacts` value from the snapshot and loop state and runs the table `invRows` (`internal/bot/invariants.go`). A hit logs ONE WARN line `invariant <name>` with `detail=...`, rate limited per name (60 s, `GapSec` in the row), and counts per name.
- The minute line gains `inv=name=n,name=n` (hits since the last minute line); nothing when none, so the default line is unchanged. `Runner.InvariantHits()` returns lifetime counts per name.
- Nothing is acted on. The monitor is always on and only logs.
- Thresholds are rows of the table (Secs, Count, Pct). The per-hero numbers (drink line, chicken line, kit minimum, belt) come from the facts and the tuning, so no row names a class or build.

## Rows
| name | fires when |
|---|---|
| `potion-not-drunk` | in the field under the drink line, healing potion in the belt, none drunk for 8 s, with a hostile near now or within 5 s (an idle hurt hero regenerates; 2026-12-07 false positive at hostiles=0) |
| `guard-stall` | no log line for 60 s while 2 or more hostiles are near (soft, diagnostic: `stallguard.go` logs one `stall: goroutine stack` per 5 min with the bot goroutines' stacks, the action name and its age; the minute line carries `stalls`) |
| `no-earn` | in a clearing, traveling or resupplying state for 5 min with no change of xp, kills or gold, not paused or parked (soft; area changes do not count) |
| `fight-stall` | a Fighting action older than 120 s with no kill, xp or target life change for 60 s (soft): the guard breaks the action and keeps the target out for 5 min (`stallguard.go`, `fightStallCheck`) |
| `stuck-in-pack` | in the field with 5 or more hostiles near and life under 60% for 8 s (a crowd fight that neither kills nor leaves) |
| `portal-not-cast` | in the field at or under the chicken line, hostiles near, a town portal scroll, same area after 6 s |
| `field-entry-hurt` | first tick outside town with life under 50 percent |
| `field-entry-no-kit` | departure edge (the kit as read on the last in-town tick) while `kit.missing()` (portal, healing, mana minimum) is not empty |
| `resupply-in-field` | state `resupplying` outside town for 10 s |
| `refusal-as-failure` | a refusal (`not ready`, `errAreaGated`) reached `fail` |
| `refusal-storm` | 10 refusals (`noteStepRefused`) with no kill, xp or area change |
| `life-zero-alive` | alive (not dying) with life 0 for 3 s |
| `xp-frozen` | in the field, not paused or parked, no xp change for 30 min |
| `mode-no-exit` | the same state and step for 20 min with none of xp, kills, gold or area moving (a levelling or farming mode with rising xp never fires; a town chore run, state resupplying, is capped at 10 min), not paused, parked or idle. Per-state rules: `invModes` in `internal/bot/invariants.go` |
| `corpse-unresolved` | `corpseTown` pending for 15 min |
| `town-thrash` | 17 field entries within an hour (log gap 600 s, not 60 s) |
| `arbiter-starved` | an arbiter intent outranked for 600 s or more (soft; only with the arbiter knobs on) |
| `aura-off` | soft: in the field with an aura skill learned and the d2d state line reading `aura=0` for 10 s (V live: a pick sets it at once, docs/probes/paladin-aura-live-2026-11-26.md) |
| `summon-missing` | soft: in the field, hostiles near, a summon skill learned (skills.txt `summon` column, any class) with its mana in hand, and the d2d state line reading `pets=0` for 10 s. The minute line carries `minions=N` (S: `pets=` documented in docs/d2d-backend.md, never read on a live line, so the row stays soft: U whether the count includes the mercenary) |
| `no-combat-profile` | hard (review C B1: a deploy or flip that loses a profile must not pass its watch): the fighter has no combat profile for the class and build (`Fighter.ProfileErr`: the plan error of the class-aware start, else the last failed selection, which the next good selection clears); `Clear` and `Kill` refuse, the runner parks the hero in town with the status and ops log line `no combat profile for <class>/<build>` (`internal/bot/noprofile.go`), counted every tick, logged every 5 min |
| `build-drift` | hard (BUILDDRIFT, owner direction 2026-12-07): after every level-up or spend (key: clvl and unspent points) the hero's base skill points (skill-tree skills, item +skills never count, the class start skill free) are not the first points of its table, or a stat holds more than the table's first points give it (gear floor allowed); held (unspent) points are never drift. Detail: the table and the first divergence (`leveler.Build.Drift`, `Leveler.Drift`). V offline: `go test -run "TestEveryTableStaysOnItsRows\|TestDriftFor" ./internal/leveler`, `-run InvariantBuildDrift ./internal/bot`. U: a hero after a free respec (checked against the resolved target table, never run) |
| `call-stall` | hard (card invwatch 75872, SXPC6683): more than 600 s of virtual time passed between two runner ticks while the hero was in the field (one call or one loop of fast calls kept the runner away from its tick; the lockstep clock ran 33383 s in about 4.5 wall min before the hero died). Fires once per gap and names the gap, area, state, step, dead and hostiles. `no-state-read` (30 s, soft) reports the same gap at the small threshold; the since-timers of the other rows restart across the gap (card invclock 75857) so the gap does not read as time without progress |
| `economy-stall` | purse and stash gold under 100 for 2 h while kills continue |
| `boss-gate-unevaluated` | soft, absence watchdog (card whymvp1): a quest the board starts by itself (`autoStart ready`) reads ready by the legacy word (safe), is in an act the hero has reached and is not done, and no act gate evaluation of it ran for 30 min (`boardRT.logGate` notes every evaluation). The defect it names: the board is never asked (andyfix: `AutoTick` had one caller). Log gap 30 min. U: the ready test is the legacy floor word, so a hero whose margin query would call the boss too hard can still show a hit |
| `boss-killed-outside-chunk` | soft: a boss monster of a board quest (`Quest.Boss` or a chunk's `Boss`, matched by name) died while no run of that quest was working (queued and parked runs do not count; `boardJournal` keeps the runs, at most 5 s old). The defect it names: the leveler kills the act boss as a plain monster and the quest then reads done or never gets its run (Sorceress held-out 2026-12-03). Log gap 2 min |
| `gate-flapping` | soft: the act gate of one quest toggled between met and unmet 6 or more times within 10 min (`noteGateEval`; the board assesses about every 30 s). Log gap 10 min |

Not yet rows (need the reflex lane, P3): safety latency (verdict to potion) and cancellation latency.

## Hard counters (card autorevert1)
A run that kills the boss but trips a Hard invariant is RED, is read as a bot defect and does not count toward G1 (owner popup 2026-12-24 13:23 kept the potion-not-drunk invariant as is; accepted audit recommendation Q19, docs/decisions.md section 2027-01-01).

Rows with `Hard: true` (potion-not-drunk, life-zero-alive, refusal-storm, xp-frozen, mode-no-exit, corpse-unresolved, no-combat-profile, build-drift, call-stall) are what the flip watcher reverts on. `GET /api/explain` and `d2bot ops status --why` carry `invariants`: per row `name`, `hard`, `count` (lifetime of the process), `since` (first tick of this process, so a restart shows as a new since), `first`, `last`. V: `go test -run InvariantCounters ./internal/bot`. Tool and rule: docs/process/dark-launch.md.

## Oracle use
`Deps.OnInvariant(name, detail)` is called for every logged hit. A lockstep or Proving Ground runner sets it (or reads `InvariantHits()` at the end) and fails the run when anything fired. The hook point is in place; wiring it into `cmd/d2scenario` is a follow-up in the ops-side runner (U: not run).

## Tags
- V: unit tests `go test -run 'Invariant|InvTick' ./internal/bot` (two heroes with different maxLife, drink and chicken lines, kit lists).
- U: threshold values are the review's first numbers (section 7.1) and have not been tuned on live logs; `resupply-in-field` may fire on the portal-back leg of a trip (state is resupplying until the portal is taken). Read the counts for a few days before trusting a row.

False-positive review of the hard rows (2026-11-26, S: from reading the code, no live run):
- `potion-not-drunk`: a drink is counted from the potion events. While an earlier healing potion still works, the fighter holds a same or lower tier drink above the emergency line (`combat.potionEmergencyPct`, `healAllowed`), so a legitimate skip can last up to the effect time and the row needs 8 s. Risk is small; raise `Secs` or read `healNow` into the facts if it shows up.
- `life-zero-alive`: dead is read from the player flags; a hero at life 0 for 3 s before the flag flips would hit. Not seen.
- `refusal-storm`: a hero parked or paused no longer counts refusals (fixed here); idle in town on a hold without being marked parked still counts one per loop and fires after ten. Mark every deliberate hold as parked.
- `xp-frozen`: parked no longer counts (fixed here). Town holds (Andariel hold) are outside the field and reset the stopwatch.
- `corpse-unresolved`: fires after 15 min when the corpse run is queued behind a closed guard or a gold wait (recovery farm). That is a real stall of the corpse, but it can be a deliberate wait.
