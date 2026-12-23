# Queue feeder and idle report

> status: current (card queuefeeder, TASK-75395). Offline only; the live check (box 4 of the card) is the owner's.

`tools/queue-feeder.sh` adds finished `agent/*` branches to the merge queue one at a time. `tools/idle-report.sh` prints how long each lane had nothing in the queue. Tests: `bash tools/queue-feeder_test.sh`, `bash tools/idle-report_test.sh` (fake mergeq, throwaway git repo; V: both pass, the real queue is never touched).

## Feeder behaviour (V: covered by the shell test)
- List file: one `agent/<name>` per line, `#` comments. Default `~/.cache/d2-queuefeeder/list.txt` (`--list F`). State, log and scratch files sit in the same directory (`QF_DIR`, `--state`, `--log`).
- Skip: built-in `tapsafe` and `catanav`, plus every name or glob in the skip file (default `~/.cache/d2-queuefeeder/skip.txt`, `--skip F`). Put the CFG-chain branches there until the coordinator releases them; remove the line to release.
- Per pass: the first branch that is not in the state file, not already in `main`, not skipped and not held. Held (this run only, logged `HOLD`): no worktree, dirty worktree (`git status --porcelain`), or (real add only, never in `--dry-run`) `tools/preflight-local.sh` (run inside that worktree, override `QF_PREFLIGHT`) not clean.
- Add: `$MERGEQ add BRANCH` (default `tools/ops.sh run mergeq.sh`, i.e. the ops checkout, read-only use of its `add` and `list`) in the background, bounded by `--add-timeout` (900 s). It prints `queued #N ...`; the feeder polls `$MERGEQ list --all` every `--list-poll` s (20) until `#N` is `merged` (state: merged) or `failed`/`dropped` (state: failed), and never retries a failed one. After `--wait-max` s (7200) it exits 3 and adds nothing else.
- `--once`: one branch, then exit. `--dry-run`: cheap rehearsal (seconds): reads the list, skip and state files and the dirty-worktree check, logs `DRY-RUN would add` or the skip/HOLD lines, runs no preflight and no mergeq; so it does not prove a branch passes preflight (the real add does). Without `--watch` it exits when nothing is eligible; `--watch` re-reads the files every `--poll` s (60).

## Owner steps (the owner runs these; the agent did not)
```
# 1. the list and the skip list
mkdir -p ~/.cache/d2-queuefeeder
printf 'agent/example\n' > ~/.cache/d2-queuefeeder/list.txt
printf '# CFG-chain branches go here\n' > ~/.cache/d2-queuefeeder/skip.txt
# 2. rehearse (seconds, no preflight)
tools/queue-feeder.sh --dry-run
# 3. start it under a ttl (8 h), watching
tools/agentrun.sh queuefeeder --ttl 28800 -- tools/queue-feeder.sh --watch
# 4. watch / stop
tail -f ~/.cache/d2-queuefeeder/feeder.log
tools/agentreap.sh queuefeeder
```
There is no daemon unit: restart after the ttl by repeating step 3 (a unit or timer is the owner's call). It does not restart or stop the merge queue worker. Live check: one listed branch is added and merged.

## Idle report
`tools/idle-report.sh [--queue F] [--lanes F] [--hours N]` reads `~/.cache/d2-mergeq/queue.jsonl`.
- V (read from the file 2026-12-22): one JSON item per line with `id`, `branch`, `status`, `added`, `started`, `finished` (epoch s, null while open), `priority`.
- U: the store has no agent start/stop events and no lane. Proxy used: an agent is "running" from the item's `added` to its `finished` (now while open); busy minutes per lane are the union of those intervals inside the window (default 24 h), idle = the rest. A real per-agent figure needs the agent registry (`~/d2d-lab/procs`) or the status board, not the queue log (U).
- Lane: `--lanes FILE` (`branch<TAB>lane`), else the item's own `lane` key, else `all`.
