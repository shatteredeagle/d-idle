# Reboot runbook: take the worker host down and bring the coordinator and all lanes back

> status: new (card reboot, 2026-12-27). Script `tools/lanes/bootstrap.sh`, offline test `tools/lanes/bootstrap_test.sh` (fakes for supervise.sh, systemctl, mergeq, agentreap and the terminal app). Never run against the real system by its author: every `post` and `pre` step below is U (unverified live) until the owner has done one reboot with it. Tags: V verified (how), S secondary, U unverified.

## Owner cheat sheet (type these, in this order, nothing else)

Run from the coordinator worktree: `cd ~/code/d2lod-wt/coordinator` (finding, 2026-12-31 reboot: the long-lived main checkout `~/code/d2lod-bot` is stale and has no `tools/lanes/bootstrap.sh`; the d.idle anchor shell stays where it is, do not `cd` it). Two host values must be set, in the environment or the gitignored `local.env` of that worktree: `LANESUP_APP_BIN=<terminal app binary>` (the `d2-lanewatch` unit sets it for itself, an interactive shell does not; `check` warns when it is missing) and `LANESUP_COORD_DIR` (bootstrap defaults it to `~/code/d2lod-wt/coordinator`; if the coordinator's claude starts in the main checkout the sidebar shows the coordinator outside the `d.idle` group, because it nests a space by its first terminal's cwd; re-nest a live one by moving a terminal that is in the worktree to tab position 1, `tab.move`, U).

```
# BEFORE the reboot
tools/mergeq.sh list                       # nothing may say "running"; wait, or tell the coordinator to hold the queue
tools/lanes/bootstrap.sh plan              # read it: handoffs, merges, arms still alive
#   tell the coordinator in its session: "write all handoffs now, then stop"; it asks the lanes. Wait for "done".
tools/lanes/bootstrap.sh pre               # dry run, check the STALE lines are gone
tools/lanes/bootstrap.sh pre --go --arms NAME,NAME   # NAME = the lab arms you want stopped (names from the "not stopped" list)
#   now reboot (you do it; the script never does)

# AFTER the reboot (log in to the desktop, open the terminal app window)
tools/lanes/bootstrap.sh check             # units, timers, merge queue; lanes show "not running" here, that is expected
tools/lanes/bootstrap.sh post              # dry run: read the plan
tools/lanes/bootstrap.sh post --go         # starts units, merge queue, lanes (coordinator last), then runs check
tools/lanes/bootstrap.sh check             # must end "check: all good"
```
If a line says WARN, jump to "Failure modes". Then tell the lab lane to restart its arms (section "What is lost").
`tools/lanes/bootstrap.sh` with no argument is `plan`: read-only, safe any time.

## What the script does and never does
- `plan` = `pre` plus `post` printed as a dry run. `pre` and `post` act only with `--go`. `check` is always read-only and exits 1 on a problem.
- Never: reboot or shut anything down; kill by command pattern (lanes stop through `supervise.sh stop`, arms through `agentreap.sh <exact registered name>`); write or print a secret. Host values come from `tools/env.sh` (`local.env`), the home from `$HOME`.
- Environment overrides (tests and odd hosts): see the header of the script (`BOOT_*`).

## Before the reboot: the drain (`pre`)
1. No merge may run: `tools/mergeq.sh list` has no `running` row (the script refuses with `--go`; `--force` overrides). A merge cut off by a reboot may leave a half-finished push for the watchdog to repair (U).
2. Every lane and the coordinator must have a fresh handoff (`~/.cache/tick/lane-<lane>-handoff.md`, `coordinator-handoff.md`, younger than `BOOT_HANDOFF_MAX_AGE`, 30 min). Only the sessions can write them: ask the coordinator, which messages the lanes. The script cannot do this for them; it names the stale ones and, with `--go`, refuses until they are fresh (`--force` overrides).
3. `pre --go` writes `~/.cache/tick/prereboot-<timestamp>.txt` (supervise status, merge queue, registered processes, unit states), then `supervise.sh stop` for each lane in the order api bot decomp hero lab ops ui and the coordinator LAST (the coordinator is the one that may still answer lanes while they stop). A stop writes "stopped on request" to the handoff, so `lanewatch` does not alert.
4. Lab arms are never stopped by default. The script lists registered live processes (`agentreap.sh --list`); name the ones to stop with `--arms NAME,NAME`. A lane's own arms (for example `lane-lab-*`) belong to the lane: let the lab lane finish or checkpoint them first.

## What survives a reboot and what does not
Survives (V: `loginctl show-user` says Linger=yes on the worker host; the unit and timer lists below are from `systemctl --user list-unit-files` and `list-timers` on 2026-12-27):
- User timers and services that are enabled return by themselves: `d2-lanewatch`, `d2-coordinator-watchdog`, `d2-mergeq-watchdog`, `d2-autodeploy`, `d2-cpureserve-{start,end,guard}`, `d2-pg-nightly`, `d2-nightly-race`, `d2-gate-measure`, `d2-runjanitor`, `d2-tmpjanitor`, `orrery-baseline`, `labctl-watch`, `claude-remote-control`. `bootstrap.sh post` starts any that did not.
- Files: repo worktrees, `~/.cache/tick/*` (handoffs, `lanesup/` state), `~/d2d-lab`, the private fork, the merge queue's own state, saved game files.
- The cpu reserve drop-in (`/etc/systemd/system/user@.service.d`, written by `owner-apply.sh`) and the user slices. U that cpuset delegation is live after boot: `tools/cpureserve/cpureserve.sh status` (look for "delegated: YES"; if NO, see `owner-apply.sh`).

Does NOT survive (S: how the host is built; V where marked):
- The terminal app window, its spaces and every lane session (V: lanes are `claude -n` in spaces of the owner's terminal app, state in `~/.cache/tick/lanesup/*.{pid,ws,launches,boot.txt}`; the pid files go stale).
- Lab processes: `d2d.*`, `d2bot`, `d2scenario`, door-bench batches, manifest nights, and the A2 proving-ground leg (`d2d.rebase-*`). Their flock and agentrun registries (`~/d2d-lab/procs` entries turn "dead" in `agentreap.sh --list`; stale records are removed, never signalled). VMs of the owner are not ours.
- `/tmp` (tmpfs): anything staged there, labrun scratch.
- The coordinator's crons (tick `7,22,37,52 * * * *` and the weekly one `7 22 * * 3`): session-only (V: coordinator lane file, start-of-session step 2). The fresh coordinator recreates them from its handoff.
- ssh sessions to other hosts, the merge queue worker process (the watchdog or `post` restarts it).

## What is lost and how to restart it
Pre-reboot, the lab lane writes into its handoff, for each: name, restart command, state dir. The coordinator or the lab lead does the restarting after `post`.
- A2 leg (`d2d.rebase-*`): U (restart command not found in the repo). The round state is on disk; `tools/fork/rebase.sh status --branch didle/rebase-<date>` shows it and `rebase.sh continue --branch didle/rebase-<date> --verify` resumes a round (S: header of `tools/fork/rebase.sh`).
- Manifest nights, door-bench batches, scenarios: U (no single command; restart from the lab lane's handoff and the run's own doc). Results of a cut run do not count; record the cut in the handoff.
- Soaks and game instances: the lab lane restarts them under its own rules (`docs/process/` of the lab lane); this runbook does not start any game.

## After the reboot: the ordered steps (`post`)
1. Log in to the desktop and open the terminal app (the script cannot start a GUI app; `post --go` waits for `<app> ls` to answer and stops if it never does).
2. User units and timers (`systemctl --user is-active`), start the inactive ones.
3. Host values: `local.env` present in the checkout, cold dir and the NAS mounts back (`D2_COLD_DIR`; U that every mount returns by itself, check `mount`).
4. Merge queue worker: `tools/mergeq.sh daemon status`, `daemon start` when stopped (the watchdog does this within 5 min anyway). The queue then continues by itself; nothing to re-add.
5. Lanes, one by one: `supervise.sh start <lane>` (reset first when the launch counter is at the limit or the handoff ends in STOPPED), wait until `status` says running. Order: api bot decomp hero lab ops ui, then coordinator.
6. `check`, then `tools/lanes/lanewatch.sh --dry-run` shows no alert.

Why the coordinator goes LAST on start (decision): on boot it reads the board and messages lanes; a lane that is not up yet loses that message. Lanes start from their own handoffs and need no coordinator. The cost is a few minutes with no coordinator, which the 40 and 60 minute thresholds of `d2-coordinator-watchdog` (stale heartbeat: push at 40 min, a `claude --resume --bg` attempt at 60 min; U whether it would race the supervisor) do not reach. Why it goes LAST on stop: it can still answer lanes while they drain.

## What each session does on start
- Each lane (boot prompt in `~/.cache/tick/lanesup/<lane>.boot.txt`, V): reads its handoff and the board, then starts its `/loop` (prompt file `lane-<lane>-loop-prompt.md` if present).
- The coordinator (V): reads `coordinator-handoff.md` and the board, recreates the tick and weekly crons (confirm with CronList), then continues the loop. The owner does not need to recreate crons.
- Sessions start with the flags in `CLAUDE_ARGS` (V: the running sessions have none besides `-n` and, for the coordinator, `--remote-control didle-coordinator`). Permission prompts then wait for the owner, as before.

## Failure modes
| Symptom | Cause | Fix |
| --- | --- | --- |
| `post` stops at "terminal app answers" | app not open or not logged in yet | open the app window, rerun `post --go` (idempotent: running lanes are skipped) |
| `LANESUP_APP_BIN is not set` | the owner's shell does not carry it after a reboot (V 2026-12-27: the user unit `d2-lanewatch.service` sets `LANESUP_APP_BIN=<app binary named in the unit>`; the lane loops started by hand did not carry it, and a `start` without it fails after `stop` succeeded) | run `start` as `LANESUP_APP_BIN=<app binary named in the unit> bash tools/lanes/supervise.sh start <lane>` or put `LANESUP_APP_BIN=<app binary named in the unit>` in `local.env`; `supervise.sh` reads it through `tools/env.sh`. Always `start` right after `stop`, in two separate commands, not one chained call |
| lane "not running" but a pid file exists | stale pid (V: `loop_alive` checks the cmdline, so a stale pid reads as not running) | `post` starts it; if start refuses, `supervise.sh reset <lane>` |
| `STOPPED: too many restarts` in a handoff, or launches >= 3 | rate limit (`LANESUP_MAX_RESTARTS`, 3 per hour) | `post` resets and starts; if it trips again read the handoff for the cause first |
| lane starts but sits at a login or trust prompt | claude login expired or new worktree trust | open the lane's space in the app, answer, it continues; the supervisor does not answer prompts |
| coordinator not visible in remote control | `claude-remote-control.service` down or the session name unused | `systemctl --user restart claude-remote-control`; the coordinator session registers `didle-coordinator` itself |
| `mergeq daemon start` fails | worker host not ready, board unreachable | `tools/mergeq.sh status`, wait, watchdog retries every 5 min |
| `lanewatch` alerts after `pre` | a stop that did not write "stopped on request" | harmless; clears when the lane runs |
| `check` WARN about load or disk | boot-time jobs still running | rerun in 5 minutes |

Recovery of one lane at any time: `tools/lanes/supervise.sh status <lane>`, `reset <lane>`, `start <lane>` (details: `docs/process/lane-supervisor.md`).

## Verified and not
- V (offline): `bash tools/lanes/bootstrap_test.sh` (stop order with the coordinator last, start order with the coordinator last, reset on STOPPED, refuses on a running merge and on stale handoffs, only exact arm names, no reboot or pattern-kill call, idempotent second `post`).
- V (read-only on the host, 2026-12-27): `bootstrap.sh check` and `plan` ran against the real system and changed nothing; the unit list and the lane state files match the lists above.
- U: `post --go` and `pre --go` on the real host; the real terminal app startup order; the cpuset delegation after boot; restart commands for the A2 leg and manifest nights; the coordinator watchdog interaction.
- Live check for the card: the owner reads the cheat sheet and runs `bootstrap.sh plan` and `check`; ideally one real reboot, then record the result here.
