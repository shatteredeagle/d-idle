# Standing route sweeps: prove every Act 1 and Act 2 quest and area

> Act 2 segments are regression evidence, never progress toward "Act 2 proven" (freeze, per-act rule 2027-01-01; "act proven" = earned entry to Act 3). Act 1 segments are unaffected.

> status: current (card sweepnight, owner decision 2026-12-04). Tags: V = seen working in this run or a log, S = derived or offline, U = not shown. The coverage matrix is generated: [route-coverage-2026-12-04](../research/route-coverage-2026-12-04.md). The first run is [route-sweep-first-2026-12-04](../probes/route-sweep-first-2026-12-04.md). Rules that bind a measuring card: [variable-control](variable-control.md) and [labels-and-claims](labels-and-claims.md).
> Window text superseded 2027-01-01 (owner): the worker host is open all day (docs/decisions.md section 2027-01-01).

## 1. What it is for, and what it is not
The long 24 to 72 hour soaks start only after Act 2 is proven. The sweeps guard it a stretch at a time, every night, on many fresh seeds, and keep a trend: navigation errors, quest bugs (a step stalled, a hold refused, a hand-in failed, the board never started the chunk), parks and stalls. A kill of the boss is the goal of a boss segment; deaths and potions do not matter, behaviour failures do (memory d2-solid-build-definition).
- Every run is EXPLORATORY and SETUP before the run (level, gold, quest and waypoint words, the fixed gear tier of the level), through the ledger, `writes after start: 0` (the `no_writes` assertion). Act 2 segments also have a CHEATED position (a field start inside Lut Gholein, as the drills have: a hero cannot be saved in Act 2 without a played save). Route evidence only: never a claim about a solid build, a balance number or a release gate. The seeds (700 to 799, `data/seeds/heldout.json` key `sweeps`) are regression seeds, reusable, never held out.
- The clock is virtual minutes; wall minutes are a VOID cap only (a run cut by it is VOID and is run again with the same seed).

## 2. The data (everything is a row, no skill or class in Go)
- `data/sweeps/coverage.json`: every Act 1 and 2 quest (board id, task id, quest word index, giver, areas, who starts it, steps, expected waypoint, hold rules, evidence V/S/U with a note) and every area (id, name, log name, waypoint, roles, evidence, `Entered` count). `d2scenario sweep check` (and `go test ./internal/sweep`) cross-check it against the quest board, questspec chains, the campaign spine, the Act 2 plan, `areas.json` and the waypoint table, so a new quest or area breaks the test until it has a row.
- `data/sweeps/segments.json`: one row per stretch: start (mode town or field, level per class, gold, quests done, waypoints; the gear tier is the highest tier whose level the hero has, none below clvl 10), goal (`quest_done`, `area_reached`, `boss_killed` or `item_held`), who starts it (`tap` the player's board tap, or `auto` the board itself), virtual-minute budget, wall cap, failure classes. A segment the bot cannot do yet is `status: unsupported` with a `reason`: that reason is a finding, the run prints it every night, and the coverage page lists it. Two classes are always checked (Paladin and Sorceress); a level that differs per class is data (`{"default": 4, "sorceress": 6}`).
- `docs/research/route-coverage-2026-12-04.md` is rendered from both files: `d2scenario sweep coverage-md -out docs/research/route-coverage-2026-12-04.md`.
- To add a quest or a stretch: edit the two JSON files, run `go test ./internal/sweep ./cmd/d2scenario`. To make a Normal Act 3 sweep later: add its quests, areas and segments the same way (the matrix is Acts 1 and 2 only today: `Check` asks areas.json for acts 1 and 2).

## 3. The runner: `d2scenario sweep`
```
d2scenario sweep check                       # data consistency (also in go test)
d2scenario sweep gen -out DIR -class all     # the Proving Ground rows of the supported segments, one file
d2scenario sweep run -root ROOT [-id a1.,a2.radament] [-act N] [-class Paladin|Sorceress|all] [-n 20] [-window K] [-parallel 2] [-dry-run]
d2scenario sweep classify -segment a1.den -class Paladin -seed 700 -result R.json -log BOT.log
d2scenario sweep report -root ROOT [-date D]  # re-render a night from its outcome files
d2scenario sweep trend -root ROOT
```
- `run` builds one row per segment and class, then one `d2scenario run` child per (segment, class, seed) with its own output dir `ROOT/DATE/<segment>/<class>/s<seed>/` and its own `D2BOT_NAV_DUMP` dir (the nav dump of every failed exit). A watcher tails the child's bot log and stops it the moment the goal line shows (`Quest done: <task>`, `Entered <area>`, `boss run boss=X killed=true`), so a quick goal does not burn the budget; an `item_held` goal has no log line and runs to its budget.
- RESUME: every finished run writes `outcome.json`; running the same command with the same `-root` and `-date` keeps the judged runs and repeats only the harness VOIDs. An interrupted sweep (SIGTERM) leaves the finished ones.
- The seeds of a night are a window of `-n` of the registered 100 (default: by the day, so consecutive nights differ and the set repeats after 100/n nights); the weekly takes all (`-n 100`). Default class: the first of `segments.json` (Paladin); `-class all` runs both.
- JUDGED BY THE RUNNER: `classify` reads the result and the bot log. Classes: `done` (the goal line was seen, or the assertions are green), `nav` (no exit to that level, cut off, no path, a failure map was written; the dump paths are in the outcome), `quest` (a hand-in, hold, step or auto-start failure, a park that is not a gate, or no tap made), `park` (a readiness, danger or kit gate that did not lift), `death_loop` (5 or more deaths and no goal), `timeout` (the budget ran out with no failure line: pace or combat, not navigation), `harness` (VOID: no result, slot or runner failure, wall cap; counted apart, never in the rates). Unsupported segments are listed, not run.

## 4. Output, trend and alarm
- `ROOT/DATE/results.json` (all outcomes), `ROOT/DATE/report.md` (pass rate per segment and class with the change against the last row, the failure catalogue with seeds and dump paths), `ROOT/trend.jsonl` (date, commit, segment, class, n, done, rate, failed by class, void, seed range; the night's rows are replaced on a resume), `ROOT/alarm.txt`.
- ALARM: a segment whose pass rate fell by 15 points or more against its last earlier row (`sweep.RegressionDrop`) prints `SWEEP ALARM ...` and is appended to `alarm.txt`. `tools/sweeps/nightly.sh` hands the last lines to `$SWEEP_ALARM_CMD` when set (the ops copy points it at the status board hub note, `agentstatus.py hub note ...`, or at the needs-you line); nothing else, no phone webhook.

## 5. Running it
- `tools/sweeps/nightly.sh [sweep run flags]` on the lab host (a Proving Ground builder: lab d2d lockstep slots through `tools/d2dslot.sh`), niced to 19, builds the two binaries and sets the environment `tools/provingground/run.sh` sets (`PG_D2D_BIN`, `PG_DATA`, `PG_DIR`; host values live in the environment, never in the repo). Always start it through `tools/agentrun.sh <agent> [--ttl SECS] -- tools/sweeps/nightly.sh ...`.
- Nightly: `tools/sweeps/nightly.sh -n 20 -parallel 2` (Paladin, Acts 1 and 2). Weekly: `tools/sweeps/nightly.sh -n 100 -class all -parallel 3`. One stretch: `-id a1.andariel -n 20`.
- Cost (V from the first run): see the probe doc; a run is a few wall minutes at the lockstep speed-up, so 16 segments x 20 seeds is a night of several hours at 2 slots: the lab host's capacity check and the slot admission decide, not this tool.
- Schedule proposal (not installed by this repo): the Linux lab host, a user cron or systemd timer inside the 23:00 to 07:00 EST window: `30 23 * * *  cd <synced worktree> && tools/agentrun.sh sweepnight --ttl 25200 -- tools/sweeps/nightly.sh -n 20 -parallel 2`. The Mac mini lab: the user-level launchd agent `tools/sweeps/com.didle.sweepnight.plist` (goes to `~/Library/LaunchAgents/`, 02:30 local, a checkout of main of its own, never inside `~/didle-0.1.4`, which holds the soaks), once the maclab card's dispatcher and shims are merged (docs/research/mac-lab-fleet-2026-12-04.md).

## 6. Dead ends and open points
- A hero cannot start an Act 2 segment from a town start: the setup builder has no "Act 2 town" save; Act 2 uses the field start in town 40 (position CHEATED). The staged-tier snapshots (card stagedtier) would give played saves at each split and remove the position write.
- `a2.assemble` and `a2.duriel` are unsupported (items cannot be given with a gear tier; no hover-scan verb for the Staff altar): see `segments.json`.
- The Act 2 splits (`internal/splits/splits.json`) are new and U until a run shows a `split` line for them; the sweep goal uses the `Quest done:` log line, not the split.
