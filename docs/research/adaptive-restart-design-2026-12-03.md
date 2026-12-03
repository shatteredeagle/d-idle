# Adaptive game restart: design note (card restartdesign)

> status: proposal, docs only. Nothing here is built or run. Answers BR-7 of the [weekly review](../reviews/weekly/2026-12-03.md) ("67 game exits a day", "cause not diagnosed") and item 7 of the [beta readiness review](beta-readiness-review.md). Target: classic 1.14d on d2d (native, the product backend) and Game.exe under Wine (the oracle); D2R is out of scope.

Tags: V = read in the repo today (file named) or measured by a cited doc, S = another doc says so, U = unverified or my estimate.

## 0. Summary

- There is no single "10 minute restart timer". The exits are the sum of six triggers (section 1). The only one that is a pure timer is the save point, default 20 minutes (V `internal/env/tuning_bot.go`, `bot.savePointMin` 20). The "about 10 minutes" the user sees most plausibly comes from the drought ladder (8 + 2 virtual minutes without a kill, V `docs/knobs.md` `bot.droughtMin` 8, `bot.droughtStage2Min` 2) plus chickens, plus the save point; the log does not break the 67 down (U).
- The save point exists because the game writes the `.d2s` only on Save and Exit (V `docs/soak-analysis.md` 6c, `internal/bot/savepoint.go`). It is a crash-loss insurance, not a memory fix. The memory/fd fix is a separate recycler with a 30 minute floor (V `internal/launch/recycle.go`).
- Time cost of the exits is small (about 0.2 to 2 percent of wall time, section 2). The real costs are lost per-game state, a cut video feed (BR-7's actual complaint) and the xp lost when an exit goes wrong.
- Recommendation: first step is zero-code (break the existing `relaunchBy` counts down per reason from the last soak logs), second step a default-unchanged knob that lets the save point wait while little is at risk (section 6).

## 1. Why the cycle exists today

Every Save and Exit that ends a game logs `relaunch reason=<code> cause=<..>` and counts into the minute line keys `relaunches`, `relaunchBy` (V `internal/bot/relaunch.go`). The seven codes:

| code | trigger (V code) | timer or state | default |
|---|---|---|---|
| `savepoint` | `savePointDue` in `internal/bot/savepoint.go`: in town, no trip, no panel, life >= 50%, no hostile near, no death in 2 min, not mid quest step, `savePointMin` since the last game entry, and XP at risk > 0 | timer, guarded by state | 20 min (`bot.savePointMin`, range 0..120, 0 off) |
| `newgame` (drought) | `droughtStage` in `internal/bot/drought.go`: no kill or XP for `bot.droughtMin` in a field, then leave the area, then a fresh game `bot.droughtStage2Min` later | state | 8 + 2 virtual min |
| `newgame` (dry area, no target) | `freshAllowedFor` in `internal/bot/task.go`: monsters do not respawn within a game, so a cleared area needs a new game (V code comment); floor `freshDryGap` 5 min; after no-gain cycles `route.freshGapSec` 600 s, then `route.freshBlockedSec` 1800 s | state | 5 min floor |
| `newgame` (stall) | `campaignStall` in `internal/bot/stall.go`: `bot.stallWarnMin` 30 virtual min without kill, XP, area entry, purchase or quest step; `bot.stallExitMin` 30 more ends the process (exit 5) | state | 30 min |
| `chicken`, `leave` | combat leaves at the chicken line or when fleeing too long / merc down | state (danger) | not a timer |
| `recycle` | `betweenGoals` in `internal/bot/loop.go` asks `Recycler.Due` (`internal/launch/recycle.go`): `MaxCycles` 500, `MaxFDs` 4000 game fds, `MinInterval` 30 min; restarts the game process | memory/fd | effectively never in a normal run (U, no log shows one) |
| `failsafe-restart`, `gamelost` | failsafe ladder rung 4; process gone | fault | not a timer |

Evidence about why each exists:

- Save point. V: "The game writes the .d2s only on Save and Exit, never on area changes (SAVECHECK on i5, docs/soak-analysis.md 6c), so a crash or kill -9 loses all XP, items, gold and quest progress since the character entered the game" (`internal/bot/savepoint.go` header). V (`docs/soak-analysis.md` 6c): run 1 saw a write at an unidentified trigger 52 s after an area change; the cause is U there, so "never on area changes" rests on the 2 area changes sampled there.
- Memory/fds. V (`docs/leakhunt.md`, worker host, 2026-10-28): Game.exe under Wine gains about +70 ntsync fds the first time an AREA is loaded in a process lifetime (town to Blood Moor and back 57 to 126, five more round trips flat), 30 leave and re-enter cycles in the same process cost 0, a process recycle takes 22 s and drops 126 to 57. Verdict there: "harmless growth", bounded by about 140 areas, limit 524288, recycling is "a safety net, not a necessity". Wineserver fds step with new threads and new areas, no continuous leak (V `docs/leakhunt.md`, WINELEAK section). So the memory reason for a timed restart is weak on Linux Wine and does not exist as evidence for d2d (native, no Wine, S `docs/d2d-backend.md` line 377: RSS from `/proc` of the d2d pid is the health signal).
- Go heap. V `docs/knobs.md` `bot.heapLimitMB` 4096: the bot exits for a supervisor restart above that; normal runs use under 100 MB. This guards the bot, not the game.
- Fresh game as a farming move. V (`internal/bot/task.go` `freshDryGap` comment, Questy 2026-11-26): a dry Blood Moor needs a new game to refill gold and monsters. This is vanilla behaviour (the original game repopulates on a new game), so it follows the tiebreaker "do what the original game does" and is not a defect.
- A restart as a rescue. V `internal/bot/stall.go` header: soaks sat 60 and 167 wall minutes in a town wedge; the stall ladder exists for that.
- Not found: any ADR, probe or review that says "restart every N minutes to keep the game healthy". I searched `docs/` and `internal/` for save point, recycle and restart; the memory/fd evidence argues against it. U: no drill compares a 20 minute run against a 6 hour run of one game on d2d.

Known defects in the exit path (V code, UNVERIFIED live):

1. `savePointDue` has no guard for an unretrieved corpse. The audit (V `docs/sme/audit-bot-vs-human.md` X1) says an offline character keeps only its oldest corpse across a game restart. The code guards `rec != nil` (recovering) and a 2 minute death window only.
2. The sandbox review notes xp at risk 8741 "about half an hour of XP unsaved" at a 20 minute interval and suspects the timer restarts on something other than the last save (S `docs/design/fable-review-2026-11-28/13-sandbox-live-review.md` L9; unresolved).
3. An older build logged a save point as `WARN Save and Exit requested (chicken / leave game)` (same review), so the "67 exits, 27 chickens" count of BR-7 mixes causes (S).

## 2. What it costs in progress per hour

Per exit, time out of play (all U for the real character, numbers from drills):

| path | measured | source |
|---|---|---|
| Game.exe in-process leave and re-enter | 6 s per cycle | V `docs/leakhunt.md` |
| Game.exe process recycle | 22 s on i3 | V `docs/leakhunt.md` |
| d2d relaunch to back in game | about 2.5 s (throwaway character, `--no-save`) | V `docs/d2d-bot.md` line 84 to 87; not with a real save |
| extra: walk back from town to the field, buffs, re-pick of target | not measured | U |

Estimate (formula, not a measurement): `exits/h x (reentry s + walkback s) / 3600`.

- At the save-point default alone: 3 exits/h x (2.5 to 22 s) = 8 to 66 s/h = 0.2 to 1.8 percent.
- At BR-7's 67 exits/day (2.8/h) the same formula gives 0.2 to 1.7 percent, plus the walk back (U, if 60 s: +4.7 percent).
- Unplanned fresh games cost more than their re-entry: 28, 15 and 28 "restarts at the end" in 1200 virtual minutes (V `docs/probes/paladin-uncheated-proof2-2026-12-02.md`; the restarts count excludes planned save points, V `docs/fixrestart.md`), which is 1.4 per virtual hour, and they also reset per-game state.

What is lost besides time:

- Per-game state: quest memory and monsters killed. A save point is refused mid quest step for this reason (V `savePointDue`, `c.spec.camp != nil && len(l.task.pseudo) > 0`).
- Cleared-area progress: a restart refills the area. For a depleted area this is a gain, for a half-cleared one a loss (U, magnitude not measured).
- Video: each exit drops the tap video feed (V `docs/research/beta-readiness-review.md` item 7 citing `docs/tester-live.md` D12). This, not the seconds, is the user-visible cost.
- Failure risk per exit: a failed save point backs off 5 minutes, a failed leave falls back to a stop and a possible save loss (V `internal/launch/recycle.go` Leave comment; V `docs/soak-analysis.md` run 074137, a failsafe restart whose leave failed). Rate not measured (U).
- Benefit being paid for: the at-risk window. At 20 minutes the bot can lose up to 20 minutes of XP, gold, items and quests on a crash. The cost of the insurance should be compared with `crash rate/h x xp at risk` (section 3, T1).

## 3. Candidate triggers and how each is measured

Principle: restart because the state needs it, and log which state. Each trigger names a read that exists (V) or would need one (U).

| id | trigger | measured from | exists | threshold idea (U, tune from logs) |
|---|---|---|---|---|
| T1 | xp at risk | `Player.Exp` minus `SavedExp` (the d2s exp); `xpAtRiskLocked` in `internal/bot/observe.go`, logged as `xp at risk why="save point"` | V | save when risk >= a share of the level span, or max age reached |
| T2 | valuable item at risk | items gained since entry (inventory/stash/belt diff by quality, rune, gem, unique, set); the item snapshot is read for loot already | partly (loot reads exist; a since-entry diff does not) | any unique, set, rune or gem since entry |
| T3 | quest progress at risk | quest flag diff since entry (`internal/questmem`, server-side quest data scanned from the game mappings, V `cmd/d2bot/recycle.go` Regions) | partly | any quest state advanced since entry |
| T4 | process memory growth | RSS of the game pid (`internal/metrics/proc.go` `RSSKB`, V), Game.exe fd count (`launch.CountFDs`, V), d2d RSS (S) | V | slope per virtual hour after warm-up above a per-OS limit, never an absolute number alone |
| T5 | frame or tick cost drift | tick duration p95 per window; on lockstep d2d `clock` `game_ms` vs wall (V `docs/d2d-soak.md`), on Game.exe the frame counter | S | p95 above 1.5x the first-hour value for two windows |
| T6 | stall | existing `campaignStall` (no kill, XP, area entry, purchase, quest step), `bot.stallWarnMin` | V | keep as is |
| T7 | desync / area-state drift | the snapshot disagrees with itself: player area id vs. unit table level, unit count 0 in a field for N reads while XP gains continue, position outside the area bounds, `snapshot read` error rate above a limit | U (checks do not exist; reads do) | 2 independent signs in 30 s |
| T8 | dry area | kills per minute in the area (existing drought and `freshDryGap`) | V | keep as is, it is a game mechanic |
| T9 | crash-risk proxy | `gamelost` and `failsafe-restart` per hour from `relaunchBy` | V | if crashes per hour rise, shorten T1's age cap |
| T10 | oldest corpse | unretrieved body list (`deathlog`, corpse list in memory) | V (deathlog), U (the guard) | never plan a save-point exit while a worthwhile body exists (audit X1) |

How a trigger decision would read (pseudocode, not code):

```
due = inTown && idle && guards(T10, mid-quest, low life, ...)
      && ( age >= capMin                          // hard ceiling, always
        || (age >= minMin && risk(T1,T2,T3) >= riskThreshold)   // something worth saving
        || T4 || T5 || T7 )                        // state needs a clean process
```

Guards stay as today. Only the "age >= savePointMin alone" clause changes, and only behind a knob.

Not recommended as triggers: wall-clock alone (it is what exists), `Cycles` (in-process re-entries are free, V `docs/leakhunt.md`), absolute fd counts (the plateau is per area, V).

## 4. Soak plan to prove a longer interval, per OS

Hypothesis H1: with `savePointMin` at 20, 60 and "age cap 240 with at-risk trigger" a single game process stays healthy (T4, T5, T7 within limits) and progress per virtual hour does not fall, so the interval can be raised without a memory reason. H2: the crash-loss exposure stays under a stated bound.

Arms, same seeds, same character class and build, writes after start 0 (crutch rule), each logged as `writes after start: N`:

| arm | savePointMin | other |
|---|---|---|
| A (control) | 20 | defaults |
| B | 60 | |
| C | 0 (off) plus recycler floors only | no save points; crash-loss counted, not prevented |

Seeds: 5 plus 2 holdout per the metrics rule (V `docs/decisions.md` Current truth, "Metrics"). Length: 8 virtual hours each (Gate 1 ladder), then one 24 h run of the winner (Gate 2 length). Lockstep d2d runs on virtual time, so wall time is shorter; memory growth scales with frames and area loads, not wall time, so the slope is judged per virtual hour.

Per OS (order follows ADR 0032 D2: Linux, then Windows, then macOS; V `docs/adr/0032-standalone-app.md`):

| OS | process | memory read | notes |
|---|---|---|---|
| Linux, d2d (product) | native d2d child | `VmRSS`, `VmHWM`, fds from `/proc/PID` (V `internal/metrics/proc.go`, `launch.CountFDs`) | the primary arm; heavy runs in the 23:00 to 07:00 EST window on the worker host, hidden instance, `tools/live.sh` |
| Linux, Game.exe under Wine (oracle) | Game.exe, wineserver, d2input | fds per process, ntsync count, threads (V `docs/leakhunt.md` method) | only to confirm the known plateau holds over 8 h; judge after warm-up (V: "after ~10 min") |
| Windows, d2d | native child | Working Set and Private Bytes via PerfMon or `GetProcessMemoryInfo`, handle count | U: no Windows soak exists; the Windows build ships (V weekly review) but "Windows is not verified at all" for onboarding (V BR-2); needs a Windows host the user provides |
| macOS, d2d | native child | `footprint` or `ps -o rss`, `vmmap -summary` | U: last in ADR 0032 D2; do not claim anything before a macOS build exists |

Metrics and pass rule (per arm, per OS):

1. RSS or private bytes slope per virtual hour after a 30 virtual minute warm-up, fitted on the late half; pass if below a limit set from arm A's own measured slope plus margin (U, no number exists for d2d; first run only measures). The existing limits are Wine fd limits, `--wine-max-growth-24h` 2000 (V `docs/knobs.md`), and they are U until a 24 h run calibrates them.
2. Tick or frame cost p95 in hour 1 vs the last hour: ratio <= 1.5 (U).
3. Self-consistency (T7): count of snapshot disagreements and read errors per hour; must be 0 or equal to arm A.
4. Progress: XP per hour and milestone time per seed, judged on the seed set, diagnostics not gates (V Current truth "Metrics"); no regression beyond seed noise vs arm A.
5. Exposure: for every arm record `xp at risk` at each exit, `gamelost` count, and in arm C the XP actually lost on each induced or natural crash. A pass needs max xp at risk below the stated bound (U: propose "under 15 minutes of XP at the arm's own rate").
6. Exits per hour by `relaunchBy` reason, so the BR-7 question has an answer in the same table.

A crash drill belongs in arm B and C: one scripted kill of the game at a known age (the existing D10 drill, V `docs/fixrestart.md`, measures `restarts` and `xpRisk` after a kill), to check that a longer interval costs what the model says.

Falsifiers: any slope above limit in arm C that arm A does not show (then a memory trigger T4 is justified and the age cap stays); any T7 event that only appears in long games (then T7 becomes a trigger).

## 5. Open questions

1. What do the 67 exits a day split into? Command (V, existing logs): `grep -c 'relaunch reason=' LOG` per code, or the last minute line's `relaunchBy`. Builds older than the `relaunches` card (TASK-1079, merged 2026-11-27, V `docs/BACKLOG.md`) have no codes; use a recent soak log.
2. Is the 10 minute figure the stream cut (video client reconnect, S `docs/tester-live.md` D12) rather than the exits?
3. Does a Game.exe or d2d save write on anything besides Save and Exit that the bot could rely on (V `docs/soak-analysis.md` 6c leaves one write unexplained; d2d side: d2d rewrites the `.d2s` on every Save and Exit, V `docs/fixrestart.md`)? If d2d can save without a relaunch, the save point could stop being an exit. This needs a fork verb (U, the fork is not in this repo) and the user's go.
4. Does the maintainer of d2d treat in-process area refill (a fresh game without a process restart) as vanilla? U.

## 6. Recommended first step and knob proposal

Step 1 (no code, one session, offline): answer BR-7 with data. From the newest soak and sandbox logs count `relaunch reason=` per code and per hour, the `xp at risk` value at each `savepoint`, and the age at each exit. Put the table in the card result. If chickens and fresh games are most of the 67, the save point is not the problem and the proposal below shrinks to T10 and the log fix.

Step 2 (small card, bot code, default unchanged): let the save point wait while little is at risk. Proposed knobs in `internal/env/tuning_bot.go` (generated into `docs/knobs.md`):

| knob | default | range | meaning |
|---|---|---|---|
| `bot.savePointCapMin` | 0 (= use `bot.savePointMin`, behaviour unchanged) | 0..240 | hard ceiling: the age at which a save point is due regardless of risk; must be >= `bot.savePointMin` or 0 |
| `bot.savePointRiskPct` | 0 (off, unchanged) | 0..100 | percent of the current level's XP span; from age `savePointMin` the save point is deferred while xp at risk is below it and no unique/set/rune/gem or quest advance was gained since entry, until age `savePointCapMin` |

Both zero is today's behaviour byte for byte. Shipped on by default to the canary would change behaviour, so this card ships dark (`ship: dark`, `[dark-launch]` in the descriptions and a row in `data/darklaunch.json`, V `AGENTS.md` dark-launch rule) until the section 4 arm B passes on Linux d2d. The card must also add the T10 guard (no save-point exit with a worthwhile unretrieved corpse; this is a defect fix, not a policy change, and may ship on), and a log field `age` and `riskXP` on every `relaunch reason=savepoint` line so the next review has the data.

Build flexibility: the risk threshold is per level span from the plan data, not a class literal; the test runs against the Sorceress and one other class (V `AGENTS.md` build flexibility).

Step 3 (only after step 2 data): memory and desync triggers T4, T5, T7 as read-only counters first (log, no restart), then wired to the recycler. Windows and macOS runs wait for their builds and hosts (section 4).

Not proposed: raising `bot.savePointMin` alone. It is a blunt move that trades a measured, small time cost for an unmeasured crash-loss increase, and the same knob (range 0..120) already allows it per instance.

## 7. Sources

- Code (V, read today): `internal/bot/savepoint.go`, `internal/bot/relaunch.go`, `internal/bot/drought.go`, `internal/bot/stall.go`, `internal/bot/task.go` (`freshAllowedFor`), `internal/bot/loop.go` (`betweenGoals`), `internal/launch/recycle.go`, `cmd/d2bot/recycle.go`, `internal/env/tuning_bot.go`.
- Docs (V): `docs/knobs.md` (section 8 save point, rows cited), `docs/leakhunt.md`, `docs/fixrestart.md`, `docs/soak-analysis.md` 6c, `docs/d2d-soak.md`, `docs/d2d-bot.md`, `docs/probes/paladin-uncheated-proof2-2026-12-02.md`, `docs/research/beta-readiness-review.md`, `docs/reviews/weekly/2026-12-03.md`, `docs/sme/audit-bot-vs-human.md` X1, `docs/design/fable-review-2026-11-28/13-sandbox-live-review.md`, `docs/decisions.md` Current truth, `docs/adr/0032-standalone-app.md`.
- No web sources were used.
