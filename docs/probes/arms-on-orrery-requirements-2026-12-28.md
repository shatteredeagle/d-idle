# Requirements for running the d.idle lab arms on Orrery

> status: draft input note (card armsorrery, TASK-76082), 2026-12-28. Docs only, read-only investigation, nothing started or stopped. Partial: every `U` is an open item. Consumer: the arms-migration doc in the Orrery repo. Nothing moves yet; the rollback path is the current path.

Tags: **V** = read in a file or a command output this run (path given), **U** = unverified or a guess. "The worker host" is the 16-thread gaming desktop that runs the arms; hostnames and home paths are left out on purpose (paths are `~`-relative or repo-relative).

## 0. Standing rules that bound everything below

- Nothing moves until the owner says go; the lab lane trial is one arm, non-critical, with the d.idle coordinator's agreement (V: owner goal note in the lab lead's memory, 2026-12-28). Nightlies stay outside any Orrery pause (V: same note). A failed Orrery job must never block a running arm; the current path is the rollback (brief; V for the brief text).
- Orrery pilot order today: lab lane build/test only, "game arms, nightlies, slotkeeper stay off Orrery" (V: pilot lane-order memory, 2026-12-28; `docs/pilot-lane-lab.md` in the Orrery repo).
- Owner load rule on the worker host: full use, 24/7, until revoked; still nice 19, hidden instances, never instance i0, the CPU reserve wrapper, and pause everything if a game runs or the owner's desktop stalls; the older floors (start below 12 five-minute load, stop above 14) stay as the safety rail (V: memory `worker host-gaming-load-budget`, updates 2026-12-20 and 2026-12-27).

## 1. Summary table

| kind | launcher | concurrency | resources (per arm) | longest run | pause behaviour today | Orrery fit |
|---|---|---|---|---|---|---|
| A. Single Proving Ground run | `tools/provingground/run.sh` (one scenario) via `tools/agentrun.sh`, by hand | 1 to a few; `tools/d2dslot.sh` slots 0..3 free, 4+ need a 10 s host check | headless engine process (no display), about 1.5 cores, 35 MB RSS seen, slot dir 3-7 GB while alive | tens of minutes to hours; ttl set by the caller (U) | none built in; the lane lead stops by hand | Good first trial: short, one result file |
| B. Slotkeeper-driven experiment arm | `tools/provingground/exp/launch.sh MANIFEST --go` (one launcher per manifest, run under `agentrun.sh`), arms start `andyrecert.sh run ROW CLASS SEED` | `start.max_arms` per manifest (1 to 2 seen) and a global budget of the slotkeeper (10 in the last restart) | about 1.5 cores at nice 19, slot dir up to 7 GB, finished arm dir 100 MB to 170 MB compressed (necro: 1.7 GB for 10 arms) | cap 1000 to 4000 virtual minutes, about 3.3 h wall at 4000 vmin; ttl 20000 to 54600 s | slotkeeper SIGSTOP/CONT on the launcher only (arms are not frozen); no game detection | Strong fit but needs exclusive slots, group kill by name, disk gate |
| C. G1/G2 gate arm (G1 recert) | same launcher as B, manifest made by `g1-make.sh`; judge `andyrecert.py report` | 2 arms per class manifest; all classes share the slotkeeper budget | as B | cap 4000 vmin, ttl 20000 s, 10 seeds per class | as B, plus the class stop-loss watcher kills arms by name | Evidence-critical: last to move, after a clean B trial |
| D. Nightly and soak (ops lane) | `tools/night.sh` (pin, soak, flip, drain, stop), `tools/provingground/nightly.sh`, timers in the private ops repo | up to 3 jobs; drain default 3 slots | drain Sorceress needs 490 min left in the window | window 00:00 to 08:30 EST (drain), nightly 23:00 to 07:00 EST | must NOT be paused by Orrery (owner rule) | Out of scope; questions to ops |
| E. Other lane-lab launches | `labrun` jobs (whole-repo gates), d2d fork builds, mn9b launchers (stopped), sidecars (U) | one heavy job at a time per the lane file | Go gate `-p 4`, fork C++ builds | 45 min cap on the builder lane | `labrun` has no pause | Build/test already in the Orrery pilot |

Sources: V `tools/provingground/exp/launch.sh` header, `tools/provingground/andyrecert.sh` header, `~/.cache/tick/slotkeeper2.sh`, `~/.cache/tick/lane-lab-handoff.md` (the lab lead's handoff), `tools/night.sh` header, `tools/provingground/nightly.sh` header, `lanes/lab/CLAUDE.md`, `tools/d2dslot.sh` header. Size and time numbers come from section 3 and 5.

## 2. Kind A: single Proving Ground run

1. What and launch. A scenario run through `tools/provingground/run.sh -id ID -class C -seed S -parallel 1`; builds d2bot and d2scenario, checks memory (needs 2500 MB available, else exit 75), runs the scenario in a lab slot (V: `tools/provingground/run.sh` header and first lines). The engine is the private d2d lab binary in headless mode, one process per run (V: process list this run showed `d2d.<build> --headless --no-save --seed ... --devctl ...`). The lab lead or a worker starts it by hand; the lab lane file says one heavy job at a time (V: `lanes/lab/CLAUDE.md`).
2. Resources. No display needed: V the engine is started `--headless`; the live Wine instances i1..i5 with hidden Xvfb displays are the real-game path (`tools/live.sh`, `tools/game.sh`, stubs to the private ops repo) and are not used by Proving Ground runs; the grep of `tools/provingground/` for Xvfb found nothing (V). Whether any arm kind needs a display is therefore U for the live-game path only. Memory: the guard wants 2500 MB free (V). A slot directory holds the engine data and grows (V: `the lab slots dir (slot N)` measured 3.0, 3.1, 6.3, 6.7 and 7.0 GB at 13:10 EST on 2026-12-28, i.e. the 6-7 GB in the brief). Ports: slot n takes bot port 9100+n and view port 9200+n; occupied ports of other services are skipped (V: `tools/d2dslot.sh`). Orrery's worker-host node lists `wine-xvfb` and `d2d-data` as verified capabilities (V: `lab guide` output 2026-12-28), so the capability names exist; there is no capability for a fork binary or a slot.
3. Lifecycle. Stop by exact registered name: `tools/agentreap.sh NAME` (TERM, 5 s, KILL, only while pid and start time match; never pkill) (V: `tools/agentreap.sh` header). Restart: re-run the same command; a rerun into a non-empty `ROW-SEED` dir moves the old dir to `ROW-SEED-r1` (V: `andyrecert.sh` header, card runsuffix). After a crash or reboot nothing resumes (U: no resume code found; `agentrun.sh` kills the group when its wrapper dies, V). "Lost" today means a registered record whose process is gone: `agentreap.sh --list` prints it `dead` and the stale record is removed on the next reap (V: `--list` output showed dozens of `dead` records from earlier days). Who is told on death: nobody automatically (U); the lab lead sees it in the log.
4. Pause. No game detection in the launcher (V: none in `run.sh` or `d2dslot.sh`). A pause is the lead stopping the arm by name.
5. Outputs. `$PG_DIR/...` results and the ledger; see section 6.
6. Priority/ordering. First come first served; slot 0 is the legacy lock `/tmp/d2d-lab.lock` (V: `tools/d2dslot.sh`).
7. Exclusivity. A slot lock file per slot (`/tmp/d2d-lab-slot-n.lock`, flock) is the only mutual exclusion (V). Card keys: `exclusive: instance:iN`, `d2d-lab-binary`, `bot-binary:<path>` in `AGENTS.md` (V).
8. Failure policy. If Orrery is down the lead starts the run by hand as today (V: Orrery guide says use `labrun`; for arms the path is `agentrun.sh`).
9. Trial: this is the cheapest candidate, see section 11.
10. Wants: slots as a first-class resource (section 10).

## 3. Kind B: slotkeeper-driven experiment arm

1. What and launch.
   - A manifest (`didle.manifest/1`, JSON) names an experiment, the pin, the tree, start rules (`load_max` below 30, `max_arms`, `hidden`, `nice 19`, `ttl_s`), stop rules (minute-600 read), env, and arms (row, class, knobs, a seed count drawn from a pool or a list, `cap_vmin`, `sentinel`) (V: `tools/provingground/exp/manifest.py` docstring).
   - `tools/provingground/exp/launch.sh MANIFEST [--out DIR] [--go]`: dry run by default; `--go` draws the pool seeds into the spent ledger, writes `MANIFEST.json`, `MANIFEST.sha256`, `ARM.txt`, `SENTINEL`, `seeds.json`, then starts the arms one by one as `agentrun.sh andyrecert-ROW-SEED --ttl T -- andyrecert.sh run ROW CLASS SEED` at nice 19 once the 1-minute load is under `load_max` and fewer than `max_arms` of this experiment are alive (V: `launch.sh` header and body). The launcher itself is foreground and is run under `agentrun.sh` with name `lane-lab-<x>` and `--ttl 20000` or `40000`, from the pinned tree, with `EXP_POOL` and `EXP_ARMS` env (V: handoff section 1).
   - `~/.cache/tick/slotkeeper2.sh MAX MANIFEST...` is a loop (every 20 s): it counts alive `andyrecert-level.*` arms, reads free disk, and gives each launcher in priority order a budget; launchers beyond the budget are `SIGSTOP`ed, within it `SIGCONT`ed; a launcher whose arms are all started is always `CONT`ed (V: `slotkeeper2.sh` read in full). It registers as `lane-lab-slots --ttl 80000` (V: handoff, and the process list this run).
   - `~/.cache/tick/arms-g1.txt` is the allow list read by `tools/provingground/knobs3way.sh check`, called at the start of every `run.sh`: an arm may carry a knob only if the row, its `declared=` list or an `allow` line names it; `dropped` knobs are refused; a violation exits 1 and the run does not start (V: `arms-g1.txt` header; `run.sh` knobs3way block).
   - Who starts: the lab lead session (V: `lanes/lab/CLAUDE.md`, "the only launcher of heavy worker-host jobs").
   - How many at once: per manifest `max_arms` (V: necro manifest 2); globally the slotkeeper budget minus alive arms; the last handoff restart used 10 (V). Machines: only the worker host (V: `PG_D2D_BIN` and tree paths in the manifest; Macs are a separate slot switch, `~/.config/d2lab/slots`, `tools/d2dslot.sh` header, V).
2. Resources.
   - CPU: about 1.5 cores per Sorceress arm after the 2026-12-20 tuning (V: memory `worker host-gaming-load-budget`); runs go through `cpureserve.sh run arms -- run.sh` which puts them in a systemd user slice with 8 reserved threads in the 23:00 to 07:00 window (V: necro manifest `ANDY_RUN_CMD`; `tools/cpureserve/cpureserve.sh` header, in the private ops repo). Observed whole-host load5 about 32 at 13:10 EST 2026-12-28, but mostly from unrelated Rust builds (V: `/proc/loadavg` and the process list this run); so a load gate sees foreign load.
   - Memory: 62 GB host, 32 GB used, 30 GB available at 13:10 (V: `free -g`); per-arm RSS U (one headless engine showed 35 MB, V, but the bot and the scenario runner add more, U).
   - GPU: none (V: headless engine). Display: none for these (V, see 2.2).
   - Disk: live slot 3 to 7 GB (V, section 2); a finished arm dir is 100 to 170 MB (V: necro arm 129408 had a 107 MB `.jnl.zst`, 24 MB `.bot.log.zst`, about 137 MB `out/`); whole experiment dirs 0.8 to 1.7 GB (V: `du` of `exp-g1-*`), `~/.cache/andyrecert` 25 GB total (V). Snapshots are kept separately under `~/.cache/andyrecert-snaps` (V: `RUN.txt`/`promote.log`). The brief's "2 to 4 GB per finished arm dir" is higher than the 0.1 to 0.2 GB seen on the necro night: U which is right for Sorceress or uncompressed runs.
   - Disk floor: the slotkeeper refuses new starts when free is under 52 GB (budget 0) (V: `slotkeeper2.sh`); handoff says at 50 GB stop new starts and compress, nothing deleted before (V). At 13:10 EST 2026-12-28 free space was 35 GB, below the floor, with 0 arms alive (V: `df`, `slotkeeper.log`).
   - Network: none needed beyond local ports 9100+n and 9200+n (V: `d2dslot.sh`); no Battle.net (V: `AGENTS.md`).
   - Run length: caps 1000 vmin (lever nights, V handoff) and 4000 vmin (G1 necro, V manifest); wall about 3.3 h at 4000 vmin (V: necro 129408 started 03:17, ended 06:34 EST per file times); launcher ttl 20000 to 40000 s and arm ttl `start.ttl_s` 20000 (V manifest) up to 54600 s seen in the registry (V: `--list`). The class 600-minute wall cap lives in scenario data (V: `andyrecert.sh` header). Soaks over 8 h are a separate owner-release case (U for Orrery; V: memory `orrery-goal-all-jobs-incl-arms`).
3. Lifecycle.
   - Stop: `tools/agentreap.sh NAME` by exact name for the launcher (`lane-lab-<x>`), each arm (`andyrecert-ROW-SEED`), the slotkeeper (`lane-lab-slots`) (V). `launch.sh` stops the whole night by registered names if an arm refuses to start (a line starting `andyrecert:` in `start-ROW-SEED.log`) (V). Never pkill (V: `AGENTS.md`).
   - Restart: slotkeeper restart is `agentreap.sh lane-lab-slots` then start again under `agentrun.sh ... --ttl 80000` (V: handoff). A finished-or-stopped arm is not resumed; a run with `rc` other than 0 or 3 inside 10 minutes and no results is a fast failure, written `VOID fast-fail ... (not a try)` and the same seed is reusable; 3 in a row open a breaker file (V: `andyrecert.sh` header, circuit breaker). A run killed by ttl gets `ttl` and no `rc` line: not a try, delete the dir to rerun the same seed (V). A stalled clock for 10 min is stopped by `stallwatch.sh` (`STALLED`, rc 75, seed stays spent) (V).
   - After a reboot: all processes die (agentrun group is killed when the wrapper dies, V); resuming means re-issuing the launcher; the seed ledger prevents a second draw for the same experiment (V: `launch.sh` and `manifest.py` docstring, "one draw per experiment"); partial arm dirs need a manual decision (U: no automated recovery).
   - "Lost" for a job: Orrery's LOST (it lost sight of a run) differs from "dead record" in the agent registry; a measured or exclusive LOST run is restarted clean, never resumed (V: `lab guide`). That matches what an arm needs, since an arm cannot resume mid-run (V as above).
   - Who is told on death: the launcher exits 1 with a message on a start failure (V); the lead reads `g1-notes.md`; the coordinator is messaged by the lead (V: handoff). No push notice (U).
4. Pause and DND.
   - What pauses today: only the slotkeeper (disk or budget) and the human lead when the owner games (V: `lanes/lab/CLAUDE.md`, "you pause when the owner's game runs"). The slotkeeper `STOP`s launchers, not arms: a stopped launcher keeps its running arms running and only delays starting new ones (V: it signals launcher pids found by `pgrep -f exp/launch.sh`).
   - The launcher's own gate: new arm only when load1 < `load_max` (29 or 30) (V: manifest `start.load_max`, `launch.sh`). U whether that is meaningful on a host where foreign load alone is above 30.
   - The owner rules: stop all arms if a game runs or the desktop stalls (V memory), but the arms are about 3 h long; killing one at game start wastes up to 3 h of an earned run. Wanted semantics: see section 10.
   - What must NOT pause: the nightlies (V owner rule via the brief and the goal note).
   - What a pause should do to a running arm (U, a decision for the owner): option 1 freeze (SIGSTOP) is unsafe for a lockstep or measured engine because the game clock and the harness stall watch (stallwatch: clock frozen 10 min stops the run, V) would fire; option 2 finish (never degrade) is what Orrery's measured class does (V: `lab guide`, measured jobs "never degraded, frozen, re-weighted or cancelled by a game"); option 3 kill is today's lead action. The note recommends option 2 for earned and gate arms, option 1 or 3 only for non-measured lever arms (U).
5. Outputs and logs.
   - Per experiment dir `~/.cache/andyrecert/exp-<EXPERIMENT>`: `MANIFEST.json`, `MANIFEST.sha256`, `ARM.txt`, `seeds.json`, `SENTINEL`, `start-ROW-SEED.log`, `g1-notes.md`, one run dir `ROW-SEED` per seed with `RUN.txt` (markers: `tip`, `engine`, `bin`, `row`, `start`, `rc`, `CAPPED`, `ttl`, `STALLED`, `VOID`), `run.log`, `promote.log`, `MANIFEST` (sha256 and sizes), `pprof/`, and `out/` with `results.json` (about 3.9 MB), `ledger.jsonl`, `*.jnl.zst`, `*.bot.log.zst`, `*.board.jsonl`, `*.effcfg.json`, `*.taps.log`, `slots.log` (V: read of the necro arm 129408).
   - Who reads: `exp/report.py DIR [--evaluate]` and `andyrecert.py report` (V: `exp/README.md`); the lab lead reads `RUN.txt` markers and `grep ^GREEN ^RED ^VOID ^BLOCKED run.log` (V: handoff); the coordinator gets the verdict by message (V).
   - Retention: finished `*.jnl` and `*.bot.log` are compressed with `zstd -3 -T1` at nice 19 right after the final line, original removed only if `zstd -t` passes; the slot folder `pg-<id>` is removed after a judged, compressed run (V: `andyrecert.sh` header, cards andyzst and slotclean). The stop-loss watcher recompresses with `zstd -19 --rm` (V: `g1-stoploss.sh`). Owner rule: nothing deleted before the disk floor is hit (V: handoff); when a delete is needed it is the owner's or lead's decision (U).
   - Orrery fit: results need to be pulled or left in place; `lab result --pull DIR` fetches job outputs (V: pilot doc), but arm dirs are multi-hundred-MB and live outside the job workspace today (U whether Orrery can leave them on the node and only record the path and the proof line).
6. Priority and ordering. Priority is the order of manifest basenames given to the slotkeeper (V). Practice: a G1 class recert first, then lever nights, then fidelity or door-bench runs (V: handoff: night 2 "HELD ... until night 1 is finished and compressed"; the Barbarian lever night waits for the coordinator). Start deadline: `ANDY_END_EPOCH` in the manifest env stops starting new arms past a wall-clock moment (V: necro manifest has `ANDY_END_EPOCH` 1798563600); `ANDY_LONG_RUN=yes` plus `ANDY_I_HAVE_OWNER_GO=yes` is required to run past 08:30 EST (V: `andyrecert.sh` header). Orrery's priority classes need an owner-granted right per role (V: `lab guide`).
7. Exclusivity.
   - Card keys: `instance:iN`, `d2d-control-socket`, `d2d-lab-binary`, `bot-binary:<path>`, `fork-branch:<name>`, `upstream-pr:<topic>` (V: `AGENTS.md`). Proving Ground arms use slots (`D2D_SLOT`, `D2D_SOCK`), not i1..i5 (V, see 2.2); the `instance:iN` key therefore applies to the live-Wine path (U for arms).
   - Lockstep and measured baselines: Orrery's measured right and exclusive right (hard cap `exclusive_max_s` up to 86400 s) exist but no role holds them in the deployed policy (V: `lab guide`, "No role holds the measured right in this policy"). An arm that is a measured baseline (earned, zero writes after start) wants measured, because killing or slowing it voids the evidence (V: `AGENTS.md`, earned evidence).
   - One seed-pool draw per experiment: the spent ledger `~/.cache/andyrecert/seed-ledger.jsonl` (148 lines at 13:10) is written by `manifest.py plan --go` before the first arm starts (V). A resubmitted or retried Orrery job must not draw again; it must start the existing arm by seed (U: the retry path in Orrery re-runs the same command, so the command must be `andyrecert.sh run ROW CLASS SEED`, not `launch.sh --go`).
   - Class stop-loss watcher: `g1-stoploss.sh OUTDIR LAUNCHER CLASS` kills the launcher and every unfinished arm named `andyrecert-level.fresh-andariel-<suffix>` when 3 arms of the class end RED (V); the handoff warns that it "kills ANY arm with the same row name", so a lever arm on the same row must not run during that class's G1 (V). Orrery needs a way to say "this job belongs to group G; kill by group" (section 10).
   - d2d-lab-binary: `PG_D2D_BIN` is one file on the worker host; rebuilding it while arms run is forbidden by the exclusive key (V: `AGENTS.md`); a pinned tree per manifest (`lab-g1-<pin>`) is the isolation in use (V: handoff).
8. Failure policy when the scheduler or Orrery is down. Arms already running are independent of any scheduler (V: handoff: "All processes run under agentrun (setsid): a claude restart does NOT touch them"), so an Orrery outage must not touch them; new arms start by hand through `launch.sh` as today (rollback path, V). Required (U): an arm submitted to Orrery must keep running if labgate, the shim or the lead's session dies, and an unreachable labgate must not turn a RUNNING arm into LOST-then-killed. Orrery says jobs keep running after a session ends (V: `lab guide`); whether the shim kills a job when labgate is unreachable is U.
9. Trial protocol: section 11.
10. Wants: section 10.

## 4. Kind C: G1/G2 gate arm (recert)

1. What and launch. The G1 recert is the gate evidence for a class on a pin: one manifest per class, made by `~/.cache/tick/g1-make.sh KEY ROW CLASS PIN MAXARMS [claim]` (name taken from the handoff; not read, U for its body), 10 earned Andariel seeds from the lab pool, row names like `level.fresh-andariel-<class>-b` (Sorceress rows `level.fresh-andariel-sorc-b`, Necromancer `level.fresh-andariel-necro-b`, Barbarian `-bar-b`, Druid `-dru-b`, Amazon `-amazon-b`, Assassin `-assassin-b`, Paladin `-b`; V: `arms-g1.txt`). Launched like kind B, with a stop-loss watcher started next to it. The older drain path is `tools/provingground/andyrecert.sh drain` and `tools/night.sh drain` (V: headers).
2. Resources: as B; cap 4000 vmin, ttl 20000 s, `max_arms` 2, `load_max` 29 (V: necro manifest); the class ran 6 GREEN of 10 within about 9 h (V: handoff, 11:01 count).
3. Lifecycle: stop-loss watcher and VOID rules are the policy.
   - Rule (owner, checklist 0b, V handoff): 8 of 10 Earned GREEN per class; 3 RED = FAIL, stop the class by exact name; one attempt per class per pin; a VOID or non-Earned run does not count, is listed and is rerun with a fresh listed seed through a replacement manifest, never hidden (V: manifest claim text).
   - An arm is judged by the runner status (GREEN, RED, BLOCKED, VOID, PENDING) and the label (Unverified, Verified from gate, Verified, Earned), with `writes after start: 0` required (V: `docs/process/run-labels.md`; `AGENTS.md`). A VOID is therefore also what an Orrery pause or kill would produce if it interrupts an arm: the Orrery wrapper must report an interrupted arm as VOID with the cause, never as RED (U, requirement).
   - Replacement manifest example: `g1-amazon-repl-2026-12-28.json` (V: file list of `~/.cache/tick/manifests`).
4. Pause: must not freeze or kill a running gate arm (recommend measured semantics, section 3.4; U).
5. Outputs: as B plus `g1-notes.md` (per seed line: status, vmin, label), `g1-stoploss.log` (V: `g1-stoploss.sh`), the probe docs written by a worker after PASS (V: handoff section 1).
6. Priority: G1 recerts rank above lever nights and fidelity runs (V: handoff order; the coordinator decides, U for any written rule).
7. Exclusivity: one attempt per class per pin; the class row name is exclusive while its watcher runs (V). Measured right required (U).
8. Failure policy: if Orrery is down, the lead launches by hand; a gate class is not started on Orrery until a lever-class trial has run clean (U, recommendation).
9. Trial: not a gate class first. Section 11.
10. Wants: section 10.

## 5. Kind D: nightlies and soak (owned by the ops lane)

- Named: `tools/night.sh pin|soak|flip|drain|stop|status`, `tools/provingground/nightly.sh` (the 23:00 to 07:00 EST plan from `tools/provingground/nightly.json`, at most 3 jobs, lab slots only), `tools/linuxsoak-launch.sh`, `tools/soak/*`, the timers and the pre-check in the private ops repo, `cpureserve.sh` (V: file headers). `tools/night.sh` is not a lab-lane file (V: the lab lane writes no tools; path lane to be checked with `python3 -I tools/lanes/check.py --lane-of tools/night.sh`, U for the answer; the brief says ops).
- What the lab lane can say (V from the headers): drain slots default 3, window 00:00 to 08:30 EST, Sorceress needs 490 min left to start, Paladin 96, a run still going at the window end is killed with `ttl`; `night.sh stop` stops by registered names `andyrecert`, `linuxsoak5w`, `linuxsoak5e`; folders are named by the night id and a folder that holds a run is refused, not reused.
- Orrery position: nightlies stay outside the Orrery pause (V: goal note) and are not moved in this phase (V: pilot order). Questions are in section 12.

## 6. Kind E: everything else the lab lane launches

- Whole-repo gates: `labrun worker host -- sh -c 'go vet ./... && go test -short -count=1 -p 4 ./...'` from inside a worktree (V: `AGENTS.md`); this already has an Orrery equivalent in the pilot (`lab submit --class build --needs "go" -- ...`, V: pilot doc), no arm semantics needed.
- d2d fork builds (private fork, C++): `labrun` to the worker host or Mac; the fork binary is the `d2d-lab-binary` exclusive resource; decomp stays on labrun (V: pilot lane-order memory).
- mn9b launchers: deliberately stopped in the last handoff (V); they are kind B manifests (`mn9b-r3after-2026-12-27.json`, V file list).
- Sidecar: V `tools/provingground/sidecar/wire.sh` is called by `andyrecert.sh run_one` right after the arm dir is created; it starts a pprof sidecar through `start.sh`, agentrun-registered, that exits with the arm (`SIDECAR=0` turns it off). It is a second registered process per arm and must be counted in leftover checks and stopped with the arm; it writes `ROW-SEED/pprof/`. The launch lines `lane-lab-g1-necro-sl` in the handoff is the stop-loss watcher (V: handoff text "agentrun lane-lab-g1-necro + lane-lab-g1-necro-sl").
- Disk watchers: `disk-watch.sh` and `disk-watch50.sh` write a df log and one ALERT when free is under 50 GB twice in a row (V: file contents). These are user-level shell loops, not jobs.

## 7. What Orrery gives today that arms can use (V: `lab guide`, 2026-12-28)

- Node state and DND codes (`game`, `gamemode`, `manual_gaming_mode`, `interactive_session`, `owner_pause`, `quiet_hours`, `panic`, `dropin`, `api`); new jobs wait while DND is on, running non-measured jobs drop to the idle CPU class and continue; measured jobs keep CPU weight 50 through DND, pause and quiet hours; a new measured job still waits.
- worker-host node: up to 6 jobs, low CPU weight and nice 19 for every job, IO priority not enforced, capabilities `gradle`, `android-sdk`, `jdk`, `go`, `wine-xvfb`, `d2d-data`; the note "d.idle rules (hidden instances, never i0) stay in d.idle's own tooling".
- Classes `build`, `test`, `soak` (soak: `--dedupe KEY --deadline 6h`, role right needed), `--measured`, `--exclusive` (hard cap on the hold, implies measured), `--priority CLASS`, `--label-sha` provenance (64 hex), `lab retry`, `lab wait`, detached jobs survive session end, `lab result` proof line.
- Gaps already named in the same guide: no role holds the measured right; the builder node refuses jobs over 45 min; IO priority not enforced; no phone push (V: pilot doc).

## 8. What we want from Orrery that `labrun` does not give

Numbered so the arms-migration doc can cite them. Each is U as an Orrery capability unless the guide above proves it.

1. A measured role for the lab lane (arms run on earned evidence; a game must not degrade or kill them once running; new arms still wait while a game runs). Orrery has the mechanism; no role has the right yet (V).
2. A bounded soak class long enough for an arm: the guide shows 6 h as the example deadline; arms need 5.5 h (4000 vmin plus margin) to about 15 h (ttl 54600 s seen) (V for the numbers). The worker-host node would need `max_deadline_s` of at least 20000 s; whether soak over 8 h needs the owner's release button is stated in the owner's goal note (V) and needs a confirmed rule (U).
3. Named, exclusive resource slots: `slot` (0..11 with ports 9100+n and 9200+n), `instance:iN` for live games, `d2d-lab-binary`, `bot-binary:<path>`, `fork-branch:<name>`, so two jobs cannot hold the same one. Today the lock files in `/tmp` are the only mutual exclusion. Orrery has `--exclusive` for a whole node only (V), which is too coarse for 10 parallel arms.
4. Group names with group kill: `lab cancel --group KEY` or a label query, so the stop-loss watcher can end every arm of one class without matching pids or names (today it enumerates dirs and calls `agentreap.sh` per name).
5. Per-arm caps and ttl as submit fields: `cap_vmin` is inside the command today (env `ANDY_CAP_VMIN`), `ttl` is the `agentrun.sh` flag; Orrery's deadline replaces ttl, but it must kill the group (TERM then KILL after 5 s) so engine children die too (V: the `agentrun.sh` contract).
6. Disk accounting and a floor gate: refuse or hold a new arm when free space on the node is under a configurable floor (52 GB today), and report the size of a job's output dir; show per-arm disk growth in `lab status`. Orrery's node policy has `disk_floor_gb` (V: policy.md says it is a required field); whether it covers the home volume that holds slots and `~/.cache/andyrecert` is U.
7. Start-rule load gates that ignore Orrery's own jobs and foreign build noise, or an explicit `start_gate` per class (the policy field exists, V: policy.md); today's gate is load1 < 29 or 30 and it sees the unrelated Rust builds seen in the process list (V).
8. Pause semantics per class with a reason code and a resume: for earned arms "never touched once running"; for lever arms "hold new starts, let running finish" or "stop with a VOID record". Today SIGSTOP on a launcher is the only knob and it freezes nothing that runs (V).
9. Detach survives session end and an Orrery restart, and the arm continues; `lab ls --mine` and `lab result` find it later (V: guide says jobs keep running after a session ends; labgate outage behaviour U).
10. Result delivery that leaves the 100 to 170 MB arm dir on the node and records only path, hash and the proof line, plus a hook to run `andyrecert.py report` as the judge; the proof line must be the runner's status and label, not just the exit code (arms exit 3 on a judged RED, V: `andyrecert.sh` header).
11. Retry that does not redraw: `lab retry` for an arm must run `andyrecert.sh run ROW CLASS SEED` with the same seed; the arm run directory move to `ROW-SEED-r1` is built in (V). A VOID rerun with a fresh seed must stay a new manifest (V: owner rule).
12. Provenance: `--label-sha` with the manifest hash (V: field exists), so a result is tied to `MANIFEST.sha256`.
13. A way to run a check and a command under the same CPU slice: arms already use `cpureserve.sh run arms -- ...` (V); Orrery's measured jobs use `orrery-measured` slices (V: policy.md excerpt); the two reserve schemes must not fight (U).
14. Capacity answers that count arms: `lab capacity` should show slots free and disk free so the lead stops starting arms by hand-reading `slotkeeper.log`.

## 9. Failure policy (all kinds, summary)

- If Orrery or labgate is down: do not start arms through it; use `launch.sh` as today. Do not cancel running arms; do not resubmit. Tell the coordinator (V: Orrery guide: "tell the owner Orrery was down").
- A failed Orrery job (rejected submit, shim refusal, queue wait) must never stop or restart a running arm: the arm is its own process group under `agentrun.sh` (V). The only coupling allowed is "start" (U: the pilot must keep Orrery out of the stop path).
- A refused submit is final (exit 77) and must be reported, not retried with other flags (V: guide).
- Rollback: delete the Orrery submit step; start the same manifest through `launch.sh` on the worker host (V: that is the current path).

## 10. Pause and DND requirements, restated per kind

| kind | new arms while a game runs | running arms when a game starts | when the owner pauses the node | quiet hours |
|---|---|---|---|---|
| A single run | wait | continue to the end unless non-measured and under an hour (U) | wait | wait |
| B lever/experiment arm | wait | continue, drop to idle CPU class (non-measured), the owner may stop them by name (U) | same | same |
| C gate arm | wait | never touched (measured; finishes at CPU weight 50) | never touched; a stop is the owner's explicit order | never touched |
| D nightly | outside Orrery | outside Orrery | outside Orrery | outside Orrery |

All cells are U requirements except the first two columns' "wait", which match Orrery today (V: guide) and the owner's rule that a game stops new work (V: memory).

## 11. Trial protocol: one non-critical arm on Orrery against the current path

1. Choose a lever-class arm that has no gate meaning: same row, same class, same pin and tree, `cap_vmin` 1000 (V: lever nights use cap 1000). Example class: the Amazon lever pair of 2026-12-28 (V: `lever-amazon-*` manifests) or a Paladin row.
2. Control: one arm through the current path (`launch.sh` and slotkeeper, `agentrun.sh` registered name). Treatment: the same row and class on a different registered seed from the same pool, started by an Orrery job whose command is `tools/provingground/andyrecert.sh run ROW CLASS SEED` with the same env (`ANDY_OUT`, `ANDY_SEEDS`, `ANDY_CAP_VMIN`, `D2SCEN_KNOBS`, `PG_D2D_BIN`, `PG_DATA`, `PG_HERO_CORPUS`, `ANDY_RUN_CMD`). Seeds for both are drawn by one manifest (`manifest.py plan --go`) so the spent ledger holds them; Orrery never calls `plan`. Both must be at nice 19 (the worker host does that anyway, V).
3. Compare, per seed: `RUN.txt` markers (`rc`, `CAPPED`, `STALLED`, `VOID`, `ttl`), runner status and label from `results.json`, `writes after start` (must be 0), `clvl`, kills, deaths at vmin 250/500/1000, wall minutes from `start` to end, peak RSS and peak disk of the slot dir, and the disk cost of the finished dir. Two seeds cannot show a behaviour difference; the trial judges the PLUMBING (starts, caps, ends, files land, stop works), not play quality: so the pass test is "same markers and file set, `rc` as expected, no write after start, wall time within 20 percent of a same-class neighbour", all U thresholds for the owner or coordinator to set.
4. Orrery-specific checks: time from submit to run (wait reason named), CPU class seen by the arm (`limits.json`, V: `lab result`), that `lab cancel` kills the whole group and nothing remains in `agentreap.sh --list`, that a labgate or shim restart mid-run leaves the arm running (a drill, U), that disk and node state are correct in `lab capacity`.
5. Stop conditions: any write after start, any arm that Orrery degraded, froze or killed outside a drill, any stale slot dir or port left behind, a disk drop of more than 10 GB per hour (V: handoff rule). On any: rollback to the current path, report to the coordinator.
6. Not in the first trial: a gate class, a nightly, an arm on a row watched by a stop-loss watcher, a soak over 8 h, an arm that needs `d2d-lab-binary` rebuilt.

## 12. Questions for other lanes

Ops (owns `tools/night.sh`, nightly timers, cpureserve, the private ops repo):
1. Which nightly units and timers exist today (names, window, slot count) and which of them hold a lab slot? Where is the single list?
2. Does `cpureserve.sh` stay when Orrery runs arms, or is the d2-arms slice replaced by Orrery's own slices? Who decides the 8 reserved threads?
3. Does the night drain write anything the lab lead's slotkeeper reads (it counts only `andyrecert-level.*`)? The two share slots 0..N and the disk floor.
4. Is the flag file for gaming mode, the game-process regex and the Sunshine signal the same thing Orrery's DND reads on the node, or two parallel detectors that can disagree? (V: gaming-mode flag and `CPURESERVE_GAME_RE` exist in `cpureserve.sh` header; whether Orrery reads them is U.)
5. May a nightly continue while the node is in Orrery DND? (Owner rule says nightlies stay outside the pause; confirm the exact meaning.)

Bot and hero (own the binaries and knobs):
6. Hero: does any arm kind rely on a live Wine instance i1..i5 instead of the headless engine? If yes, name the row; those need hidden Xvfb displays.
7. Bot: is an arm interrupted by SIGSTOP or a CPU-class change still a valid Earned run (lockstep clock, stall watcher, pace line)? Which of those fires first?
8. Bot: peak RSS and CPU of one Sorceress arm and one Necromancer arm, for the Orrery `--needs` sizing.

Coordinator (decisions):
9. Who sets the priority order G1 recert, lever night, fidelity, and where is it written down?
10. May a lever arm run on Orrery during the same period as a G1 class on the old path, given that the class stop-loss watcher kills any arm with the same row name?
11. Is the 8 h soak release button the owner's, and does it apply to a 4000 vmin arm (about 3.3 h wall, up to 15 h ttl)?

Orrery agent (this note asks):
12. Can a role get measured plus a 20000 s to 54600 s deadline on the worker host, and how does the worker host's `disk_floor_gb` relate to the home volume?
13. Can a job declare named exclusive resources (slot, binary, group) and a group cancel?
14. What does the shim do to a running job when labgate is unreachable for hours?

## 13. Open U items by weight

1. Group kill, named exclusive slots, disk floor on the right volume (items 3, 4, 6 of section 8).
2. Pause semantics for a gate arm (measured right, role, deadline over 20000 s).
3. What an arm does when the shim or labgate dies mid-run.
4. Per-arm RSS and the real size of a finished arm dir for the Sorceress row (0.1 to 0.2 GB seen on the necro night against 2 to 4 GB in the brief).
5. The body of `g1-make.sh`, `knobs3way.sh`, `stallwatch.sh`, `nightly.json` and the ops-owned timers were not read in this note.

## 14. Answers to PR #189 (six questions of the Orrery arms-migration doc)

Reading of the PR text: `docs/arms-migration.md` of the Orrery repo, branch worktree `arms-plan`, section 5 table "From the d.idle coordinator and lab lead" (V: read there; `gh pr view` could not be used, the checkout has no GitHub remote). The doc names a "door-bench cell"; the arms in this note are scenario-row arms, so (a) offers both.

### (a) Trial cell

- Pin: the G1 pin `d07a200e9caccd29d2bb523a622718a85327d305`, tree `lab-g1-d07a200e`, engine `d2d.line20261209-e882f88b-linuxbuild` (V: necro `MANIFEST.json`). A trial on a different pin is a different cell.
- Proposed cell (U, the coordinator decides): the Paladin Andariel row `level.fresh-andariel-b-recert`, the shortest judged row, 8 finished arms on the G1 pin, all GREEN, rc 0 (V: `exp-g1-pal-2026-12-27`).
- Comparison fields (V, all present in `RUN.txt` and `out/results.json`): `rc`, runner status, label (must be Earned), `virtual_min`, `writes after start`, markers (`CAPPED`, `STALLED`, `VOID`, `ttl`), wall minutes (`start` line to the final `rc` line), file set of `out/`.
- Normal spread (V, from `RUN.txt` start line to `RUN.txt` modification time, which is the final line; compression after the final line can add a few minutes, so wall values are a slight overestimate; computed read-only over `~/.cache/andyrecert/exp-*`):

| row (pin d07a200e unless noted) | arms | wall min (min / median / max) | notes |
|---|---|---|---|
| level.fresh-andariel-b-recert | 8 | 10 / 14 / 17 | all GREEN, virtual_min 153 to 255 |
| level.fresh-andariel-b-palrepl (earlier pin, mn3 night) | 6 | 21 / 28 / 41 | all GREEN, virtual_min 324 to 682 |
| level.fresh-andariel-dru-b | 10 | 25 / 39 / 91 | 9 GREEN 1 RED, virtual_min 424 to 884 |
| level.fresh-andariel-assassin-b | 10 | 29 / 65 / 115 | 10 GREEN, virtual_min 355 to 1410 |
| level.fresh-andariel-necro-b | 8 done | 70 / 112 / 197 | 8 GREEN, virtual_min 1367 to 2543 |
| level.fresh-andariel-bar-b | 4 | 267 / 286 / 324 | 1 GREEN, 3 RED at the 4000 vmin cap |
| level.fresh-andariel-amazon-b, G1 night | 5 | 158 / 175 / 203 | RED or VOID, all at 4000 vmin |
| level.fresh-andariel-amazon-b, lever nights (cap 1000) | about 21 | 25 / 42 / 59 | stopped at the cap, status BLOCKED or VOID by design |

- Reading: an arm's wall time depends on the row and on how far the hero gets, with a spread of about 3 to 6 times within one row (druid 25 to 91, assassin 29 to 115). A trial pass rule of "wall within 20 percent of a neighbour" (section 11) is wrong for scenario rows; use the row's observed min to max range and `rc`, label and file set instead (this replaces the earlier U threshold). Score spread: virtual minutes reached vary by the same factor (above).
- The shortest, tightest cell is the Paladin recert row (10 to 17 min); it is also a G1 row, so a trial arm on it must use a seed outside the gate's listed seeds and a shadow manifest name, never a gate manifest (V: the same rule is in the PR doc risk 1).
- Door bench: results are `results.tsv` with one folder `KEY-VARIANT-SEED` per run (V: `exp/README.md`); no door-bench arm was read in this pass (U for its spread).

### (b) Command line of one arm

V: printed by `launch.sh` (dry run) and run by `launch.sh --go`:

```
cd <pinned tree> && nice -n 19 tools/agentrun.sh andyrecert-<ROW>-<SEED> --ttl <ttl_s> -- tools/provingground/andyrecert.sh run <ROW> <CLASS> <SEED>
  env: ANDY_OUT=<exp dir> ANDY_SEEDS=<exp dir>/seeds.json ANDY_CAP_VMIN=<cap> [D2SCEN_KNOBS=<k=v,...>]
       + the manifest env: ANDY_RUN_CMD=<cpureserve.sh> run arms -- tools/provingground/run.sh
         PG_D2D_BIN PG_DATA PG_HERO_CORPUS ANDY_LONG_RUN=yes ANDY_I_HAVE_OWNER_GO=yes ANDY_END_EPOCH=<epoch>
```

- Inside `andyrecert.sh run` (V: lines about 195 to 215): moves a non-empty `ROW-SEED` dir to `-rN`; starts the sidecar; exports `PG_DIR=<arm>/pg`, `D2D_AGENT=andyrecert`, `D2SCEN_SNAP_ROOT=<arm>/snaps`, `PG_JOB=andyrecert-ROW-SEED`; writes the head of `RUN.txt`; runs `nice -n 19 $ANDY_RUN_CMD -id ROW -class CLASS -seed SEED -parallel 1 -out <arm>/out > <arm>/run.log` (limited by `pt_timeout` to the window end when a window is set). `run.sh` then execs `d2scenario ... -slot tools/d2dslot.sh` (V: `run.sh` last lines), and `d2dslot.sh run` takes a slot, sets `D2D_SLOT`, `D2D_SLOT_DIR`, `D2D_SOCK`, `D2D_BOT_ADDR=127.0.0.1:(9100+n)`, `D2D_VIEW_PORT=(9200+n)`.
- Display and the i1..i5 rule: V the arm command carries NO display and no instance number; the engine is headless and the slot (0 to 11) is the isolation unit. The "hidden instances i1..i5, never i0" rule belongs to the live Wine game instances (`docs/process/baseline-runs.md`: "any free hidden instance i1..i5 (never i0)"), not to scenario arms. So for a scenario arm, Orrery carries nothing of that rule; the d.idle tooling (`d2dslot.sh`) picks the slot. If a later arm kind uses a live instance, its command must carry the instance (`D2BOT_INSTANCE`) and the card must hold `exclusive: instance:iN` (U for any such arm today).
- What to change to run it as a job (U, proposals): (1) set `ANDY_OUT` and the arm dir inside the job's workspace or a stable per-arm results dir outside it, and return only the proof line; (2) keep stdout quiet: the launcher already redirects arm output to `run.log` and `start-ROW-SEED.log`; the job's own stdout is only the `andyrecert.sh` wrapper, so the Orrery log cap (64 MB, V from the PR doc) is not at risk; (3) use `--ttl` equal to the job deadline; (4) `cpureserve.sh run arms --` stays inside `ANDY_RUN_CMD`; (5) the command must be `andyrecert.sh run ROW CLASS SEED` with a seed already drawn, never `launch.sh --go` (a draw inside a retried job would spend the pool twice).
- Where cpureserve acts (V: `cpureserve.sh` header, ops repo): `run arms -- CMD` execs CMD inside `d2-arms.slice` (8 reserved threads from 23:00 to 07:00 when the desktop is idle), plain exec when systemd-run is unavailable.

### (c) Leftover checks

V (`tools/agentreap.sh`, `tools/agentrun.sh`):
- Registry: one record per started group at a record per agent and pid in the lab procs dir with pid, pgid, start time, agent, ttl, command hash, start epoch, wrapper pid and start time.
- `agentreap.sh --list`: every record with age, ttl and `alive` or `dead` (alive only if the pid still has the recorded start time and is still leader of the recorded group). Dead records are stale; the next `agentreap.sh <agent>` removes them without signalling anything. At 13:10 EST 2026-12-28 the list held dozens of `dead` records from earlier days, so "empty list" is not the success test; the test is "no `alive` line whose agent name starts with `andyrecert-` or `lane-lab-` that the lead did not start".
- `agentreap.sh --orphans` (read-only): processes with parent 1 whose command matches `d2bot|d2d\.lab|d2dslot\.sh|d2dsoak|d2dview|rf\.sh|pair\.sh|pm\.sh|until [` and whose group is in no live record; a waiter loop counts only after 2 h. It never kills. Note the pattern says `d2d\.lab`: the engine binary names seen are `d2d.line...` and `d2d.rebase...` (V: process list), so the pattern may miss them (U; a finding for the tool owner).
- Success criteria for an Orrery trial arm (proposal, U): after the job ends, `agentreap.sh --list` shows no alive record for `andyrecert-<ROW>-<SEED>` or its sidecar; `ss -ltn` shows no listener on 9100+n or 9200+n for the slot used; the slot lock `/tmp/d2d-lab-slot-n.lock` is free (`d2dslot.sh status`); the slot dir `pg-<id>` is removed after a judged compressed run (V: slotclean); no `.jnl` or `.bot.log` left uncompressed in `out/` (V: andyzst).
- Stop of an Orrery-cancelled arm: Orrery's cancel must reach the `agentrun.sh` wrapper (SIGTERM), which then ends the whole group within 5 s (V: `agentrun.sh` header); a kill of only the job's top process would leave the setsid group (and the sidecar) alive.

### (d) CPU-sensitive runs

- Measured: V Orrery defines measured runs as lane gates (idle-CPU and RSS gates, door-bench arms, game-clock stall detection) that must not be degraded (V: Orrery `policy.md`, measured section). In d.idle terms, CPU-sensitive means: any run whose verdict depends on pace, a wall-clock stall watch, or an idle-CPU gate.
- Found in d.idle docs: (1) the stall watcher stops an arm whose virtual clock is frozen for 10 minutes (V: `andyrecert.sh` header; freezing or starving a run can trip it, then the run is `INVALID-STALLED`, rc 75, seed spent); (2) the `AGENTS.md` earned rule: a run that is interrupted loses its Earned label if a write happens, but a pause alone does not write; (3) the lockstep baselines (card `lockstepbase`, V `docs/process/baseline-runs.md` line 144): the prepared tooling is not run live, per-lane CPU cost is assumed 1.3 cores and "the CPU share at K=2" is explicitly U there; (4) door-bench and A/B arms are interleaved so that load drift hits both arms equally (V: `docs/ab-design.md`), which makes a unilateral CPU change to one arm a bias. A complete list of which scenario rows are pace-sensitive was NOT found (U): the coordinator must name them, as the PR doc already asks.
- Working rule until then (U, conservative): treat every earned G1/G2 arm, every A/B or door-bench pair and every lockstep baseline as measured; treat single exploratory runs and builds as non-measured.

### (e) TASK-159 and TASK-160 (the pause drop-in)

V: read `task-159` (owner approval of the drop-in, status To Do) and `task-160` (the cross-project item X-1, In Progress) in the Orrery repo backlog; the patch files named there (`docs/cross-project/d2-pause-dropin.md` and `.patch`) were not read in this pass.
- What it asks (V): one helper script plus drop-in files so that the lab arms (`hc-hold-*`, `d2-nightly-race`, their launcher loop) and the seven timers that already skip under `d2-gaming-mode` also skip or hold while a valid `/run/user/1000/orrery-pause` flag exists; the merge queue, coordinator watchdogs and tool-header "never covered" items stay uncovered; arms stop at the next cycle boundary; resume with a random delay; rollback is deleting the drop-in files.
- Our read (U, the lab lead's opinion, not a decision): (1) the card's names `hc-hold-*` and `d2-nightly-race` are not the arms of this note; today's arms are `andyrecert-*` run under launchers `lane-lab-*` and slotkeeper, which have no "cycle boundary" (an arm runs 10 to 320 min and is one run); a flag check at arm start only (never mid-run) is what the existing launcher can do cheaply, in `launch.sh` before it starts an arm (the load gate loop is the natural place) and in `slotkeeper2.sh`. (2) Mid-run stop of an arm voids an earned run, so for measured arm kinds the drop-in must be "do not start new" only (this matches the Orrery measured rule). (3) The nightly units and timers are ops-owned: the drop-in for them is an ops decision, and the owner has said nightlies stay outside the pause; the PR doc says the exemption is signed and quiet hours for nightlies are still to confirm (V: PR doc table). (4) We do not object to the "new arms wait" part; slotkeeper and the lead's launchers may be changed only after the owner approves TASK-159 and only in the arm-start paths, in a card that owns `tools/provingground/exp/launch.sh` (a lab-lane tool path; the exact owning lane is U until `tools/lanes/check.py --lane-of` is run for `launch.sh` and `~/.cache/tick/slotkeeper2.sh`, which is outside the repo and is the lead's own loop).
- Until approved, both policies stand as they are today (V: the lab lead memory note on the gaming load budget summary): (i) the owner's rule of 2026-12-20 and 2026-12-27: full use of the worker host 24/7 until revoked, nice 19, hidden instances, never i0, and "pause everything if a game runs", with the older rail start below 12 and stop above 14 five-minute load; (ii) the Orrery rule: measured arms finish through a game at weight 50, all others idle (V: PR doc). The two disagree for a running earned arm: today's rule says stop it, the Orrery measured rule says finish it. The owner is being asked by the Orrery session; this note only records both.

### (f) Honest arm durations, ttl versus cap, concurrency versus the soak cap

- Typical and max wall minutes: the table in (a). In short: Paladin recert 10 to 17 min, Druid and Assassin 25 to 115 min, Necromancer 70 to 197 min, Barbarian and Amazon G1 arms 158 to 324 min when they run to the 4000 vmin cap, lever arms 25 to 59 min at the 1000 vmin cap (V).
- ttl versus vmin cap: the cap is virtual game minutes (`ANDY_CAP_VMIN`, 1000 for lever nights, 4000 for G1) and ends the run deliberately (`rc 3 (stopped at the ANDY_CAP_VMIN cap, deliberate)`, V); the ttl is wall seconds set in the manifest (`start.ttl_s`, 20000 s = 333 min in the necro manifest; 36600 and 54600 s seen on older records, V `--list`). The longest observed finished arm is 324 min, below 20000 s, so a 20000 s (5.6 h) job deadline covers every observed finished arm with a margin of about 9 minutes at the extreme (V arithmetic); it does not cover older 54600 s settings, which were safety margins, not observed lengths (U: no finished arm over 324 min in this sample). Recommendation: a 6 h deadline (21600 s) for kind B/C arms, below the 8 h Release-button threshold (V: PR doc, "keep arm deadlines at or under 8 h").
- Concurrency: slotkeeper2 takes MAX as its first argument (10 at the last restart, V handoff) and counts alive `andyrecert-level.*` arms; `slotkeeper.log` shows it ran at 4 arms for 2318 of about 4600 samples, 5 to 9 arms for about 2400 and at most 9 (V: counted from `~/.cache/tick/slotkeeper.log`); the "4 concurrent arms" in the brief is the usual number, not the cap. Per manifest `max_arms` was 1 to 2 (V). The handoff rule is: drop the cap to 4 if load5 is above 32 or disk falls more than 10 GB per hour (V).
- Superseded by section 15 (owner decisions 2026-12-28): arms of 4 to 8 h run in a new mid-length class with its own cap, soak stays for runs over 8 h, so the 4 concurrent arms against a soak cap of 3 is no longer a conflict. Earlier reading, kept for the record: the brief states the worker host's soak cap is 3 and the pilot lane role has no soak class and at most 4 running (V for the role from the pilot doc: `builder`-type role, classes build, test, soak, max_running 6 for `builder`; the lane role `claude-lane-<lane>` has "build+test, max 4 running" per the lane-order memory). The policy file itself was not re-read here (U for the exact soak cap number). Result: yes, a conflict if arms ran as class `soak`: more than 3 arms (the observed 4 to 9) would exceed it; if arms run as the PR doc's new mid-length class with its own cap, the cap number is the owner's pick (PR doc table) and should be at least the slotkeeper budget the lead is allowed to use, i.e. 4 for the first stage and about 8 to run what the slotkeeper runs today. An arm longer than 8 h (none seen) needs the Release button.

## 15. Lab rules on pause and measured arms (owner decisions 2026-12-28, relayed by the Orrery session; coordinator ack)

V (source: owner decisions relayed in session, 2026-12-28). These supersede earlier U readings of pause semantics and the soak-cap conflict in this note.

1. When the owner games, arms idle, EXCEPT measured arms (G1/G2 gate arms with the Earned label, soak, baseline, fidelity, lockstep determinism-run). Those finish through the game at CPU weight 50 under the owner's signed exception.
2. A new mid-length class covers 4 to 8 h arms and has its own cap. Soak stays for runs over 8 h. The slotkeeper's 4 concurrent arms against a soak cap of 3 is therefore no longer a conflict.
3. For a run over 8 h the owner presses Release soak per run.
4. Nightlies ignore pause and DND through an owner-signed exemption, but still queue for resources.
5. Lab rule (coordinator-approved position): lever A/B nights (Unverified, capped, e.g. amahold/amajab against ammoctl) are not measured. They finish through a game only when the treatment and control arms run the same night; otherwise a pause skews the comparison.
6. Constraints unchanged: a lane arm never waits on Orrery, and no arm moves without the owner's explicit go.
