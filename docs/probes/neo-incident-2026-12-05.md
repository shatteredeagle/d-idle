# Neo incident 2026-12-05 12:30: a surrounded Paladin that did not swing

> status: current analysis of one owner report (card neoincident, TASK-1890). Evidence: the Neo's bot, viewer and launcher logs copied to the lab (read-only), the Neo's process and power state read over ssh (read-only, nothing started or stopped), the code of origin/main. Not reproduced yet: the proposed cards carry the reproduction test.

Tags: V verified (say how), S source-read, I inferred, U unverified.

## What the owner saw

The d.idle.app build 3 on the Neo (bot commit d3900e8, the 0.1.4 bundle bot), hero Doofer, a clvl 8 Paladin, Underground Passage Level 1 (area 10). About 12:30 EST the hero stood against a wall, surrounded, took damage and did not attack for about 15 s, then recovered and killed the pack. The viewer overlay read "gap p95 199 ms, hitches 174" (the dashboard's video feed stats, not a bot number).

## Timeline (V, d2bot.log lines 9296 to 9402; all times 12:xx EST)

| Time | What the log says |
|---|---|
| 29:59.6 to 30:05 | emergency town portal trip done; back to field; arrival at (507,68) in area 10, life 128/132 |
| 30:08.9 to 30:25 | arrival crowd of 10 (Plague Feast the Jagged, a Vile Hunter-class boss, and its pack): reflex drink at 57%, crowd-retreat at 30:09.4 (life 66 to 44), merc dies 30:10.4, fights of 2 to 4 s with 4 to 5 casts and 0 kills, boss killed 30:25.5 |
| 30:27.46 | safety decision `crowd-retreat` (crowd 8, life 87/132). The 15 s safety action (`carryOut`, `internal/bot/loop.go`) starts here |
| 30:27.5 to 30:39 | every 2 s the same four lines: `combat crowd: stepping away` (to (482,49), (478,54), (480,50) ...), `nav stuck pos (490,57) wp (490,58)`, `nav stalled by monsters, yielding` (near 8). The hero never leaves (490,57). Life 70, 53, 41, 43, 56, 61 (belt and one potion drunk at 29.6 and 31.8). 31.9: `potion: not drinking because chose crowd-retreat first life=41%`. No `combat fight.tick`, no attack line from 29 to 39 |
| 30:42.46 to 42.76 | the 15 s safety context expires (27.46 + 15 = 42.46). Seven fight records are logged within 0.3 s: sec 3 (ticks 20, 5 attacks, the innermost, end error), then ticks 0 with sec 5, 7, 9, 11, 13 (end error), three `combat pinned: evasive moves go nowhere, fighting in place` lines, and `safety action failed action 6: context deadline exceeded` |
| 30:43.9 on | the nested stack is gone, the fighter fights in place: kills at 44.7, 47.0, 50.8, 52.2, 53.7, 56.0, pack cleared 30:56.0 |

Earlier at 12:29:13 the dashboard paused the game ("paused: the game is frozen", resumed 12:29:19, pausedMin 0, auto false): a normal owner or viewer pause, 5 s, unrelated (V: the lines are 5 s apart and the hero was in the field both sides).

## Cause (V from the log, S from the code): a fight inside a walk inside a fight

The wall clock was not compressed. Six `fight.tick` records with sec 13, 11, 9, 7, 5, 3 and ticks 0 are not six fights run at once in 0.2 s: they are six fights NESTED inside each other, started 2 s apart (30:29.7, 31.7, 33.5, 35.5, 37.5, 39.5), each logged only when it returns (the log is written in a `defer`), and they all returned when the one 15 s context died at 30:42.5. The ascending order of sec in the log is the order of unwinding, innermost first. The 2 s spacing is the nav stuck timer (the `nav stuck` lines at 29.15, 31.43, 33.46, 35.31, 37.07, 38.94 are the six starts). The chain, per level (S: `internal/combat/fight.go`, `crowd.go`, `internal/nav/walk.go`, `internal/bot/yield.go`):

1. `fight` step 1 (survival) sees `crowd-retreat` and calls `f.Act`, which is `crowdAct` -> `retreatStep` -> `evade` -> `move` -> `mv.GoTo` (a nav walk to a point 11 subtiles away).
2. The hero is wedged by eight monsters at (490,57), so the walk makes no progress; after 2 s nav logs `nav stuck` and, because monsters are near, `nav stalled by monsters, yielding` and calls the Yield hook (`PackYield` -> `Fighter.Clear`).
3. That `Clear` starts a new `fight`, whose first tick again sees the crowd, chooses `crowd-retreat` and goes to step 1. The nested fight never reaches the attack code, so attacks stay 0 and the hero is hit for 12 s.
4. Nothing bounds the depth: `maxYields` is per walk (each nested walk has its own count), and the pin counter in `evade` (`pinned`, 2 no-op moves) is only updated when `f.move` RETURNS, which it does only when the 15 s context dies. The three `combat pinned` lines appear at the unwind, not before.
5. The innermost level (sec 3) was the only one that fought (5 attacks); it did so because its own walk had used up its yields. When the context died, the pins were set, `mayEvade` turned false for 8 s and the next fight swung.

The same signature (ticks 0, sec rising 2 to 13, end error, within 0.3 s) occurs three more times in the same 14 h log: 23:03:08 (a town-portal safety action, "d2d portal: context dead, not clicking" seven times), 09:35:59 and 10:00:33 (V: grep of `"ticks":0` records). So this is a repeating defect of the bot, not a one-off of the laptop.

Why the hero could not step away is not isolated (U): eight hostiles within 8 subtiles at a wall or in a one-tile corridor; `awayPoint` found a target, the click was issued, the character did not move. The log has no map around (490,57).

Order of the safety ladder (I): at 41% `potion: not drinking because chose crowd-retreat first`: the retreat was chosen because `CanRetreat` was true (a target point existed), although two retreats in a row had left the hero on the same subtile. `canRetreat` looks at the pin flag only, which is set at the unwind.

## Was the process starved? App Nap and QoS (answer: no evidence, not the cause)

- V: the bot's log has no gap: the longest silence inside 12:30:00 to 12:31:00 is 3.3 s (30:39.2 to 30:42.5), and that is the repeated-line collapse (`last line repeated input path times 4 in 3 s`) of a normal fight, not a stall. Every `nav stuck` follows the previous by 1.8 to 2.0 s. A starved process would show a gap and then a catch-up; the nested stack has the exact cadence of a running one.
- V: the viewer log (`d2dview`) has 5.8 fps and normal grab time in the window 12:30:34 to 12:30:44 that contains the stuck stack. Its low-rate windows (12:30:03 to 12:30:13, 1.9 fps) coincide with the zone load at 12:30:04.9 and with idle scenes (other idle windows read 0.0 fps over 877 s), so they are not evidence of a stall.
- V (read-only on the Neo, 12:35): `pmset -g assertions` shows no assertion owned by d.idle; a `caffeinate` for another pid (28152, not in the d.idle process list; U who started it) holds PreventUserIdleSystemSleep, so the machine did not sleep. The d.idle processes run: `d.idle-menubar` (pid state Ss, nice 0, pri 46), `didle --console`, `d2dview`, `d2bot` x2, `d2d` (all nice 0, pri 31). `top`: load 3.6 to 4.6 on 6 cores, 59% idle, PhysMem 7571M used of 8 GB with 2278M in the compressor (U: memory pressure is real on this 8 GB laptop; not shown to matter here).
- S, Apple behaviour: App Nap applies to applications, not to plain command-line children, and the cadence above shows the bot ran. I did not run `taskpolicy` (it can change a process) and did not read QoS classes (U). The overlay's `gap p95 199 ms, hitches 174` is measured in the dashboard page (browser side, a viewer stat); it does not describe the bot process.

Decision on the Mac fix: NOT justified by this incident. A power assertion or `beginActivity` in the menubar helper would not have changed a single line above, and I made no change to `release/macos/menubar/main.swift` or `cmd/didleapp`. If App Nap or scheduling starvation is suspected on a future report, card 1893 adds the evidence that would settle it (a scheduling-gap watchdog line in the bot log).

## What current main (origin/main) does differently

| Part of the incident | Main | Still happens? |
|---|---|---|
| Nested fight under a retreat walk | no change (`internal/combat/fight.go`, `crowd.go`, `internal/nav/walk.go` carry no depth guard or re-entry flag) | YES |
| Pin set only at the unwind | unchanged (`evade`) | YES |
| `potion: not drinking because chose crowd-retreat first` | `crowdDecide` puts the potion first only while a boss staging portal is open (`in.Staged`, card bossbehaviour) | YES here (no staging portal) |
| Yield hand-over | rounds continue while the pack loses units or life (`bot.yieldStaleRounds`, `yieldMaxRounds`, card engagefix) | irrelevant: the Clear never swung |
| Target choice (`out of melee reach, attacking nearest Vile Hunter` at dist 11 to 12, Plague Feast as the boss) | monrange (merged) types the shooter class; blocked swings demote a target after N swings without life change (navstall, `commit.blockedSwings`) | not part of this chain: the boss died at 30:25.5 |
| Nav no-progress at one spot | navstall adds a typed `nav_no_progress` park for a board step cancelled twice at one spot (a watchdog on board steps, not inside a safety action) | YES: the stuck walk is inside a 15 s safety action |

## Proposed cards (To Do, not pulled; ids 1891 to 1894)

- TASK-1891 nestfight: no fight inside a retreat walk. The walk started by `evade` carries a no-yield mark (context value or a flag on the Fighter) and `Clear` refuses a nested fight while `fight` is running on the same Fighter (depth counter). Offline test with `mem.Fake` and a mover whose `GoTo` calls Yield: depth never above 1, the first swing within the normal time, for the Paladin (melee) and the Sorceress.
- TASK-1892 pinfirst: a retreat that did not move the hero counts at once (count before the walk returns, pin after the first no-op when 5 or more hostiles are adjacent) and the step-away walk gets its own 3 s deadline instead of the 15 s safety context; with a failed retreat in the last 5 s the drink comes before another retreat. Two builds.
- TASK-1893 stallwatch: a bot-loop scheduling-gap line (`sched: late tick`, gap over 1 s) and an invariant line `nested fight depth N` so the next report separates a starved process from a logic loop; macOS only prints the assertion list once at start.
- TASK-1894 arrivalcrowd: the back-to-field portal returned into the same pack (arrival crowd 10 at (507,68), life 66 to 44 in 0.1 s, merc dead at 30:10): S, the ladder had `act gate unmet: carry 4 healing potions of 6, 7 under level 15` at 30:42. A hold for the return trip (wait for life and the pack to leave) is for the owner of the town trip rules to size; card is a question, not a fix.

Unverified: whether 1891 alone removes the 15 s stall on the Neo (needs a live Paladin in a pinned crowd; the lab can set the position and the crowd with the SETUP cheats on a throwaway hero).
