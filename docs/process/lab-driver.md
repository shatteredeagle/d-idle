# Lab driver (card labdriver)

> status: current (card labdriver, 2026-12-09). Source: recommendation 3 of `docs/research/setup-failures-fable-review-2026-12-09.md` (root cause 4: the drivers of the most expensive runs were untested scratch files with guessed limits). Replaces `phase2b.sh`, `summarize.sh` and `compare.py` under `~/.cache/earnedrun`. Tags: V = ran in this card (unit tests, a read-only migration of the real state dir), S = from the review or the scratch files, U = unverified (no live run was made).

> 2027-01-01 (owner, Q16): the load1-below-14 start gate is a coordinator queue-stability default, not a rule for lab arms; lab arms have no load limit. Whether the code (`load_max`) changed is UNVERIFIED.

Code: `tools/labdriver/` (Python 3, stdlib only; `core.py` logic, `hosts.py` real hosts, `compare.py`, `migrate.py`, `labdriver.py` CLI). Tests: `python3 -I tools/labdriver/test_labdriver.py` (33 tests, fake hosts and a fake clock, no wall-clock ceiling, V).

## 1. Verbs

```
labdriver.py run     --state DIR --queue FILE [--config F] [--arms F] [--once] [--interval S]
labdriver.py status  --state DIR
labdriver.py pause   --state DIR      SIGSTOP every running job (the pgid), start nothing new; the watchdog and cap stop counting
labdriver.py resume  --state DIR      SIGCONT, progress clock restarts
labdriver.py compare --state DIR [--state DIR2]
labdriver.py migrate --old-state D --old-sum D --state DIR --arms F
```

Queue file: `row class seed [arm]` per line, `[worker]`, `[m4]` or `[any]` section headers, `#` comments. A row name must match `[A-Za-z0-9][A-Za-z0-9._-]*`: a name with `@`, a glued-on job id or shell characters is an error, not a new row (the polluted control names of 12-08). `arms.json`: `{"nofloor": {"knob": "<group.key>", "value": 0}}`; the control arm has no entry. State lives in one `state.json` (jobs, results, paused) plus `driver.log` and `results.json` (the bound records).

## 2. Slots and hosts

One queue per host, one driver per host set: two drivers on one four-slot host is what produced 76 refused starts (review R16). Slots: Worker 4, M4 1 (the mirror/worktree rule: one job per mirror), both overridable in the config (`driver.slots`). A start also needs `host.capacity() > 0` (Worker: load1 below 14, as the old driver; the M4: `labmac.sh status` exit 0) and no leftover lab process (`host.orphans()`; the Worker hook is empty until an orphan check is wired, U). `tools/capacity.sh` hangs (docs/process/second-worker.md), so it is not called; use `capacity_cmd`-style replacement in `hosts.py` if the worker host check (idle + nice >= 25 percent) is wanted.

## 3. Watchdog instead of a TTL

A run is alive while its bot log shows a new `minute` line whose (clvl, xp, age) differs from the last one. Kill only on:
- STALL: no change for `stall_s` (default 2,700 s, U: the bot logs a minute line every few wall seconds at 5 to 13x, so 45 minutes is hundreds of missing lines). Counts as a try.
- TTL: a host-level hard cap, `cap_s` worker 24 h, m4 16 h, three times the longest measured wall time (S, review and results.json `wall_sec`): Worker Sorceress earned runs 12,401 to 19,982 s (V, results.json of 12-08/12-09), the review quotes 5 to 8 h on a loaded host; M4 Paladin 380 to 590 virtual minutes (20 to 50 wall minutes, S driver.log); Sorceress 1,262 to 3,859 virtual minutes (V, the migrated results). Logged as `TTL`, NOT a try, at most 3 per row, then `giveup`. The cap is also the agentrun `--ttl` plus 6 h, so the wrapper never kills first.
Paused time (pause verb) is not counted against either.

## 4. Finished, retries, binding

- M4: finished only when the job's `RUN.txt` has an `rc N` line. A job missing from `labrun jobs` is NOT finished (the 12-08 bug, review R02): it is logged once and keeps running under the watchdog. A fetched dir without `results.json` or without `rc` is never judged.
- Worker: finished at the `rc` line; a process that is gone without one is an infrastructure failure.
- Retries: an infrastructure failure (process gone, `rc` without usable results, STALL) is retried twice (3 attempts), then `giveup`. A bound `results.json` is final, GREEN or RED: that seed is never rerun.
- Every result is bound to {row, class, seed, arm, tree (bot commit), host, config hash, row hash} in `results.json`; results whose `id/class/seed` differ from the job are REJECTED (`BINDING MISMATCH`).

## 5. kill from the assert

Before a start: `assert_treatment` compares the arm's declared knob with the bot's effective configuration dump (hook `Driver.probe(row)`; card effcfg is built in parallel, until it merges the hook returns None: the start is allowed with a `WARN`). A treatment whose knob does not resolve to its declared value, an undeclared arm, or a control that already carries a treatment value is REFUSED (state `refused`, not a try). After the start, the run must report a config hash (log line `effcfg` or `effective_config` with a `hash` field, U: the name is the effcfg card's to confirm; adjust `_hash_from_log` in hosts.py) within `config_wait_s` (10 min); a different hash, or none, kills the run (`CONFIG`, not a try, refused). Wire-up when effcfg merges: pass its dump function as `probe` in `labdriver.build`.

## 6. Compare

`compare.py` reads `results.json`. A kill is the `boss_killed` assert (V: present in results.json of the 12-08/12-09 runs), not a log line; `UNKNOWN` when the assert is missing. One table per (class, arm, row) with host, build and config hash in every line; never pooled. Warnings: `CONFOUND` (an arm ran on another host or build than its control, or has no control), `MIXED` (one arm pools hosts or builds), `POLLUTED` (one row name with two row hashes), `CHEATED` (writes after start > 0).

## 7. Migration (the coordinator does this at a batch boundary; nothing here touches the live runs)

1. Dry import, read-only on the old files: `python3 -I tools/labdriver/labdriver.py migrate --old-state ~/.cache/earnedrun/phase2 --old-sum ~/.cache/earnedrun/sum --state ~/.cache/labdriver/phase2 --arms arms.json` (V on 2026-12-09 against the real dir: 24 rows, 21 done with bound results, 2 live). It writes only the new state dir: `queue.txt` (arm taken from the row suffix when it is an arm of `arms.json`), `state.json`, `results.json`. Write `arms.json` with the real knobs of nofloor, potion and chicken first.
2. `labdriver.py compare --state ~/.cache/labdriver/phase2` replaces `compare.py` at once (it only reads).
3. Rows live in the old driver (`state/*.pid` or `*.m4`) are left queued and listed. Do not start `run` while any is live: let `phase2b` finish them (its TTL and adoption logic is unchanged), or stop that agent yourself, then start `run`. Never both on one host.
4. Config for `run`: `worker_run_cmd` (a template with `{row} {cls} {seed} {dir}`; the Worker job must write `RUN.txt` with an `rc N` line under `{dir}` and its output under `{dir}/out`, as `run_one.sh` does, but into the new runs dir), `m4_ssh` or `MACLAB_M4_SSH`, optional `driver` overrides. U: the real hosts were not run by this card; first use `run --once` with an empty queue to check `status`, then one row.
5. Stopping the old driver and the old chains is separate from this: `pause` only freezes what the new driver started.
