# Merge queue profile, second round (2026-12-20)

> status: research, proposals only. Card `queuespeed2` (TASK-75257), follow-up of TASK-312. Every change below is marked "needs owner go"; nothing was applied. Earlier round: `docs/research/merge-queue-profile-2026-11-11.md`; speed flags: the ops repo `docs/process/merging-speed.md` summary in `docs/process/queuespeed.md`.

Tags: V = verified (how), S = derived from a verified number, J = judgment or guess.

## 1. Data

- V: the merge queue's record (`queue.jsonl`, the ops checkout was present, `tools/mergeq.sh list` ran read-only) read directly: items finished in the last 24 h at the time of reading: 163 (158 merged, 4 failed, 1 dropped by hand). `MERGE_TIMINGS=1` is now on in the worker env, so 51 of the 158 merged items carry `result.timings` (50 in the 24 h window); the other 108 have none. J: those are the batched items (the worker log shows batch merges, one gate and one push for several items; only the batch head records phases). Medians below come from the 50 items with timings only.
- V: the worker env (`~/.config/d2-mergeq/env`, read) has `MERGE_PF_CACHE=1`, `MERGE_GATE_PARALLEL=1`, `MERGE_SCOPED=1`, `MERGE_GATE_CACHED=1`, `MERGEQ_BATCH_CODE=1`, `MERGE_BATCH_PF_PAR=2`, `MERGE_RACE_PARALLEL=0`, `MERGE_FOLD_DONE=0`, gate host the remote worker. So the speed flags of the 11-26 round are already on, except race-parallel and fold-done.
- Not available: per-step preflight lines (`preflight: timing leakcheck/hygiene`) are not kept in the worker log; only the summed `preflight` phase is. The split inside preflight is therefore J (section 3).

## 2. Measured stage timings, last 24 h (V, seconds)

| stage | docs items (25) median / p90 / sum | code items (26) median / p90 / sum |
|---|---|---|
| preflight (before the lock) | 123 / 158 / 3204 | 143 / 208 / 4081 |
| gates (after the merge, under the lock) | 13 / 17 / 360 | 307 / 541 / 9239 |
| merge (merge, sharedgen) | 12 / 14 / 309 | 14 / 21 / 396 |
| push | 3 / 3 / 67 | 3 / 3 / 72 |
| ci-wait, cleanup, lock-and-clone-checks | 0 / 1 / 2 | same |
| whole item run (started to finished) | 157 / 194 | 546 / 742 |

"Docs" = no go-whole or go-race timing recorded; "code" = one of them present.

Gate detail (code items with a go-whole run, 26): `go-whole-secs` median 271 s, p90 312 s (sum 5729 s); `go-whole-pkgs` median 147 packages tested; `go-whole-cached` median 100 (about two thirds served from cache); `go-race-secs` (22 items) median 40 s, p90 185 s. `load1x100` median 27.3 on the gate host (load1 times 100: a busy host).

Queue level (V, same 24 h): 158 merged in 93 distinct finish events (batches merge several at once). Median gap between consecutive merge events 568 s (S; includes empty-queue time, so it is demand-limited in part). Queue wait (added to started) median 745 s, p90 10158 s. Whole item run of all merged items, median 685 s, p90 1238 s, max 1563 s (these figures include batch runs of several items). Failures 4: two preflight hygiene failures (card state), one preflight phase over its 300 s budget, one commit failure.

Reading: the card's "hygiene preflight about 157 s" matches the docs-item run median of 157 s (V); of that, preflight is 123 s, i.e. 78 percent. For a docs-only item the lock section is 28 s. Preflight is the single largest stage for docs items and the second largest for code items; the whole-repo go-whole run (271 s) dominates code items.

## 3. Existing trims (what a, b, e were, and their state)

The candidates a, b, e are lettered in section 5 of the 2026-11-11 profile (V, read in the repo; `docs/process/queuespeed.md` item 4 says "profile candidates a, b, e"). No other doc in docs/ci.md, docs/process or docs/merging* defines trims by letter (V, grep "trim").

| id | what | state now |
|---|---|---|
| a | gate only changed packages plus dependents | built as `MERGE_SCOPED=1` (`tools/gate_scope.py`), ON in the worker env (V). The 24 h data still shows 271 s median whole-repo runs, so many items fall back to the whole repo (the note `gate_scope: whole-repo: ... has no Go package above it` appears on a recent item, V). |
| b | skip the repeated gate when the agent's own gate passed on the same tree | not built. The 11-11 profile said skip, fold into a. Partly replaced by the tree-key cache of `MERGE_PF_CACHE=1` (leakcheck and hygiene skipped when the tree is byte-identical, ON, V). |
| e | drop the duplicate leakcheck in preflight / lower the preflight timeout | not built as proposed. Preflight now runs leakcheck and hygiene side by side (`MERGE_PF_CACHE=1`), and a pair cache (`MERGE_PF_PAIR`, default on) skips preflight when branch tip and main tip already passed. Preflight timeout is 300 s (a 24 h failure hit it). |
| 0, 0b, g(i) | stale red hold, judge main by the `ci` workflow only, auto-Done head counted as in flight | built (docs/process/queuespeed.md items 1 to 3) |
| other flags | `MERGEQ_BATCH_CODE=1` (up to 4 disjoint items per gate), `MERGE_GATE_PARALLEL=1`, `MERGE_GATE_CACHED=1` | ON (V, env) |

## 4. Proposed trims (all need owner go; nothing applied)

Savings are per item of the stated kind. Evidence tags as in the tag line above.

| id | proposal | expected seconds saved | evidence | risk | go |
|---|---|---|---|---|---|
| n1 | Preflight at add time for docs items: make sure the pair cache hit is the normal case (`MERGEQ_PF_AT_ADD=1`, then the worker's turn starts at the lock). Check why the 25 docs items still show a 123 s median preflight: either the pair cache misses because main moved after add (merges happen every ~9 min, so a preflight started at add is stale when its turn comes), or the preflight ran in the worker's turn. | up to 123 s of the 157 s docs run (J: only if the pair cache hits; hit rate not measured, no per-item hit flag in the record) | V: 123 s median; J: hit rate | none for gates (same checks); more background load at add time | needs owner go |
| n2 | When main moved but the branch's own files did not overlap, accept the pair cache on `(branch tip, merged tree)` instead of `(branch tip, main tip)`. The tree-key cache already exists for the gate step; extend it to the preflight skip so a main move that leaves the merged tree identical to an already-checked tree costs nothing. | 0 to 123 s per item, but only when the tree matches; a moved main almost always changes the merged tree, so the hit rate is low (J) | V: tree-key code in merge.sh `pf_run`; J: hit rate | none: byte-identical tree | needs owner go; low value, mention only for completeness |
| n3 | Make the preflight hygiene incremental for docs-only diffs: run only the hygiene checks whose inputs changed (backlog check, contracts check only if `docs/contracts` or `data` changed). The full `check.sh --hygiene-only` is about 46 s alone on the head box (the 11-26 doc, V for that date) and leakcheck full scan about 70 to 80 s; the gate note shows an "incremental 19 files" leakcheck is already used in the gate. Using the same incremental scan in preflight halves the 80 s full scan. | about 40 to 60 s per docs item (S: 80 s full scan minus a few seconds incremental, in parallel with a 46 s hygiene it only helps if leakcheck is the longer side, which it is) | V: incremental note in a 24 h result; V (11-26 doc): 80 s and 46 s; J: preflight wall is the longer of the two | a full-scan-only finding (a rule that needs the whole tree) is caught later, in CI or the nightly; the 11-11 doc and merging-speed.md both listed this as a proposal | needs owner go (weakens a gate) |
| n4 | Raise `MERGE_SCOPED` hit rate: the scope rule falls back to whole-repo when a changed file has no Go package above it (data, JSON, scenario files). 26 of 26 timed code items ran go-whole at a median 147 packages and 271 s. Add a path-to-package map for `data/` and `docs/plan/data` readers so a data-only or scenario-data change runs only the packages that read it (`tools/gate_scope.py`). | about 100 to 200 s on items that today fall back (J: the share that fall back is not recorded; the note text suggests it is common, but I counted only one item) | V: go-whole median 271 s, p90 312 s; V: one item with the whole-repo fallback note; J: share | a wrong map lets a break through to CI, then to a red main hold; keep the periodic full run (test_mergespeed.py has one) | needs owner go |
| n5 | `MERGE_RACE_PARALLEL=1` (already built, currently 0): start the race run together with go vet and test on the remote worker. | up to the race time per item: 40 s median, 185 s p90 (V, 22 items); realistic about 40 s median (S) | V: go-race-secs; policy: the builder is one job at a time, the remote worker is not | gate host runs two jobs at once, each slower; the 11-26 doc notes a rsync mirror bug fixed | needs owner go (it is in env, flag exists) |
| n6 | Raise `MERGEQ_BATCH_CODE_MAX` above 4 or batch docs and code together when disjoint: 108 of 159 merged items already ride in batches, the batch head carries the cost. Measure batch size first; if the median batch is under 4 there is room only through more arrivals, not a higher cap. | (n-1) times the per-item gate; not computable without batch sizes (no batch-size field in the result; the log has "merging batch of N" lines, 445 in the log's life) | V: 108 of 159 timing-less; V: log lines; J: cap is the limit | one failing item rolls back the batch (blame handled by the existing single fallback) | needs owner go; measure first |
| n7 | Do not spend a full gate on a re-queued failure of the same tree: 4 failures in 24 h, 2 of them preflight hygiene (card state), caught at 123 to 143 s. A pre-add check (`tools/preflight-local.sh` run by the agent, already in AGENTS.md) catches them earlier; make `mergeq add` refuse when the branch has no recorded local preflight pass for the tip. | 123 to 143 s per bounced item times 2 per day, about 250 s a day total (V count); small | V: 2 hygiene failures with `cardstate` text | an agent without local pass gets a clearer refusal; pure policy | needs owner go |
| n8 | Drop `go build ./...` from the head-box local gates (go vet type-checks every package; only link errors of main packages differ). Already listed as a proposal in `merging-speed.md`; it runs in the background under `MERGE_GATE_PARALLEL=1`, so the saving is only visible when it is the longest local job. | 0 to 30 s (J) | none measured: no per-step record of `go-build` seconds in the result | link-only breakage reaches CI | needs owner go; no evidence it is on the critical path, so low priority |

Ordered by expected payoff per item (S/J mixed): n4 (100 to 200 s on code items), n1 (up to 123 s on docs items), n3 (40 to 60 s on docs items), n5 (about 40 s on code items), n6 and n7 later.

## 5. What would make the next profile better (no cost, needs owner go for the worker env)

- Keep the `preflight: timing ...` lines in the queue record (today they stay in the preflight worktree's output and are not in `result.timings`), and add `pf_pair_hit` (0 or 1) and `batch_size` to the result. With those, n1, n2 and n6 become V instead of J.
- Record the `gate_scope` verdict (`scoped N of M` or `whole-repo: reason`) as a field instead of a note, so n4's hit rate is countable.

## 6. Scope of this doc

Docs only: nothing in the queue, its worker, its environment or any gate was changed. The numbers came from read-only reads of the queue record and the worker env on the worker host (no hostnames, addresses or home paths are cited).
