# Process re-measure, days 8 to 14 (2026-12-29 to 2027-01-04)

> status: SKELETON, prepared 2026-12-22 (TASK-75366, card procmeasure). The measurement window has NOT started: every "week 2" cell below is U (pending). Run the collector on or after 2027-01-05 (the window ends 2027-01-04 23:59 local, EST = UTC-5), fill the cells, then tick the card. No figure in this file may be copied from the baseline into a week 2 cell.

Baseline: process review R1 (`~/.cache/tick/procreview/R1-process-review.md` and evidence E1 to E4 beside it, window 2026-12-14 to 2026-12-21 13:20 EST; the worker host copy of the review, not in the repo). Sources of the baseline are the same files used here, so the two weeks are comparable. Tags: V = computed by the command named, S = inferred, U = not measured yet.

State on 2026-12-22 (V, `docs/probes/fable-gaps-2026-12-22.md` row P-1a and PX-8: worker env read on that day): `MERGE_FOLD_DONE=0`, `AUTO_DONE_HYGIENE=0`, `MERGEQ_AUTODONE_ALLTICKED_VERIFY=1`, no `MERGEQ_GATE_FALLBACK`, events.jsonl exists. So rows 1a and 1b of R1 are NOT enabled; if they are still 0 on 2027-01-04, the week 2 numbers are a second sample of the old behaviour, not a measurement of the gain. Record the env values again at collection time (command C0).

## Collector commands (run on the worker host, read-only)

Paths: queue `~/.cache/d2-mergeq/queue.jsonl`, events `~/.cache/d2-mergeq/events.jsonl`, log `~/.cache/d2-mergeq/worker.log`. Window variables: `LO=2026-12-29T00:00`, `HI=2027-01-05T00:00` (local EST). Baseline window for the same commands: `2026-12-14T00:00` to `2026-12-21T13:20`.

- C0 switches (V when run): `grep -E 'MERGE_FOLD_DONE|AUTO_DONE_HYGIENE|ALLTICKED_VERIFY|GATE_FALLBACK|HYGIENE_CLOCK|MERGEQ_ADD_HYGIENE' <worker settings file>`; say "the worker settings file", no path in the result.
- C1 wait queued to merged, per priority class (p3 docs, p5 code, p1 fix-red), median and p90 in minutes. The script below reproduced the E1 baseline on 2026-12-22 (V: p3 332 items 3.6 / 13.8, p5 284 items 9.6 / 31.8, p1 5 items 13.2 / 18.2 against E1's 3.6 / 14.3, 9.6 / 32.1, 13.3 / 104.9; the p90 differs slightly by percentile definition, the p1 p90 by n=5):

```
python3 - "$LO" "$HI" <<'PY'
import json,sys,statistics as st,datetime as dt,collections
tz=dt.timezone(dt.timedelta(hours=-5))
lo,hi=[int(dt.datetime.fromisoformat(a).replace(tzinfo=tz).timestamp()) for a in sys.argv[1:3]]
q=collections.defaultdict(list)
for l in open(__import__('os').path.expanduser('~/.cache/d2-mergeq/queue.jsonl')):
    try: r=json.loads(l)
    except ValueError: continue
    if r.get('exit')==0 and r.get('finished') and lo<=r['added']<hi:
        q[r['priority']].append((r['finished']-r['added'])/60)
for p,v in sorted(q.items()):
    v.sort(); print('p%d n=%d median=%.1f p90=%.1f'%(p,len(v),st.median(v),v[int(.9*(len(v)-1))]))
PY
```

- C2 red-main hours: `gh run list --branch main --workflow ci --limit 1000 --json conclusion,createdAt,updatedAt,headSha,displayTitle` (covers about 7 days; run it on 2027-01-05 so the window is inside the limit, else page by `--created`). An episode runs from the first failed `ci` run on main to the next successful one; sum the minutes and list the head titles (E1 section 3: all 7 red runs after 12-20 were `shared files (generated)` or `status sync (auto)` heads). Cross-check with the worker log: `grep -E 'holding .*CI red|SELFHEAL' worker.log` for the window.
- C3 status-sync commits on main: `git fetch origin && git log origin/main --since=2026-12-29 --until=2027-01-05 --oneline --grep='status sync (auto)' | wc -l`, and branch merges for the ratio: `git log origin/main --since=... --until=... --merges --oneline | wc -l`. Baseline command run on 2026-12-22 for 2026-12-14 to 2026-12-22 gave 777 (V; R1 quotes 752 to 12-21 against 613 branch merges). Expect about 0 after row 1c and 1a.
- C4 hygiene refusals at add: the add logs are not kept by the queue (E1 section 2 used `/tmp` logs, 3 days only). Count them from today on: ask the coordinator to keep `tools/mergeq.sh add` output, or count `failed` events with a hygiene reason: `python3 -c` over events.jsonl lines with `"event": "failed"`, grouped by `reason`. If neither exists for the window, the cell stays U (R1 section 5 asks for an add log; check whether row 4a, which moved hygiene out of add, makes the question moot).
- C5 hygiene refusals in the worker (baseline: 16 in 8 days, 40 min): `grep -c 'hygiene FAILED' worker.log` restricted to the window by its date rollover (the log has HH:MM only; date it by midnight rollover as E1 did) plus `failed` events.
- C6 second-pass count (baseline: about 11 of 54 hand-backs a day, S count by E2): count cards that were sent back after the first "branch ready" within the window; source is the coordinator handoff files and `git log --grep` of "fix" cards on the same branch. Mark S unless counted line by line.

## Table 1, R1 E1 to E4 figures, week 1 against days 8 to 14

| Measure | Week 1 (2026-12-14 to 12-21) | Days 8 to 14 | Source command |
|---|---|---|---|
| Wait queued to merged, p5 code, median / p90 | 9.6 / 32.1 min (E1 V) | U pending | C1 |
| Same, p3 docs | 3.6 / 14.3 min (E1 V) | U pending | C1 |
| Same, p1 fix-red | 13.3 / 104.9 min, n=5 (E1 V) | U pending | C1 |
| Queue wait only (added to worker start), p5 | 42 s / 21.9 min (E1 V) | U pending | events.jsonl `queued` to `merged` is the whole wait, no start event: U unless the worker log is parsed |
| Red main, episodes and minutes | 7 episodes, 454 min detect-to-clear over 8 days (E1 section 3 V; R1 quotes 190 min in 40 h for the ratchet and status-sync commits alone) | U pending | C2 |
| Status-sync commits on main | 752 to 12-21 against 613 branch merges (R1 V); 777 by 12-22 (V, git log) | U pending | C3 |
| Hygiene refusals at add | 7 refusals in 78 add logs, 3 days (E1 section 2 V); cardstate, ownscheck, leakcheck 0 | U pending | C4 |
| Hygiene failures in the worker | 16 in 8 days, 40 min, median 147 s (E1 V) | U pending | C5 |
| Second-pass hand-backs | about 11 of 54 a day (E2 S) | U pending | C6 |
| Lab arm-hours past read 1 with 0 boss decisions (E4) | 59 of 92.4 arm-h, 24.3 more invalid (E4 V) | U pending | owner of the lab lane; not a queue measure, outside this card's commands unless the lab lead supplies `results.json` totals |
| Coordinator relay lines (E4) | 90 in 16.6 h (E4 V) | U pending | the handoff relay count; with events.jsonl live the expected change is row 6 |

## R1 section 5 unknowns (acceptance 2)

| Unknown | Status on 2026-12-22 | To answer on collection |
|---|---|---|
| Card start stamps (`started:` at launch) | not found in `new_task.py` (V grep, fable-gaps P-5) | grep `started:` in backlog/tasks of cards created in the window; if absent, U and the owner decision (R1 rec 5) is still open |
| Preflight attempts per card | `queue.jsonl` `attempts` was always 1 (R1 V); events.jsonl has `queued`, `merged`, `failed`, `red`, `cleared`, `fallback`, no add-attempt line (V head of file) | count `attempts` values in the window; U if all 1 |
| Batch outcomes (size, pass or rollback) | per-gate timings exist in `result.timings`; batch size and rollback not logged as events (fable-gaps P-U, U) | read `result.batch` and `reason` of queue items; U if not derivable |
| Quiet ticks | not logged (fable-gaps P-U, U) | U unless a tick log was added |
| retrycaplab 235 min wait | cause not in the queue row (R1 V). Find the item by branch `agent/retrycaplab` in queue.jsonl, then the worker.log lines (holding / merge lock / CI red) between its `added` and `finished` | name the cause from the log or write U with what was missing |

## Verdict per R1 recommendation (acceptance 3)

Fill with "measured gain" (number and command), "unchanged", or "not yet enabled" (with the switch that is still off). Pre-filled facts are from 2026-12-22.

| R1 rec | What | Expected pre-filled state | Verdict on days 8 to 14 |
|---|---|---|---|
| 1 | Stop unchecked commits reaching main (fold done, delta gate in auto commits, no Queued commits) | 1a and 1b not enabled (`MERGE_FOLD_DONE=0`, `AUTO_DONE_HYGIENE=0`); 1c merged (procq, V merge) | U: re-read C0, then C2 and C3 |
| 2 | Ratchet as delta against main | card status U; check `docs/probes/fable-gaps-2026-12-22.md` and the board for the card | U |
| 3 | Lab stops at the decision read | lab-lane change, outside the queue | U: ask the lab lead for arm-hours of the week |
| 4 | Diff-scoped hygiene at add | merged (procq 4a, V `docs/process/merge-queue-process-changes.md`); procpre (75322) merged for local preflight, live pending | U: add duration from `result.timings` before and after |
| 5 | Standing go for filed waves | owner decision never answered (S, fable-gaps) | U: check `started:` stamps |
| 6 | Machine event log, direct merge notices | events.jsonl exists (V); notices stay a coordinator relay | U: line counts of events.jsonl in the window |
| 7 | Card by construction (`new_task.py --worker`, `finish.py`) | `--worker` and finish.py named in AGENTS.md (V); effect on second passes unmeasured | U: C6 |
| 8 | Remove dumb holds (gate fallback host, lock self-clear) | lock self-clear merged and deployed in code (V procq doc); fallback host unset (V env) | U: `cleared` events and hold minutes |
| 9 | Preflight runs the repeat-failure Go packages | no card found in this read (U) | U |
| 10 | Leakcheck false positives | no card found in this read (U) | U |

## What this skeleton did not do

- No week 2 figure is filled: the window is 7 to 13 days in the future (V, date 2026-12-22).
- The review files live under the coordinator's cache on the worker host, not in the repo; the baseline numbers above were read from them on 2026-12-22 (V) and the repo-side restatement is `docs/process/merge-queue-process-changes.md` and `docs/probes/fable-gaps-2026-12-22.md`.
- No live game, no worker, no queue operation was run; all commands above are read-only. Only C1 and the C3 baseline were executed (offline, today) to check the commands work.
