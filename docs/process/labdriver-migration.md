# Migrating the earned-run driver to tools/labdriver

> status: current (card labdriver2, 2026-12-10). Follows `docs/process/lab-driver.md` (the design; section 7 there is the short version of this page). Tags: V = ran in this card (unit tests with fakes, a read-only migrate against the real phase-2 dir), S = read from the old scripts, U = not run live.

> 2027-01-01 (owner, Q16): the load1-below-14 start gate is a coordinator queue-stability default, not a rule for lab arms; lab arms have no load limit. Whether the code (`load_max`) changed is UNVERIFIED.

Old driver: `phase2b.sh` (the worker host 4 slots plus one M4 slot) and the per-class M4 chains `wave13*.sh`, all scratch files under `~/.cache/earnedrun`. New: `tools/labdriver` (`labdriver.py run`).

## 1. Gap table (phase2b.sh and wave scripts against labdriver)

| Behaviour of the old scripts (S) | labdriver before this card | now |
|---|---|---|
| Job TTL 12 h worker, 8 h M4 (`TTL_*` env vars, `TTL_M4`) | progress watchdog (stall 45 min) plus hard cap 24 h / 16 h | same; to keep the old limits set `driver.cap_s` to 43200 / 28800 (example config) |
| A run that ended without `results.json` at elapsed >= ttl - 300 s is a TTL: not a try, last clvl/area logged, 3 per row then `ttlgiveup` | only the driver's own cap kill was a TTL; a run ended by the host's TTL (labmac `--ttl`, agentrun `--ttl`) landed in the infra-fail branch and cost a try | GAP CLOSED: `_fail` classifies by `cap - ttl_slack_s` (300 s); TTL, `ttl_kills`, give up at 3, last clvl and age in the log line (V, 3 tests) |
| Tries: incremented at start, max 3, TTL decrements | incremented on failure, max 3 | equivalent. Import differs by one only for a row that was in flight when the old driver stopped (see 3.2) |
| M4 finished only when `RUN.txt` ends in an `rc` line; a flaky `labrun jobs` is not proof | `M4Host.trust_alive = False`, `rc()` reads `RUN.txt` over ssh | already covered (V, existing tests) |
| `labmac run` exit 75 (busy) starts nothing, probe every 10 min; failed start in the wave scripts sleeps 300 s | `M4Host.start` raised and would have crashed `tick()` | GAP CLOSED: a refused start is caught, never a try; backoff 600 s for rc 75, else 300 s (V, 2 tests) |
| `tools/mirrorfacts.sh` before every M4 start | missing | GAP CLOSED: config `m4_pre` |
| Worktree cwd, `D2D_AGENT`, `LABMAC_STATE` per driver (separate labrun mirror) | commands ran in the driver's cwd, no env | GAP CLOSED: config `cwd` and `env` for both hosts (V) |
| Queue `queue.txt` re-read every loop (trims, added rows took effect at once) | read once at start | GAP CLOSED: `run` reloads on mtime change, `Driver.set_rows` keeps job state, a parse error keeps the old queue and logs (V) |
| Queue format `row class seed` | same plus optional arm and `[host]` headers | compatible: the old file parses unchanged; `migrate` writes it with the arm column |
| Pause | SIGSTOP of the driver only (the jobs kept running; the wrapper kills the group if the driver exits) | `labdriver pause` SIGSTOPs the JOBS, stops starting and does not age them. Different semantics, see 3.3 |
| Ledger `jobs15.txt` (one line per start) and `driver.log` | `driver.log` only | GAP CLOSED: config `driver.ledger` appends start / done / TTL / INFRA lines |
| Labels and `summarize.sh` into `sum/<id>` for `compare.py` | results bound in `results.json` (`label` from `official`), `compare` reads it | covered. `sum/` is no longer written; the old `compare.py` keeps working on old rows only |
| Adopt live jobs of an older driver (pid files) | `migrate` leaves live rows queued and lists them | by design: switch only when none is live (3.1) |
| `ttlkills` and `ttlgiveup` state files | not imported | GAP CLOSED in `migrate` (`ttl_kills`, giveup; a row at 3 tries is giveup, as the old `next()` skipped it) |
| Load gate < 14 (superseded for lab arms, Q16) | `load_max` | covered |

Not covered, on purpose: the old driver's TTL adoption (4 h, 14400 s) of runs started by `phase2.sh`; that case is gone once no pid file exists.

## 2. What the new pieces are (all in `tools/labdriver`, tests in `test_labdriver.py`, class `Phase2bParity`, 9 tests, V with fakes)

`core.Driver._ended_by_cap`, `_fail` (TTL class), `_start` (refusal backoff), `set_rows`, `note` (ledger); `hosts._runner` (cwd/env), `M4Host.start` (`m4_pre`); `labdriver.py run` (queue reload, ledger path expanded); `migrate.py` (ttl_kills, giveup). Example config: `tools/labdriver/phase2b.config.example.json` (the old limits, the old worktree and mirror state, the jobs ledger). `worker_run_cmd` points at the existing `run_one.sh`: its dir `~/d2d-lab/phase2/runs/ROW-SEED` with `RUN.txt` (`rc N`) and `out/` is exactly what `WorkerHost` reads (S, from reading both).

U (not run live): the real `WorkerHost`/`M4Host` against the lab, `labmac.sh status` as the M4 capacity probe (it replaces the 10-minute probe; a busy M4 answers by exit code), SIGSTOP of an M4 job.

## 3. When to switch

Only at a batch boundary: a point where the old driver has nothing running and nothing it must still adopt.

1. Check (all must hold): `ls ~/.cache/earnedrun/phase2/state/*.pid ~/.cache/earnedrun/phase2/state/*.m4` is empty; `tools/agentreap.sh --list` shows no `phase2`, `phase2b` or wave agent; no M4 job of the old chains is listed by `labrun jobs`. V on 2026-12-10: the phase-2 dir had no pid or m4 files and its driver log ends with `ALL DONE`; 23 of 24 rows were done with bound results (a dry migrate, read-only).
2. Rows in flight at the old driver would be started a second time. If one is live, wait for it; do not migrate "around" it. A row whose old `.tries` already counted the in-flight attempt is off by one after import: lower its tries by hand in `state.json` if it matters.
3. Pause semantics: the old chains were paused by freezing the driver. If a chain is still frozen (a `T` state process of `phase2`/`phase2b`), its jobs are still running under the wrapper: that is a live row, case 2. Never `CONT` the old driver after the new one has started.

Steps (the coordinator, or an agent the user briefs):
1. `python3 -I tools/labdriver/labdriver.py migrate --old-state ~/.cache/earnedrun/phase2 --old-sum ~/.cache/earnedrun/sum --state ~/.cache/labdriver/phase2 --arms arms.json` (read-only on the old dirs).
2. Copy `phase2b.config.example.json` to `~/.cache/labdriver/phase2.config.json`; check `cwd` (a clean worktree of the tip to be run), `LABMAC_STATE`, `m4_ssh` or `MACLAB_M4_SSH`.
3. `labdriver.py status --state ~/.cache/labdriver/phase2`, then `run --once` with the queue as is: it starts at most the free slots; stop there and read `driver.log` and the ledger before letting it loop.
4. `tools/agentrun.sh labdriver --ttl <secs> -- python3 -I tools/labdriver/labdriver.py run --state ~/.cache/labdriver/phase2 --queue ~/.cache/labdriver/phase2/queue.txt --config ~/.cache/labdriver/phase2.config.json`. One driver per host set.
5. Pause and resume: `labdriver.py pause|resume --state ...` (freezes the jobs; time paused is not counted against the cap or the watchdog).

## 4. Rollback

The new driver never writes to the old dirs, so rollback is: `tools/agentreap.sh labdriver` (stops the driver and the jobs it started through agentrun; M4 jobs: `tools/labmac.sh cancel <job>` per `labdriver.py status`), then rows it finished are in `~/.cache/labdriver/phase2/results.json` and in the hosts' own result dirs; copy any `results.json` of a finished row into `~/.cache/earnedrun/sum/p2-ROW-SEED` (worker) before restarting `phase2b.sh`, since the old driver only skips rows that have one. Rows the new driver left running are live rows for the old one (3.2): wait for them. Config-hash refusals and `giveup` rows stay in the new state only; re-queue them in the old `queue.txt` by hand.
