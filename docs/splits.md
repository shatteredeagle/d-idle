# Run splits and snapshots

> status: current (card splits, 2026-12-03). User directive 2026-12-03: quest-triggered splits so full runs compare section by section; a character snapshot per split so a test can resume the hero there. Builds on the per-act segments of [probes/actmetrics.md](probes/actmetrics.md) (`d2scenario acts`), it does not replace them: acts are cut by area, splits by quest.

## Split table (data)

`internal/splits/splits.json`, schema `didle.splits/1`, loaded strictly (unknown key, duplicate id or quest, empty field: error). One entry per split: `id`, `title`, `quest` (the task-layer quest id the quest reader reports), `optional` (may be skipped). Order in the file is display order. Acts 2 to 5 are present with an empty list: add rows there, no Go change. Act 1 today: `den` (den_of_evil), `cain` (search_for_cain), `blood_raven` (sisters_burial), `countess` (forgotten_tower, optional), `smith` (tools_of_the_trade), `andariel` (sisters_to_slaughter). A test checks the ids against the `task.Q*` constants. No class, build or quest literal is in Go; the tracker and the tool are class-agnostic (tested with two tables, and the CLI test with two result sets).

Trigger: the quest reads done (`task.StageDone`) in the quest reader view polled by `pollQuests` (every 15 s), never area entry. Caveat (U): Cain "rescued" is the `search_for_cain` quest done, which the reader may set only when the report to Akara counts; if the live word differs, change the quest id in the table.

## The `split` log line

Emitted by the bot (`internal/bot/splitlog.go`) as bot log message `split`; ships ON, pure logging. One line per split, once per difficulty. Keys:

| key | meaning |
|---|---|
| `id`, `quest`, `act`, `diff` | split id, quest id, act, difficulty (0 normal, 1 nm, 2 hell) |
| `min` | GAME minutes: the count of `minute` lines so far (the unit of `d2scenario acts`; one per virtual minute, V in actmetrics). Accelerated runs count game time, not wall time |
| `dmin`, `dkills`, `ddeaths`, `dpotions`, `drestarts` | change since the previous split of the same difficulty (since run start for the first) |
| `clvl`, `kills`, `killsGame`, `deaths`, `potionsUsed`, `gold` (carried plus stash), `restarts` | totals; `kills` is the lifetime count on the character, `killsGame` since the process started; same counters as the minute line |
| `saved` | true: the bot had d2d write the character file right after this split (knob `bot.saveAtSplit`, below); false for `pre` splits, game.exe runs, `--no-save`, a failed verb |
| `pre` | true: the quest was already done at the first reader poll (earned save, restart); deltas are 0 and the split is not this run's time |

Cross-check against a table derived from the minute log: `min` of a split equals the number of `"msg":"minute"` lines before the split line (the reader poll is up to 15 s late, so equal or one more minute than the minute the quest flag flipped, U). Run label and seed are not in the log; they come from the run record (`results.json` tags: CHEATED, IMPOSSIBLE, SETUP-EQUIPPED or a `gear_tier=` tag, EARNED).

Not logged: kills or deaths for a hero reloaded from a snapshot restart at the saved totals (kills are lifetime; `deaths` and `minute` count from the process start, so deltas of the first split are since the resume).

## Comparison tool

`go run ./cmd/d2splits compare [-baseline NAME] [-diff N] [-json] NAME=results.json[,results.json...] ...`

Each argument is a set (one column of comparison: scenario, class and build over seeds); the first is the baseline unless `-baseline`. The bot log of each result is `<id>_<class>_<seed>.bot.log` next to the results file (same rule as `d2scenario acts`). Per set: label (a set with any CHEATED or IMPOSSIBLE run says `mixed, CHEATED n/m (mechanics only)`, all cheated says `CHEATED (mechanics only)`; never use those numbers as evidence about play), then per split: seeds reached out of n, medians over the seeds that reached it of `min`, `dmin`, `vs_base` (min minus the baseline median), clvl, kills, `dkills`, deaths since previous, potions, gold, restarts. An optional split that a run did not reach while it reached a later one prints `skipped`; any other missing split is `-`.

## Snapshots

Why they are weaker than they sound (V by `internal/bot/savepoint.go` header and docs/soak-analysis.md 6c): the game writes the `.d2s` only on Save and Exit, not when a quest completes. Copying the save folder at the split instant therefore gives the PREVIOUS save, not the split state. A clean snapshot is the first save after the split: the bot's save point (Save and Exit in town, default every 20 game minutes, `bot.savePointMin`) or a planned stop. The manifest records `lag_min`, the game minutes between split and save, and the snapshot is labelled with the game minute of the split, so the hero is up to one save interval past it. With the d2d backend it is exact: see "Save at split" below. For game.exe (no control channel) two ways to make it exact remain, neither done here: (1) a knob that forces the save point right after a table split (small change in `savePointDue`, default 0, a `[dark-launch]` row in `data/darklaunch.json` because it adds a restart); (2) a fork verb that writes the save on demand (private fork, not touched; would be a lab verb and INSTRUMENTATION). Until then a harness captures after the first `Save point` line that follows a `split` line.

Reuse: a snapshot IS a lab hero corpus entry (`internal/scenario/herosave.go`, `pre.from_save`, hash-verified staging), so the staged-run resume path of docs/research/fixed-loadouts-2026-12-02.md section 3 applies unchanged. Commands:

- `d2splits snapshot -run R -split S -class C -hero H -label L -save <instance save folder> [-clvl -min -lag -seed -fork -commit -resumed]` copies every file of the save folder (hero, shared stash, mercenary and quest state are all inside those files; U: the d2d keeps no other state) to `$D2_COLD_DIR/splits/<run>__<split>/` and writes `manifest.json` (clvl, game minute, lag, label, seed, fork pin, bot commit, file hashes, `resumed_from`) and `set.json` (the corpus manifest). It refuses a root inside a git work tree, an existing snapshot (never overwritten) and a missing label.
- `d2splits restore [-root DIR] [-log docs/probes/test-characters.md] KEY INSTANCE SAVEDIR` verifies the hashes and copies into the save folder of a HIDDEN instance (i1 to i5, never i0); refuses any hero not in `internal/splits/snap/throwaway.json` and any target folder that already holds another hero; appends one provenance line (`resumedFrom <run>/<split>`) to the test-characters log. The run then declares `pre.from_save: <key>` with `PG_HERO_CORPUS=<root>`.
- `d2splits prune [-keep 12] [-days 30] [-n]` is the retention: newest N per run and an age limit.

Provenance: a snapshot inherits the label of its source run (EARNED becomes provenance lab-played, SETUP-EQUIPPED setup-equipped, CHEATED and IMPOSSIBLE stay). A run resumed from it takes its setup tag from the corpus provenance (`ApplyStaged`), so a CHEATED source makes every resumed run CHEATED, and its result carries `save_run` (`corpus:<key>@<hash>`) and `from_save`, which `compare` prints as `resumed from`. A snapshot of an EARNED source taken at a save point is a played clone; a snapshot after a gear verb is never EARNED.

Storage: game files are never committed or hosted (decision D4): the root is under the cold dir (`D2_COLD_DIR`, `tools/env.sh`), nothing is written to the repo, `Capture` refuses a root inside a work tree.

### Save at split (d2d backend)

Knob `bot.saveAtSplit` (default 1, ships ON; the lab-only default is not expressible in the knob system, and the verb only writes the file Save and Exit would write, with no state change, so no dark launch is needed). On a `split` with `pre=false` the bot calls the d2d control verb `save` (`d2dctl.Client.Save`, 2 s timeout, never blocks play beyond that) and logs `split save ok`, `split save failed` (with the error) or `split save skipped: no d2d control channel`; the split line then carries `saved=true|false`. `Deps.Saver` is wired only for the d2d backend and not with `--no-save`; game.exe/Wine is unchanged (`savePointDue` still applies). Background and limits: [research/fork-save-verb-2026-12-03.md](research/fork-save-verb-2026-12-03.md). Several splits in one poll share one save.

`d2splits snapshot -log RUN.bot.log [-diff N] -split S ...` reads that split's line: `saved=true` forces `lag 0` (and fills clvl and game minute when not given); `saved=false` keeps `-lag`. Without `-log` nothing changes. V live (probes/split-restore-2026-12-03.md): d2d answers `ok` at the moment the quest flag flips and the quest word is already in the written file (snapshot `.d2s` at the Blood Raven split holds the done word `0x2011`, clvl and gold equal the split line).

### Automatic capture and early stop (the Proving Ground runner, card splitrestore)

The bot cannot know the cold dir, so the runner does it (`cmd/d2scenario/splitwatch.go`): `exec-one` tails the bot log of its own run, and on every non-pre `split` line with `saved=true` it copies the instance's d2d save folder into a snapshot (`snap.Capture`, lag 0, label = the run's setup label after the staged hero's provenance is applied; a run with no label captures nothing). Root: `$D2SCEN_SNAP_ROOT`, else `$D2_COLD_DIR/splits` when that directory exists (mounted), else `$PG_SNAP_FALLBACK`, else `~/d2d-lab/splits-cold` on the worker host (the runner prints which and why). A split with `saved=false` takes no snapshot and says so. Never overwrites, never in the repo. Env (lab only): `D2SCEN_SPLIT_CAPTURE=0` off, `D2SCEN_STOP_AFTER_SPLIT=<id>` stops the bot (its own SIGTERM save and quit) once that split is captured. A stopped run still writes its result file and the `run` summary (`results.json`): status BLOCKED, reason "stopped by request after split X: not judged" (the same class as a run cut before its budget), `virtual_min` = the minutes it played, so `d2splits compare` reads it like any other. A resumed run records `resumed_from: <run>/<split>` (read from the corpus entry's `manifest.json`; empty for a hand-made entry) next to `save_run`; `compare` prints both.

An external stop writes a result too (card runresults, `cmd/d2scenario/stop.go`): SIGTERM or SIGINT to `exec-one`, or its wall cap, cancels the run (the bot gets its own SIGTERM save and quit) and the result is BLOCKED with reason "stopped by request (...)" or "wall cap reached", `not judged`, `writes after start: N` (unknown when the ledger cannot back a count), the last three `split` lines of the bot log (or "no split reached"), and `virtual_min`. A signal to `run` (the parent) forwards SIGTERM to the running children and gives every run not yet started a BLOCKED "stopped by request before start" row, so `results.json` is still written. V offline by `cmd/d2scenario/stop_test.go` (real SIGTERM to a test subprocess); not yet seen with a live run (U).

`d2splits compare` also takes a bare `RUN.bot.log` (`-label` names its label) for runs that were stopped by hand and never wrote a result. `d2splits restore` accepts the target word `lab` (a Proving Ground or scratch directory) in addition to i1 to i5; the lab target takes runner-named heroes (`Pg...`), a live instance never does. The runner itself resumes through `pre.from_save: <key>` with `PG_HERO_CORPUS=<snapshot root>`.

Results of the live proof: [probes/split-restore-2026-12-03.md](probes/split-restore-2026-12-03.md).

## Not done

- Smith and Andariel snapshots of an earned run (an earned Paladin never reaches them yet, see the probe doc). The quest words of Cain and Countess in a real game are U.
- Game.exe has no control channel: no exact snapshot there (see "Snapshots").

## State split before_andariel (card splitbandy, 2026-12-08)

`before_andariel` is the one split that is not "quest turned done": a `when` object in `splits.json` (`after`, `before`, `min_clvl`, optional `area`) makes it fire once when Blood Raven is done, Andariel is not, the hero is clvl 18 or more and stands in area 1 (the act 1 town). The bot's `saveAtSplit` then writes the character file and the runner's auto-snapshot (`splitwatch.go`) captures it like any other split, so a finished earned run keeps the hero just before the fight (key `<run>__before_andariel`). U: the first live earned rerun shows whether the bot is in town at clvl 18 before it walks into the Catacombs; a run that levels up inside the Catacombs never fires it. Tests: `TestStateSplitBeforeAndariel` (shipped table and a second table). The `smith` split still waits on its quest word (not changed here).

